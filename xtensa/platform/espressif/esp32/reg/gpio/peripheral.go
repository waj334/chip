//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package gpio

import (
	"unsafe"
	"volatile"
)

var (
	Gpio = (*_gpio)(unsafe.Pointer(uintptr(0x3ff44000)))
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
	_             [4]byte
	Acpuint       RegisterAcpuintType
	Acpunmiint    RegisterAcpunmiintType
	Pcpuint       RegisterPcpuintType
	Pcpunmiint    RegisterPcpunmiintType
	Cpusdioint    RegisterCpusdiointType
	Acpuint1      RegisterAcpuint1Type
	Acpunmiint1   RegisterAcpunmiint1Type
	Pcpuint1      RegisterPcpuint1Type
	Pcpunmiint1   RegisterPcpunmiint1Type
	Cpusdioint1   RegisterCpusdioint1Type
	Pin           [40]RegisterPinType
	Caliconf      RegisterCaliconfType
	Calidata      RegisterCalidataType
	Funcinselcfg  [256]RegisterFuncinselcfgType
	Funcoutselcfg [40]RegisterFuncoutselcfgType
}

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

// GetBtsel NA
func (r *RegisterBtselectType) GetBtsel() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBtselectFieldBtselMask) >> RegisterBtselectFieldBtselShift)
}

// SetBtsel NA
func (r *RegisterBtselectType) SetBtsel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtselectFieldBtselMask)|(uint32(value)<<RegisterBtselectFieldBtselShift))
}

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
	RegisterOutFieldDataShift = 0
	RegisterOutFieldDataMask  = 0xffffffff
)

// GetData GPIO0~31 output value
func (r *RegisterOutType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldDataMask) >> RegisterOutFieldDataShift)
}

// SetData GPIO0~31 output value
func (r *RegisterOutType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldDataMask)|(uint32(value)<<RegisterOutFieldDataShift))
}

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
	RegisterOutw1tsFieldOutdataw1tsShift = 0
	RegisterOutw1tsFieldOutdataw1tsMask  = 0xffffffff
)

// GetOutdataw1ts GPIO0~31 output value write 1 to set
func (r *RegisterOutw1tsType) GetOutdataw1ts() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutw1tsFieldOutdataw1tsMask) >> RegisterOutw1tsFieldOutdataw1tsShift)
}

// SetOutdataw1ts GPIO0~31 output value write 1 to set
func (r *RegisterOutw1tsType) SetOutdataw1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutw1tsFieldOutdataw1tsMask)|(uint32(value)<<RegisterOutw1tsFieldOutdataw1tsShift))
}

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
	RegisterOutw1tcFieldOutdataw1tcShift = 0
	RegisterOutw1tcFieldOutdataw1tcMask  = 0xffffffff
)

// GetOutdataw1tc GPIO0~31 output value write 1 to clear
func (r *RegisterOutw1tcType) GetOutdataw1tc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutw1tcFieldOutdataw1tcMask) >> RegisterOutw1tcFieldOutdataw1tcShift)
}

// SetOutdataw1tc GPIO0~31 output value write 1 to clear
func (r *RegisterOutw1tcType) SetOutdataw1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutw1tcFieldOutdataw1tcMask)|(uint32(value)<<RegisterOutw1tcFieldOutdataw1tcShift))
}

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
	RegisterOut1FieldDataShift = 0
	RegisterOut1FieldDataMask  = 0xff
)

// GetData GPIO32~39 output value
func (r *RegisterOut1Type) GetData() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOut1FieldDataMask) >> RegisterOut1FieldDataShift)
}

// SetData GPIO32~39 output value
func (r *RegisterOut1Type) SetData(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOut1FieldDataMask)|(uint32(value)<<RegisterOut1FieldDataShift))
}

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
	RegisterOut1w1tsFieldOut1dataw1tsShift = 0
	RegisterOut1w1tsFieldOut1dataw1tsMask  = 0xff
)

// GetOut1dataw1ts GPIO32~39 output value write 1 to set
func (r *RegisterOut1w1tsType) GetOut1dataw1ts() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOut1w1tsFieldOut1dataw1tsMask) >> RegisterOut1w1tsFieldOut1dataw1tsShift)
}

