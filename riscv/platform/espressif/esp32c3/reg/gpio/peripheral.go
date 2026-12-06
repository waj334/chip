//go:build riscv && rv32 && rv32imc && esp32c3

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
	_             [12]byte
	Sdioselect    RegisterSdioselectType
	Enable        RegisterEnableType
	Enablew1ts    RegisterEnablew1tsType
	Enablew1tc    RegisterEnablew1tcType
	_             [12]byte
	Strap         RegisterStrapType
	In            RegisterInType
	_             [4]byte
	Status        RegisterStatusType
	Statusw1ts    RegisterStatusw1tsType
	Statusw1tc    RegisterStatusw1tcType
	_             [12]byte
	Pcpuint       RegisterPcpuintType
	Pcpunmiint    RegisterPcpunmiintType
	Cpusdioint    RegisterCpusdiointType
	_             [12]byte
	Pin           [26]RegisterPinType
	_             [112]byte
	Statusnext    RegisterStatusnextType
	_             [4]byte
	Funcinselcfg  [128]RegisterFuncinselcfgType
	_             [512]byte
	Funcoutselcfg [26]RegisterFuncoutselcfgType
	_             [112]byte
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

// RegisterOutType GPIO output register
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
	RegisterOutFieldDataorigMask  = 0x3ffffff
)

// GetDataorig GPIO output register for GPIO0-25
func (r *RegisterOutType) GetDataorig() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterOutFieldDataorigMask) >> RegisterOutFieldDataorigShift)
}

// SetDataorig GPIO output register for GPIO0-25
func (r *RegisterOutType) SetDataorig(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutFieldDataorigMask)|(uint32(value)<<RegisterOutFieldDataorigShift))
}

// RegisterOutw1tsType GPIO output set register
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
	RegisterOutw1tsFieldOutw1tsMask  = 0x3ffffff
)

// SetOutw1ts GPIO output set register for GPIO0-25
func (r *RegisterOutw1tsType) SetOutw1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutw1tsFieldOutw1tsMask)|(uint32(value)<<RegisterOutw1tsFieldOutw1tsShift))
}

// RegisterOutw1tcType GPIO output clear register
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
	RegisterOutw1tcFieldOutw1tcMask  = 0x3ffffff
)

// SetOutw1tc GPIO output clear register for GPIO0-25
func (r *RegisterOutw1tcType) SetOutw1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutw1tcFieldOutw1tcMask)|(uint32(value)<<RegisterOutw1tcFieldOutw1tcShift))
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

// RegisterEnableType GPIO output enable register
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
	RegisterEnableFieldDataMask  = 0x3ffffff
)

// GetData GPIO output enable register for GPIO0-25
func (r *RegisterEnableType) GetData() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterEnableFieldDataMask) >> RegisterEnableFieldDataShift)
}

// SetData GPIO output enable register for GPIO0-25
func (r *RegisterEnableType) SetData(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnableFieldDataMask)|(uint32(value)<<RegisterEnableFieldDataShift))
}

// RegisterEnablew1tsType GPIO output enable set register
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
	RegisterEnablew1tsFieldEnablew1tsMask  = 0x3ffffff
)

// SetEnablew1ts GPIO output enable set register for GPIO0-25
func (r *RegisterEnablew1tsType) SetEnablew1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnablew1tsFieldEnablew1tsMask)|(uint32(value)<<RegisterEnablew1tsFieldEnablew1tsShift))
}

// RegisterEnablew1tcType GPIO output enable clear register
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
	RegisterEnablew1tcFieldEnablew1tcMask  = 0x3ffffff
)

// SetEnablew1tc GPIO output enable clear register for GPIO0-25
func (r *RegisterEnablew1tcType) SetEnablew1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEnablew1tcFieldEnablew1tcMask)|(uint32(value)<<RegisterEnablew1tcFieldEnablew1tcShift))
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

// RegisterInType GPIO input register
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
	RegisterInFieldDatanextMask  = 0x3ffffff
)

// GetDatanext GPIO input register for GPIO0-25
func (r *RegisterInType) GetDatanext() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterInFieldDatanextMask) >> RegisterInFieldDatanextShift)
}

// RegisterStatusType GPIO interrupt status register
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
	RegisterStatusFieldInterruptMask  = 0x3ffffff
)

// GetInterrupt GPIO interrupt status register for GPIO0-25
func (r *RegisterStatusType) GetInterrupt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldInterruptMask) >> RegisterStatusFieldInterruptShift)
}