// SetOut1dataw1ts GPIO32~39 output value write 1 to set
func (r *RegisterOut1w1tsType) SetOut1dataw1ts(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOut1w1tsFieldOut1dataw1tsMask)|(uint32(value)<<RegisterOut1w1tsFieldOut1dataw1tsShift))
}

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
	RegisterOut1w1tcFieldOut1dataw1tcShift = 0
	RegisterOut1w1tcFieldOut1dataw1tcMask  = 0xff
)

// GetOut1dataw1tc GPIO32~39 output value write 1 to clear
func (r *RegisterOut1w1tcType) GetOut1dataw1tc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOut1w1tcFieldOut1dataw1tcMask) >> RegisterOut1w1tcFieldOut1dataw1tcShift)
}

// SetOut1dataw1tc GPIO32~39 output value write 1 to clear
func (r *RegisterOut1w1tcType) SetOut1dataw1tc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOut1w1tcFieldOut1dataw1tcMask)|(uint32(value)<<RegisterOut1w1tcFieldOut1dataw1tcShift))
}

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

// GetSdiosel SDIO PADS on/off control from outside
func (r *RegisterSdioselectType) GetSdiosel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdioselectFieldSdioselMask) >> RegisterSdioselectFieldSdioselShift)
}

// SetSdiosel SDIO PADS on/off control from outside
func (r *RegisterSdioselectType) SetSdiosel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdioselectFieldSdioselMask)|(uint32(value)<<RegisterSdioselectFieldSdioselShift))
}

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

// GetData GPIO0~31 output enable
func (r *RegisterEnableType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldDataMask) >> RegisterEnableFieldDataShift)
}

// SetData GPIO0~31 output enable
func (r *RegisterEnableType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldDataMask)|(uint32(value)<<RegisterEnableFieldDataShift))
}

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
	RegisterEnablew1tsFieldEnabledataw1tsShift = 0
	RegisterEnablew1tsFieldEnabledataw1tsMask  = 0xffffffff
)

// GetEnabledataw1ts GPIO0~31 output enable write 1 to set
func (r *RegisterEnablew1tsType) GetEnabledataw1ts() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEnablew1tsFieldEnabledataw1tsMask) >> RegisterEnablew1tsFieldEnabledataw1tsShift)
}

// SetEnabledataw1ts GPIO0~31 output enable write 1 to set
func (r *RegisterEnablew1tsType) SetEnabledataw1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnablew1tsFieldEnabledataw1tsMask)|(uint32(value)<<RegisterEnablew1tsFieldEnabledataw1tsShift))
}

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
	RegisterEnablew1tcFieldEnabledataw1tcShift = 0
	RegisterEnablew1tcFieldEnabledataw1tcMask  = 0xffffffff
)

// GetEnabledataw1tc GPIO0~31 output enable write 1 to clear
func (r *RegisterEnablew1tcType) GetEnabledataw1tc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEnablew1tcFieldEnabledataw1tcMask) >> RegisterEnablew1tcFieldEnabledataw1tcShift)
}

// SetEnabledataw1tc GPIO0~31 output enable write 1 to clear
func (r *RegisterEnablew1tcType) SetEnabledataw1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnablew1tcFieldEnabledataw1tcMask)|(uint32(value)<<RegisterEnablew1tcFieldEnabledataw1tcShift))
}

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
	RegisterEnable1FieldDataMask  = 0xff
)

// GetData GPIO32~39 output enable
func (r *RegisterEnable1Type) GetData() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEnable1FieldDataMask) >> RegisterEnable1FieldDataShift)
}

// SetData GPIO32~39 output enable
func (r *RegisterEnable1Type) SetData(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnable1FieldDataMask)|(uint32(value)<<RegisterEnable1FieldDataShift))
}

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
	RegisterEnable1w1tsFieldEnable1dataw1tsShift = 0
	RegisterEnable1w1tsFieldEnable1dataw1tsMask  = 0xff
)

// GetEnable1dataw1ts GPIO32~39 output enable write 1 to set
func (r *RegisterEnable1w1tsType) GetEnable1dataw1ts() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEnable1w1tsFieldEnable1dataw1tsMask) >> RegisterEnable1w1tsFieldEnable1dataw1tsShift)
}

// SetEnable1dataw1ts GPIO32~39 output enable write 1 to set
func (r *RegisterEnable1w1tsType) SetEnable1dataw1ts(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnable1w1tsFieldEnable1dataw1tsMask)|(uint32(value)<<RegisterEnable1w1tsFieldEnable1dataw1tsShift))
}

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
	RegisterEnable1w1tcFieldEnable1dataw1tcShift = 0
	RegisterEnable1w1tcFieldEnable1dataw1tcMask  = 0xff
)

// GetEnable1dataw1tc GPIO32~39 output enable write 1 to clear
func (r *RegisterEnable1w1tcType) GetEnable1dataw1tc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEnable1w1tcFieldEnable1dataw1tcMask) >> RegisterEnable1w1tcFieldEnable1dataw1tcShift)
}

// SetEnable1dataw1tc GPIO32~39 output enable write 1 to clear
func (r *RegisterEnable1w1tcType) SetEnable1dataw1tc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnable1w1tcFieldEnable1dataw1tcMask)|(uint32(value)<<RegisterEnable1w1tcFieldEnable1dataw1tcShift))
}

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

// GetStrapping {10'b0, MTDI, GPIO0, GPIO2, GPIO4, MTDO, GPIO5}
func (r *RegisterStrapType) GetStrapping() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterStrapFieldStrappingMask) >> RegisterStrapFieldStrappingShift)
}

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

// GetDatanext GPIO0~31 input value
func (r *RegisterInType) GetDatanext() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInFieldDatanextMask) >> RegisterInFieldDatanextShift)
}

// SetDatanext GPIO0~31 input value
func (r *RegisterInType) SetDatanext(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterInFieldDatanextMask)|(uint32(value)<<RegisterInFieldDatanextShift))
}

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
	RegisterIn1FieldDatanextMask  = 0xff
)

// GetDatanext GPIO32~39 input value
func (r *RegisterIn1Type) GetDatanext() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIn1FieldDatanextMask) >> RegisterIn1FieldDatanextShift)
}

// SetDatanext GPIO32~39 input value
func (r *RegisterIn1Type) SetDatanext(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIn1FieldDatanextMask)|(uint32(value)<<RegisterIn1FieldDatanextShift))
}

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
	RegisterStatusFieldIntShift = 0
	RegisterStatusFieldIntMask  = 0xffffffff
)

// GetInt GPIO0~31 interrupt status
func (r *RegisterStatusType) GetInt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldIntMask) >> RegisterStatusFieldIntShift)
}

// SetInt GPIO0~31 interrupt status
func (r *RegisterStatusType) SetInt(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatusFieldIntMask)|(uint32(value)<<RegisterStatusFieldIntShift))
}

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
	RegisterStatusw1tsFieldStatusintw1tsShift = 0
	RegisterStatusw1tsFieldStatusintw1tsMask  = 0xffffffff
)

// GetStatusintw1ts GPIO0~31 interrupt status write 1 to set
func (r *RegisterStatusw1tsType) GetStatusintw1ts() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStatusw1tsFieldStatusintw1tsMask) >> RegisterStatusw1tsFieldStatusintw1tsShift)
}

// SetStatusintw1ts GPIO0~31 interrupt status write 1 to set
func (r *RegisterStatusw1tsType) SetStatusintw1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatusw1tsFieldStatusintw1tsMask)|(uint32(value)<<RegisterStatusw1tsFieldStatusintw1tsShift))
}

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
	RegisterStatusw1tcFieldStatusintw1tcShift = 0
	RegisterStatusw1tcFieldStatusintw1tcMask  = 0xffffffff
)

// GetStatusintw1tc GPIO0~31 interrupt status write 1 to clear
func (r *RegisterStatusw1tcType) GetStatusintw1tc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStatusw1tcFieldStatusintw1tcMask) >> RegisterStatusw1tcFieldStatusintw1tcShift)
}

// SetStatusintw1tc GPIO0~31 interrupt status write 1 to clear
func (r *RegisterStatusw1tcType) SetStatusintw1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatusw1tcFieldStatusintw1tcMask)|(uint32(value)<<RegisterStatusw1tcFieldStatusintw1tcShift))
}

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
	RegisterStatus1FieldIntShift = 0
	RegisterStatus1FieldIntMask  = 0xff
)