// SetInterrupt GPIO interrupt status register for GPIO0-25
func (r *RegisterStatusType) SetInterrupt(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatusFieldInterruptMask)|(uint32(value)<<RegisterStatusFieldInterruptShift))
}

// RegisterStatusw1tsType GPIO interrupt status set register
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
	RegisterStatusw1tsFieldStatusw1tsMask  = 0x3ffffff
)

// SetStatusw1ts GPIO interrupt status set register for GPIO0-25
func (r *RegisterStatusw1tsType) SetStatusw1ts(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatusw1tsFieldStatusw1tsMask)|(uint32(value)<<RegisterStatusw1tsFieldStatusw1tsShift))
}

// RegisterStatusw1tcType GPIO interrupt status clear register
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
	RegisterStatusw1tcFieldStatusw1tcMask  = 0x3ffffff
)

// SetStatusw1tc GPIO interrupt status clear register for GPIO0-25
func (r *RegisterStatusw1tcType) SetStatusw1tc(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStatusw1tcFieldStatusw1tcMask)|(uint32(value)<<RegisterStatusw1tcFieldStatusw1tcShift))
}

// RegisterPcpuintType GPIO PRO_CPU interrupt status register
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
	RegisterPcpuintFieldProcpuintMask  = 0x3ffffff
)

// GetProcpuint GPIO PRO_CPU interrupt status register for GPIO0-25
func (r *RegisterPcpuintType) GetProcpuint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPcpuintFieldProcpuintMask) >> RegisterPcpuintFieldProcpuintShift)
}

// RegisterPcpunmiintType GPIO PRO_CPU(not shielded) interrupt status register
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
	RegisterPcpunmiintFieldProcpunmiintMask  = 0x3ffffff
)

// GetProcpunmiint GPIO PRO_CPU(not shielded) interrupt status register for GPIO0-25
func (r *RegisterPcpunmiintType) GetProcpunmiint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPcpunmiintFieldProcpunmiintMask) >> RegisterPcpunmiintFieldProcpunmiintShift)
}

// RegisterCpusdiointType GPIO CPUSDIO interrupt status register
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
	RegisterCpusdiointFieldSdiointMask  = 0x3ffffff
)

// GetSdioint GPIO CPUSDIO interrupt status register for GPIO0-25
func (r *RegisterCpusdiointType) GetSdioint() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCpusdiointFieldSdiointMask) >> RegisterCpusdiointFieldSdiointShift)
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

// RegisterStatusnextType GPIO interrupt source register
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
	RegisterStatusnextFieldStatusinterruptnextMask  = 0x3ffffff
)

// GetStatusinterruptnext GPIO interrupt source register for GPIO0-25
func (r *RegisterStatusnextType) GetStatusinterruptnext() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStatusnextFieldStatusinterruptnextMask) >> RegisterStatusnextFieldStatusinterruptnextShift)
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
	RegisterFuncinselcfgFieldInselMask  = 0x1f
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
	RegisterFuncinselcfgFieldIninvselShift = 5
	RegisterFuncinselcfgFieldIninvselMask  = 0x20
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
	RegisterFuncinselcfgFieldSelShift = 6
	RegisterFuncinselcfgFieldSelMask  = 0x40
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
	RegisterFuncoutselcfgFieldOutselMask  = 0xff
)

// GetOutsel The value of the bits: 0<=s<=256. Set the value to select output signal. s=0-255: output of GPIO[n] equals input of peripheral[s]. s=256: output of GPIO[n] equals GPIO_OUT_REG[n].
func (r *RegisterFuncoutselcfgType) GetOutsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFuncoutselcfgFieldOutselMask) >> RegisterFuncoutselcfgFieldOutselShift)
}

// SetOutsel The value of the bits: 0<=s<=256. Set the value to select output signal. s=0-255: output of GPIO[n] equals input of peripheral[s]. s=256: output of GPIO[n] equals GPIO_OUT_REG[n].
func (r *RegisterFuncoutselcfgType) SetOutsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFuncoutselcfgFieldOutselMask)|(uint32(value)<<RegisterFuncoutselcfgFieldOutselShift))
}

const (
	RegisterFuncoutselcfgFieldInvselShift = 8
	RegisterFuncoutselcfgFieldInvselMask  = 0x100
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
	RegisterFuncoutselcfgFieldOenselShift = 9
	RegisterFuncoutselcfgFieldOenselMask  = 0x200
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
	RegisterFuncoutselcfgFieldOeninvselShift = 10
	RegisterFuncoutselcfgFieldOeninvselMask  = 0x400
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