// GetInt GPIO32~39 interrupt status
func (r *RegisterStatus1Type) GetInt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatus1FieldIntMask) >> RegisterStatus1FieldIntShift)
}

// SetInt GPIO32~39 interrupt status
func (r *RegisterStatus1Type) SetInt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatus1FieldIntMask)|(uint32(value)<<RegisterStatus1FieldIntShift))
}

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
	RegisterStatus1w1tsFieldStatus1intw1tsShift = 0
	RegisterStatus1w1tsFieldStatus1intw1tsMask  = 0xff
)

// GetStatus1intw1ts GPIO32~39 interrupt status write 1 to set
func (r *RegisterStatus1w1tsType) GetStatus1intw1ts() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatus1w1tsFieldStatus1intw1tsMask) >> RegisterStatus1w1tsFieldStatus1intw1tsShift)
}

// SetStatus1intw1ts GPIO32~39 interrupt status write 1 to set
func (r *RegisterStatus1w1tsType) SetStatus1intw1ts(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatus1w1tsFieldStatus1intw1tsMask)|(uint32(value)<<RegisterStatus1w1tsFieldStatus1intw1tsShift))
}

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
	RegisterStatus1w1tcFieldStatus1intw1tcShift = 0
	RegisterStatus1w1tcFieldStatus1intw1tcMask  = 0xff
)

// GetStatus1intw1tc GPIO32~39 interrupt status write 1 to clear
func (r *RegisterStatus1w1tcType) GetStatus1intw1tc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatus1w1tcFieldStatus1intw1tcMask) >> RegisterStatus1w1tcFieldStatus1intw1tcShift)
}

// SetStatus1intw1tc GPIO32~39 interrupt status write 1 to clear
func (r *RegisterStatus1w1tcType) SetStatus1intw1tc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatus1w1tcFieldStatus1intw1tcMask)|(uint32(value)<<RegisterStatus1w1tcFieldStatus1intw1tcShift))
}

type RegisterAcpuintType uint32

func (r *RegisterAcpuintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAcpuintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAcpuintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAcpuintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAcpuintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAcpuintFieldAppcpuintShift = 0
	RegisterAcpuintFieldAppcpuintMask  = 0xffffffff
)

// GetAppcpuint GPIO0~31 APP CPU interrupt status
func (r *RegisterAcpuintType) GetAppcpuint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAcpuintFieldAppcpuintMask) >> RegisterAcpuintFieldAppcpuintShift)
}

type RegisterAcpunmiintType uint32

func (r *RegisterAcpunmiintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAcpunmiintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAcpunmiintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAcpunmiintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAcpunmiintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAcpunmiintFieldAppcpunmiintShift = 0
	RegisterAcpunmiintFieldAppcpunmiintMask  = 0xffffffff
)

// GetAppcpunmiint GPIO0~31 APP CPU non-maskable interrupt status
func (r *RegisterAcpunmiintType) GetAppcpunmiint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAcpunmiintFieldAppcpunmiintMask) >> RegisterAcpunmiintFieldAppcpunmiintShift)
}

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

// GetProcpuint GPIO0~31 PRO CPU interrupt status
func (r *RegisterPcpuintType) GetProcpuint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPcpuintFieldProcpuintMask) >> RegisterPcpuintFieldProcpuintShift)
}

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

// GetProcpunmiint GPIO0~31 PRO CPU non-maskable interrupt status
func (r *RegisterPcpunmiintType) GetProcpunmiint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPcpunmiintFieldProcpunmiintMask) >> RegisterPcpunmiintFieldProcpunmiintShift)
}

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

// GetSdioint SDIO's extent GPIO0~31 interrupt
func (r *RegisterCpusdiointType) GetSdioint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCpusdiointFieldSdiointMask) >> RegisterCpusdiointFieldSdiointShift)
}

type RegisterAcpuint1Type uint32

func (r *RegisterAcpuint1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAcpuint1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAcpuint1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAcpuint1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAcpuint1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAcpuint1FieldAppcpuinthShift = 0
	RegisterAcpuint1FieldAppcpuinthMask  = 0xff
)

// GetAppcpuinth GPIO32~39 APP CPU interrupt status
func (r *RegisterAcpuint1Type) GetAppcpuinth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAcpuint1FieldAppcpuinthMask) >> RegisterAcpuint1FieldAppcpuinthShift)
}

type RegisterAcpunmiint1Type uint32

func (r *RegisterAcpunmiint1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAcpunmiint1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAcpunmiint1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAcpunmiint1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAcpunmiint1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAcpunmiint1FieldAppcpunmiinthShift = 0
	RegisterAcpunmiint1FieldAppcpunmiinthMask  = 0xff
)

// GetAppcpunmiinth GPIO32~39 APP CPU non-maskable interrupt status
func (r *RegisterAcpunmiint1Type) GetAppcpunmiinth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAcpunmiint1FieldAppcpunmiinthMask) >> RegisterAcpunmiint1FieldAppcpunmiinthShift)
}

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
	RegisterPcpuint1FieldProcpuinthShift = 0
	RegisterPcpuint1FieldProcpuinthMask  = 0xff
)

// GetProcpuinth GPIO32~39 PRO CPU interrupt status
func (r *RegisterPcpuint1Type) GetProcpuinth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPcpuint1FieldProcpuinthMask) >> RegisterPcpuint1FieldProcpuinthShift)
}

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
	RegisterPcpunmiint1FieldProcpunmiinthShift = 0
	RegisterPcpunmiint1FieldProcpunmiinthMask  = 0xff
)

// GetProcpunmiinth GPIO32~39 PRO CPU non-maskable interrupt status
func (r *RegisterPcpunmiint1Type) GetProcpunmiinth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPcpunmiint1FieldProcpunmiinthMask) >> RegisterPcpunmiint1FieldProcpunmiinthShift)
}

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
	RegisterCpusdioint1FieldSdiointhShift = 0
	RegisterCpusdioint1FieldSdiointhMask  = 0xff
)

// GetSdiointh SDIO's extent GPIO32~39 interrupt
func (r *RegisterCpusdioint1Type) GetSdiointh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpusdioint1FieldSdiointhMask) >> RegisterCpusdioint1FieldSdiointhShift)
}

const (
	RegisterCpusdioint1FieldPinpaddriverShift = 2
	RegisterCpusdioint1FieldPinpaddriverMask  = 0x4
)

func (r *RegisterCpusdioint1Type) GetPinpaddriver() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpusdioint1FieldPinpaddriverMask) != 0
}

func (r *RegisterCpusdioint1Type) SetPinpaddriver(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpusdioint1FieldPinpaddriverMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpusdioint1FieldPinpaddriverMask)
	}
}

const (
	RegisterCpusdioint1FieldPininttypeShift = 7
	RegisterCpusdioint1FieldPininttypeMask  = 0x380
)

func (r *RegisterCpusdioint1Type) GetPininttype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpusdioint1FieldPininttypeMask) >> RegisterCpusdioint1FieldPininttypeShift)
}

func (r *RegisterCpusdioint1Type) SetPininttype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpusdioint1FieldPininttypeMask)|(uint32(value)<<RegisterCpusdioint1FieldPininttypeShift))
}

const (
	RegisterCpusdioint1FieldPinwakeupenableShift = 10
	RegisterCpusdioint1FieldPinwakeupenableMask  = 0x400
)

func (r *RegisterCpusdioint1Type) GetPinwakeupenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpusdioint1FieldPinwakeupenableMask) != 0
}

func (r *RegisterCpusdioint1Type) SetPinwakeupenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpusdioint1FieldPinwakeupenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpusdioint1FieldPinwakeupenableMask)
	}
}

const (
	RegisterCpusdioint1FieldPinconfigShift = 11
	RegisterCpusdioint1FieldPinconfigMask  = 0x1800
)

func (r *RegisterCpusdioint1Type) GetPinconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpusdioint1FieldPinconfigMask) >> RegisterCpusdioint1FieldPinconfigShift)
}

func (r *RegisterCpusdioint1Type) SetPinconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpusdioint1FieldPinconfigMask)|(uint32(value)<<RegisterCpusdioint1FieldPinconfigShift))
}

const (
	RegisterCpusdioint1FieldPinintenaShift = 13
	RegisterCpusdioint1FieldPinintenaMask  = 0x3e000
)

func (r *RegisterCpusdioint1Type) GetPinintena() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpusdioint1FieldPinintenaMask) >> RegisterCpusdioint1FieldPinintenaShift)
}

func (r *RegisterCpusdioint1Type) SetPinintena(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpusdioint1FieldPinintenaMask)|(uint32(value)<<RegisterCpusdioint1FieldPinintenaShift))
}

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
	RegisterPinFieldPaddriverShift = 2
	RegisterPinFieldPaddriverMask  = 0x4
)

// GetPaddriver if set to 0: normal output if set to 1: open drain
func (r *RegisterPinType) GetPaddriver() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldPaddriverMask) != 0
}

// SetPaddriver if set to 0: normal output if set to 1: open drain
func (r *RegisterPinType) SetPaddriver(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPinFieldPaddriverMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldPaddriverMask)
	}
}

const (
	RegisterPinFieldInttypeShift = 7
	RegisterPinFieldInttypeMask  = 0x380
)

// GetInttype if set to 0: GPIO interrupt disable if set to 1: rising edge trigger if set to 2: falling edge trigger if set to 3: any edge trigger if set to 4: low level trigger if set to 5: high level trigger
func (r *RegisterPinType) GetInttype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldInttypeMask) >> RegisterPinFieldInttypeShift)
}

// SetInttype if set to 0: GPIO interrupt disable if set to 1: rising edge trigger if set to 2: falling edge trigger if set to 3: any edge trigger if set to 4: low level trigger if set to 5: high level trigger
func (r *RegisterPinType) SetInttype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldInttypeMask)|(uint32(value)<<RegisterPinFieldInttypeShift))
}

const (
	RegisterPinFieldWakeupenableShift = 10
	RegisterPinFieldWakeupenableMask  = 0x400
)

// GetWakeupenable GPIO wake up enable only available in light sleep
func (r *RegisterPinType) GetWakeupenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldWakeupenableMask) != 0
}

// SetWakeupenable GPIO wake up enable only available in light sleep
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

// GetConfig NA
func (r *RegisterPinType) GetConfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldConfigMask) >> RegisterPinFieldConfigShift)
}

// SetConfig NA
func (r *RegisterPinType) SetConfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldConfigMask)|(uint32(value)<<RegisterPinFieldConfigShift))
}

const (
	RegisterPinFieldIntenaShift = 13
	RegisterPinFieldIntenaMask  = 0x3e000
)

// GetIntena bit0: APP CPU interrupt enable bit1: APP CPU non-maskable interrupt enable bit3: PRO CPU interrupt enable bit4: PRO CPU non-maskable interrupt enable bit5: SDIO's extent interrupt enable
func (r *RegisterPinType) GetIntena() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPinFieldIntenaMask) >> RegisterPinFieldIntenaShift)
}

// SetIntena bit0: APP CPU interrupt enable bit1: APP CPU non-maskable interrupt enable bit3: PRO CPU interrupt enable bit4: PRO CPU non-maskable interrupt enable bit5: SDIO's extent interrupt enable
func (r *RegisterPinType) SetIntena(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPinFieldIntenaMask)|(uint32(value)<<RegisterPinFieldIntenaShift))
}

type RegisterCaliconfType uint32

func (r *RegisterCaliconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCaliconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCaliconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCaliconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCaliconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCaliconfFieldCalirtcmaxShift = 0
	RegisterCaliconfFieldCalirtcmaxMask  = 0x3ff
)

func (r *RegisterCaliconfType) GetCalirtcmax() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCaliconfFieldCalirtcmaxMask) >> RegisterCaliconfFieldCalirtcmaxShift)
}

func (r *RegisterCaliconfType) SetCalirtcmax(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCaliconfFieldCalirtcmaxMask)|(uint32(value)<<RegisterCaliconfFieldCalirtcmaxShift))
}

const (
	RegisterCaliconfFieldCalistartShift = 31
	RegisterCaliconfFieldCalistartMask  = 0x80000000
)

func (r *RegisterCaliconfType) GetCalistart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCaliconfFieldCalistartMask) != 0
}

func (r *RegisterCaliconfType) SetCalistart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCaliconfFieldCalistartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCaliconfFieldCalistartMask)
	}
}

type RegisterCalidataType uint32

func (r *RegisterCalidataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCalidataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCalidataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCalidataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCalidataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCalidataFieldCalivaluesync2Shift = 0
	RegisterCalidataFieldCalivaluesync2Mask  = 0xfffff
)

func (r *RegisterCalidataType) GetCalivaluesync2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCalidataFieldCalivaluesync2Mask) >> RegisterCalidataFieldCalivaluesync2Shift)
}

const (
	RegisterCalidataFieldCalirdyrealShift = 30
	RegisterCalidataFieldCalirdyrealMask  = 0x40000000
)

func (r *RegisterCalidataType) GetCalirdyreal() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCalidataFieldCalirdyrealMask) != 0
}

const (
	RegisterCalidataFieldCalirdysync2Shift = 31
	RegisterCalidataFieldCalirdysync2Mask  = 0x80000000
)

func (r *RegisterCalidataType) GetCalirdysync2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCalidataFieldCalirdysync2Mask) != 0
}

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

// GetInsel select one of the 256 inputs
func (r *RegisterFuncinselcfgType) GetInsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFuncinselcfgFieldInselMask) >> RegisterFuncinselcfgFieldInselShift)
}

// SetInsel select one of the 256 inputs
func (r *RegisterFuncinselcfgType) SetInsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFuncinselcfgFieldInselMask)|(uint32(value)<<RegisterFuncinselcfgFieldInselShift))
}

const (
	RegisterFuncinselcfgFieldIninvselShift = 6
	RegisterFuncinselcfgFieldIninvselMask  = 0x40
)

// GetIninvsel revert the value of the input if you want to revert please set the value to 1
func (r *RegisterFuncinselcfgType) GetIninvsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFuncinselcfgFieldIninvselMask) != 0
}

// SetIninvsel revert the value of the input if you want to revert please set the value to 1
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

// GetSel if the slow signal bypass the io matrix or not if you want setting the value to 1
func (r *RegisterFuncinselcfgType) GetSel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFuncinselcfgFieldSelMask) != 0
}

// SetSel if the slow signal bypass the io matrix or not if you want setting the value to 1
func (r *RegisterFuncinselcfgType) SetSel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFuncinselcfgFieldSelMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFuncinselcfgFieldSelMask)
	}
}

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

// GetOutsel select one of the 256 output to 40 GPIO
func (r *RegisterFuncoutselcfgType) GetOutsel() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFuncoutselcfgFieldOutselMask) >> RegisterFuncoutselcfgFieldOutselShift)
}

// SetOutsel select one of the 256 output to 40 GPIO
func (r *RegisterFuncoutselcfgType) SetOutsel(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFuncoutselcfgFieldOutselMask)|(uint32(value)<<RegisterFuncoutselcfgFieldOutselShift))
}

const (
	RegisterFuncoutselcfgFieldInvselShift = 9
	RegisterFuncoutselcfgFieldInvselMask  = 0x200
)

// GetInvsel invert the output value if you want to revert the output value setting the value to 1
func (r *RegisterFuncoutselcfgType) GetInvsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFuncoutselcfgFieldInvselMask) != 0
}

// SetInvsel invert the output value if you want to revert the output value setting the value to 1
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

// GetOensel weather using the logical oen signal or not using the value setting by the register
func (r *RegisterFuncoutselcfgType) GetOensel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFuncoutselcfgFieldOenselMask) != 0
}

// SetOensel weather using the logical oen signal or not using the value setting by the register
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

// GetOeninvsel invert the output enable value if you want to revert the output enable value setting the value to 1
func (r *RegisterFuncoutselcfgType) GetOeninvsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFuncoutselcfgFieldOeninvselMask) != 0
}

// SetOeninvsel invert the output enable value if you want to revert the output enable value setting the value to 1
func (r *RegisterFuncoutselcfgType) SetOeninvsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFuncoutselcfgFieldOeninvselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFuncoutselcfgFieldOeninvselMask)
	}
}
