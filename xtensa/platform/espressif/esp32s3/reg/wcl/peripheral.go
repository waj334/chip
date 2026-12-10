//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package wcl

import (
	"unsafe"
	"volatile"
)

var (
	Wcl = (*_wcl)(unsafe.Pointer(uintptr(0x600d0000)))
)

type _wcl struct {
	Core0entry1addr         RegisterCore0entry1addrType
	Core0entry2addr         RegisterCore0entry2addrType
	Core0entry3addr         RegisterCore0entry3addrType
	Core0entry4addr         RegisterCore0entry4addrType
	Core0entry5addr         RegisterCore0entry5addrType
	Core0entry6addr         RegisterCore0entry6addrType
	Core0entry7addr         RegisterCore0entry7addrType
	Core0entry8addr         RegisterCore0entry8addrType
	Core0entry9addr         RegisterCore0entry9addrType
	Core0entry10addr        RegisterCore0entry10addrType
	Core0entry11addr        RegisterCore0entry11addrType
	Core0entry12addr        RegisterCore0entry12addrType
	Core0entry13addr        RegisterCore0entry13addrType
	_                       [72]byte
	Core0entrycheck         RegisterCore0entrycheckType
	Core0statustable1       RegisterCore0statustable1Type
	Core0statustable2       RegisterCore0statustable2Type
	Core0statustable3       RegisterCore0statustable3Type
	Core0statustable4       RegisterCore0statustable4Type
	Core0statustable5       RegisterCore0statustable5Type
	Core0statustable6       RegisterCore0statustable6Type
	Core0statustable7       RegisterCore0statustable7Type
	Core0statustable8       RegisterCore0statustable8Type
	Core0statustable9       RegisterCore0statustable9Type
	Core0statustable10      RegisterCore0statustable10Type
	Core0statustable11      RegisterCore0statustable11Type
	Core0statustable12      RegisterCore0statustable12Type
	Core0statustable13      RegisterCore0statustable13Type
	_                       [72]byte
	Core0statustablecurrent RegisterCore0statustablecurrentType
	Core0messageaddr        RegisterCore0messageaddrType
	Core0messagemax         RegisterCore0messagemaxType
	Core0messagephase       RegisterCore0messagephaseType
	_                       [52]byte
	Core0worldtriggeraddr   RegisterCore0worldtriggeraddrType
	Core0worldprepare       RegisterCore0worldprepareType
	Core0worldupdate        RegisterCore0worldupdateType
	Core0worldcancel        RegisterCore0worldcancelType
	Core0worldiram0         RegisterCore0worldiram0Type
	Core0worlddram0pif      RegisterCore0worlddram0pifType
	Core0worldphase         RegisterCore0worldphaseType
	_                       [36]byte
	Core0nmimaskenable      RegisterCore0nmimaskenableType
	Core0nmimasktriggeraddr RegisterCore0nmimasktriggeraddrType
	Core0nmimaskdisable     RegisterCore0nmimaskdisableType
	Core0nmimaskcancle      RegisterCore0nmimaskcancleType
	Core0nmimask            RegisterCore0nmimaskType
	Core0nmimaskphase       RegisterCore0nmimaskphaseType
	_                       [616]byte
	Core1entry1addr         RegisterCore1entry1addrType
	Core1entry2addr         RegisterCore1entry2addrType
	Core1entry3addr         RegisterCore1entry3addrType
	Core1entry4addr         RegisterCore1entry4addrType
	Core1entry5addr         RegisterCore1entry5addrType
	Core1entry6addr         RegisterCore1entry6addrType
	Core1entry7addr         RegisterCore1entry7addrType
	Core1entry8addr         RegisterCore1entry8addrType
	Core1entry9addr         RegisterCore1entry9addrType
	Core1entry10addr        RegisterCore1entry10addrType
	Core1entry11addr        RegisterCore1entry11addrType
	Core1entry12addr        RegisterCore1entry12addrType
	Core1entry13addr        RegisterCore1entry13addrType
	_                       [72]byte
	Core1entrycheck         RegisterCore1entrycheckType
	Core1statustable1       RegisterCore1statustable1Type
	Core1statustable2       RegisterCore1statustable2Type
	Core1statustable3       RegisterCore1statustable3Type
	Core1statustable4       RegisterCore1statustable4Type
	Core1statustable5       RegisterCore1statustable5Type
	Core1statustable6       RegisterCore1statustable6Type
	Core1statustable7       RegisterCore1statustable7Type
	Core1statustable8       RegisterCore1statustable8Type
	Core1statustable9       RegisterCore1statustable9Type
	Core1statustable10      RegisterCore1statustable10Type
	Core1statustable11      RegisterCore1statustable11Type
	Core1statustable12      RegisterCore1statustable12Type
	Core1statustable13      RegisterCore1statustable13Type
	_                       [72]byte
	Core1statustablecurrent RegisterCore1statustablecurrentType
	Core1messageaddr        RegisterCore1messageaddrType
	Core1messagemax         RegisterCore1messagemaxType
	Core1messagephase       RegisterCore1messagephaseType
	_                       [52]byte
	Core1worldtriggeraddr   RegisterCore1worldtriggeraddrType
	Core1worldprepare       RegisterCore1worldprepareType
	Core1worldupdate        RegisterCore1worldupdateType
	Core1worldcancel        RegisterCore1worldcancelType
	Core1worldiram0         RegisterCore1worldiram0Type
	Core1worlddram0pif      RegisterCore1worlddram0pifType
	Core1worldphase         RegisterCore1worldphaseType
	_                       [36]byte
	Core1nmimaskenable      RegisterCore1nmimaskenableType
	Core1nmimasktriggeraddr RegisterCore1nmimasktriggeraddrType
	Core1nmimaskdisable     RegisterCore1nmimaskdisableType
	Core1nmimaskcancle      RegisterCore1nmimaskcancleType
	Core1nmimask            RegisterCore1nmimaskType
	Core1nmimaskphase       RegisterCore1nmimaskphaseType
}

// RegisterCore0entry1addrType Core_0 Entry 1 address configuration Register
type RegisterCore0entry1addrType uint32

func (r *RegisterCore0entry1addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0entry1addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0entry1addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0entry1addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0entry1addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0entry1addrFieldCore0entry1addrShift = 0
	RegisterCore0entry1addrFieldCore0entry1addrMask  = 0xffffffff
)

// GetCore0entry1addr Core_0 Entry 1 address from WORLD1 to WORLD0
func (r *RegisterCore0entry1addrType) GetCore0entry1addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0entry1addrFieldCore0entry1addrMask) >> RegisterCore0entry1addrFieldCore0entry1addrShift)
}

// SetCore0entry1addr Core_0 Entry 1 address from WORLD1 to WORLD0
func (r *RegisterCore0entry1addrType) SetCore0entry1addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0entry1addrFieldCore0entry1addrMask)|(uint32(value)<<RegisterCore0entry1addrFieldCore0entry1addrShift))
}

// RegisterCore0entry2addrType Core_0 Entry 2 address configuration Register
type RegisterCore0entry2addrType uint32

func (r *RegisterCore0entry2addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0entry2addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0entry2addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0entry2addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0entry2addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0entry2addrFieldCore0entry2addrShift = 0
	RegisterCore0entry2addrFieldCore0entry2addrMask  = 0xffffffff
)

// GetCore0entry2addr Core_0 Entry 2 address from WORLD1 to WORLD0
func (r *RegisterCore0entry2addrType) GetCore0entry2addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0entry2addrFieldCore0entry2addrMask) >> RegisterCore0entry2addrFieldCore0entry2addrShift)
}

// SetCore0entry2addr Core_0 Entry 2 address from WORLD1 to WORLD0
func (r *RegisterCore0entry2addrType) SetCore0entry2addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0entry2addrFieldCore0entry2addrMask)|(uint32(value)<<RegisterCore0entry2addrFieldCore0entry2addrShift))
}

// RegisterCore0entry3addrType Core_0 Entry 3 address configuration Register
type RegisterCore0entry3addrType uint32

func (r *RegisterCore0entry3addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0entry3addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0entry3addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0entry3addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0entry3addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0entry3addrFieldCore0entry3addrShift = 0
	RegisterCore0entry3addrFieldCore0entry3addrMask  = 0xffffffff
)

// GetCore0entry3addr Core_0 Entry 3 address from WORLD1 to WORLD0
func (r *RegisterCore0entry3addrType) GetCore0entry3addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0entry3addrFieldCore0entry3addrMask) >> RegisterCore0entry3addrFieldCore0entry3addrShift)
}

// SetCore0entry3addr Core_0 Entry 3 address from WORLD1 to WORLD0
func (r *RegisterCore0entry3addrType) SetCore0entry3addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0entry3addrFieldCore0entry3addrMask)|(uint32(value)<<RegisterCore0entry3addrFieldCore0entry3addrShift))
}

// RegisterCore0entry4addrType Core_0 Entry 4 address configuration Register
type RegisterCore0entry4addrType uint32

func (r *RegisterCore0entry4addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0entry4addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0entry4addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0entry4addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0entry4addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0entry4addrFieldCore0entry4addrShift = 0
	RegisterCore0entry4addrFieldCore0entry4addrMask  = 0xffffffff
)

// GetCore0entry4addr Core_0 Entry 4 address from WORLD1 to WORLD0
func (r *RegisterCore0entry4addrType) GetCore0entry4addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0entry4addrFieldCore0entry4addrMask) >> RegisterCore0entry4addrFieldCore0entry4addrShift)
}

// SetCore0entry4addr Core_0 Entry 4 address from WORLD1 to WORLD0
func (r *RegisterCore0entry4addrType) SetCore0entry4addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0entry4addrFieldCore0entry4addrMask)|(uint32(value)<<RegisterCore0entry4addrFieldCore0entry4addrShift))
}

// RegisterCore0entry5addrType Core_0 Entry 5 address configuration Register
type RegisterCore0entry5addrType uint32

func (r *RegisterCore0entry5addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0entry5addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0entry5addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0entry5addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0entry5addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0entry5addrFieldCore0entry5addrShift = 0
	RegisterCore0entry5addrFieldCore0entry5addrMask  = 0xffffffff
)

// GetCore0entry5addr Core_0 Entry 5 address from WORLD1 to WORLD0
func (r *RegisterCore0entry5addrType) GetCore0entry5addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0entry5addrFieldCore0entry5addrMask) >> RegisterCore0entry5addrFieldCore0entry5addrShift)
}

// SetCore0entry5addr Core_0 Entry 5 address from WORLD1 to WORLD0
func (r *RegisterCore0entry5addrType) SetCore0entry5addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0entry5addrFieldCore0entry5addrMask)|(uint32(value)<<RegisterCore0entry5addrFieldCore0entry5addrShift))
}

// RegisterCore0entry6addrType Core_0 Entry 6 address configuration Register
type RegisterCore0entry6addrType uint32

func (r *RegisterCore0entry6addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0entry6addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0entry6addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0entry6addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0entry6addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0entry6addrFieldCore0entry6addrShift = 0
	RegisterCore0entry6addrFieldCore0entry6addrMask  = 0xffffffff
)

// GetCore0entry6addr Core_0 Entry 6 address from WORLD1 to WORLD0
func (r *RegisterCore0entry6addrType) GetCore0entry6addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0entry6addrFieldCore0entry6addrMask) >> RegisterCore0entry6addrFieldCore0entry6addrShift)
}

// SetCore0entry6addr Core_0 Entry 6 address from WORLD1 to WORLD0
func (r *RegisterCore0entry6addrType) SetCore0entry6addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0entry6addrFieldCore0entry6addrMask)|(uint32(value)<<RegisterCore0entry6addrFieldCore0entry6addrShift))
}

// RegisterCore0entry7addrType Core_0 Entry 7 address configuration Register
type RegisterCore0entry7addrType uint32

func (r *RegisterCore0entry7addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0entry7addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0entry7addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0entry7addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0entry7addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0entry7addrFieldCore0entry7addrShift = 0
	RegisterCore0entry7addrFieldCore0entry7addrMask  = 0xffffffff
)

// GetCore0entry7addr Core_0 Entry 7 address from WORLD1 to WORLD0
func (r *RegisterCore0entry7addrType) GetCore0entry7addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0entry7addrFieldCore0entry7addrMask) >> RegisterCore0entry7addrFieldCore0entry7addrShift)
}

// SetCore0entry7addr Core_0 Entry 7 address from WORLD1 to WORLD0
func (r *RegisterCore0entry7addrType) SetCore0entry7addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0entry7addrFieldCore0entry7addrMask)|(uint32(value)<<RegisterCore0entry7addrFieldCore0entry7addrShift))
}

// RegisterCore0entry8addrType Core_0 Entry 8 address configuration Register
type RegisterCore0entry8addrType uint32

func (r *RegisterCore0entry8addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0entry8addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0entry8addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0entry8addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0entry8addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0entry8addrFieldCore0entry8addrShift = 0
	RegisterCore0entry8addrFieldCore0entry8addrMask  = 0xffffffff
)

// GetCore0entry8addr Core_0 Entry 8 address from WORLD1 to WORLD0
func (r *RegisterCore0entry8addrType) GetCore0entry8addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0entry8addrFieldCore0entry8addrMask) >> RegisterCore0entry8addrFieldCore0entry8addrShift)
}

// SetCore0entry8addr Core_0 Entry 8 address from WORLD1 to WORLD0
func (r *RegisterCore0entry8addrType) SetCore0entry8addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0entry8addrFieldCore0entry8addrMask)|(uint32(value)<<RegisterCore0entry8addrFieldCore0entry8addrShift))
}

// RegisterCore0entry9addrType Core_0 Entry 9 address configuration Register
type RegisterCore0entry9addrType uint32

func (r *RegisterCore0entry9addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0entry9addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0entry9addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0entry9addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0entry9addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0entry9addrFieldCore0entry9addrShift = 0
	RegisterCore0entry9addrFieldCore0entry9addrMask  = 0xffffffff
)

// GetCore0entry9addr Core_0 Entry 9 address from WORLD1 to WORLD0
func (r *RegisterCore0entry9addrType) GetCore0entry9addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0entry9addrFieldCore0entry9addrMask) >> RegisterCore0entry9addrFieldCore0entry9addrShift)
}

// SetCore0entry9addr Core_0 Entry 9 address from WORLD1 to WORLD0
func (r *RegisterCore0entry9addrType) SetCore0entry9addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0entry9addrFieldCore0entry9addrMask)|(uint32(value)<<RegisterCore0entry9addrFieldCore0entry9addrShift))
}

// RegisterCore0entry10addrType Core_0 Entry 10 address configuration Register
type RegisterCore0entry10addrType uint32

func (r *RegisterCore0entry10addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0entry10addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0entry10addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0entry10addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0entry10addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0entry10addrFieldCore0entry10addrShift = 0
	RegisterCore0entry10addrFieldCore0entry10addrMask  = 0xffffffff
)

// GetCore0entry10addr Core_0 Entry 10 address from WORLD1 to WORLD0
func (r *RegisterCore0entry10addrType) GetCore0entry10addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0entry10addrFieldCore0entry10addrMask) >> RegisterCore0entry10addrFieldCore0entry10addrShift)
}

// SetCore0entry10addr Core_0 Entry 10 address from WORLD1 to WORLD0
func (r *RegisterCore0entry10addrType) SetCore0entry10addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0entry10addrFieldCore0entry10addrMask)|(uint32(value)<<RegisterCore0entry10addrFieldCore0entry10addrShift))
}

// RegisterCore0entry11addrType Core_0 Entry 11 address configuration Register
type RegisterCore0entry11addrType uint32

func (r *RegisterCore0entry11addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0entry11addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0entry11addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0entry11addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0entry11addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0entry11addrFieldCore0entry11addrShift = 0
	RegisterCore0entry11addrFieldCore0entry11addrMask  = 0xffffffff
)

// GetCore0entry11addr Core_0 Entry 11 address from WORLD1 to WORLD0
func (r *RegisterCore0entry11addrType) GetCore0entry11addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0entry11addrFieldCore0entry11addrMask) >> RegisterCore0entry11addrFieldCore0entry11addrShift)
}

// SetCore0entry11addr Core_0 Entry 11 address from WORLD1 to WORLD0
func (r *RegisterCore0entry11addrType) SetCore0entry11addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0entry11addrFieldCore0entry11addrMask)|(uint32(value)<<RegisterCore0entry11addrFieldCore0entry11addrShift))
}

// RegisterCore0entry12addrType Core_0 Entry 12 address configuration Register
type RegisterCore0entry12addrType uint32

func (r *RegisterCore0entry12addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0entry12addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0entry12addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0entry12addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0entry12addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0entry12addrFieldCore0entry12addrShift = 0
	RegisterCore0entry12addrFieldCore0entry12addrMask  = 0xffffffff
)

// GetCore0entry12addr Core_0 Entry 12 address from WORLD1 to WORLD0
func (r *RegisterCore0entry12addrType) GetCore0entry12addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0entry12addrFieldCore0entry12addrMask) >> RegisterCore0entry12addrFieldCore0entry12addrShift)
}

// SetCore0entry12addr Core_0 Entry 12 address from WORLD1 to WORLD0
func (r *RegisterCore0entry12addrType) SetCore0entry12addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0entry12addrFieldCore0entry12addrMask)|(uint32(value)<<RegisterCore0entry12addrFieldCore0entry12addrShift))
}

// RegisterCore0entry13addrType Core_0 Entry 13 address configuration Register
type RegisterCore0entry13addrType uint32

func (r *RegisterCore0entry13addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0entry13addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0entry13addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0entry13addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0entry13addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0entry13addrFieldCore0entry13addrShift = 0
	RegisterCore0entry13addrFieldCore0entry13addrMask  = 0xffffffff
)

// GetCore0entry13addr Core_0 Entry 13 address from WORLD1 to WORLD0
func (r *RegisterCore0entry13addrType) GetCore0entry13addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0entry13addrFieldCore0entry13addrMask) >> RegisterCore0entry13addrFieldCore0entry13addrShift)
}

// SetCore0entry13addr Core_0 Entry 13 address from WORLD1 to WORLD0
func (r *RegisterCore0entry13addrType) SetCore0entry13addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0entry13addrFieldCore0entry13addrMask)|(uint32(value)<<RegisterCore0entry13addrFieldCore0entry13addrShift))
}

// RegisterCore0entrycheckType Core_0 Entry check configuration Register
type RegisterCore0entrycheckType uint32

func (r *RegisterCore0entrycheckType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0entrycheckType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0entrycheckType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0entrycheckType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0entrycheckType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0entrycheckFieldCore0entrycheckShift = 1
	RegisterCore0entrycheckFieldCore0entrycheckMask  = 0x3ffe
)

// GetCore0entrycheck This filed is used to enable entry address check
func (r *RegisterCore0entrycheckType) GetCore0entrycheck() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore0entrycheckFieldCore0entrycheckMask) >> RegisterCore0entrycheckFieldCore0entrycheckShift)
}

// SetCore0entrycheck This filed is used to enable entry address check
func (r *RegisterCore0entrycheckType) SetCore0entrycheck(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0entrycheckFieldCore0entrycheckMask)|(uint32(value)<<RegisterCore0entrycheckFieldCore0entrycheckShift))
}

// RegisterCore0statustable1Type Status register of world switch of entry 1
type RegisterCore0statustable1Type uint32

func (r *RegisterCore0statustable1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0statustable1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0statustable1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0statustable1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0statustable1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0statustable1FieldCore0fromworld1Shift = 0
	RegisterCore0statustable1FieldCore0fromworld1Mask  = 0x1
)

// GetCore0fromworld1 This bit is used to confirm world before enter entry 1
func (r *RegisterCore0statustable1Type) GetCore0fromworld1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable1FieldCore0fromworld1Mask) != 0
}

// SetCore0fromworld1 This bit is used to confirm world before enter entry 1
func (r *RegisterCore0statustable1Type) SetCore0fromworld1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable1FieldCore0fromworld1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable1FieldCore0fromworld1Mask)
	}
}

const (
	RegisterCore0statustable1FieldCore0fromentry1Shift = 1
	RegisterCore0statustable1FieldCore0fromentry1Mask  = 0x1e
)

// GetCore0fromentry1 This filed is used to confirm in which entry before enter entry 1
func (r *RegisterCore0statustable1Type) GetCore0fromentry1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable1FieldCore0fromentry1Mask) >> RegisterCore0statustable1FieldCore0fromentry1Shift)
}

// SetCore0fromentry1 This filed is used to confirm in which entry before enter entry 1
func (r *RegisterCore0statustable1Type) SetCore0fromentry1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable1FieldCore0fromentry1Mask)|(uint32(value)<<RegisterCore0statustable1FieldCore0fromentry1Shift))
}

const (
	RegisterCore0statustable1FieldCore0current1Shift = 5
	RegisterCore0statustable1FieldCore0current1Mask  = 0x20
)

// GetCore0current1 This bit is used to confirm whether the current state is in entry 1
func (r *RegisterCore0statustable1Type) GetCore0current1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable1FieldCore0current1Mask) != 0
}

// SetCore0current1 This bit is used to confirm whether the current state is in entry 1
func (r *RegisterCore0statustable1Type) SetCore0current1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable1FieldCore0current1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable1FieldCore0current1Mask)
	}
}

// RegisterCore0statustable2Type Status register of world switch of entry 2
type RegisterCore0statustable2Type uint32

func (r *RegisterCore0statustable2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0statustable2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0statustable2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0statustable2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0statustable2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0statustable2FieldCore0fromworld2Shift = 0
	RegisterCore0statustable2FieldCore0fromworld2Mask  = 0x1
)

// GetCore0fromworld2 This bit is used to confirm world before enter entry 2
func (r *RegisterCore0statustable2Type) GetCore0fromworld2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable2FieldCore0fromworld2Mask) != 0
}

// SetCore0fromworld2 This bit is used to confirm world before enter entry 2
func (r *RegisterCore0statustable2Type) SetCore0fromworld2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable2FieldCore0fromworld2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable2FieldCore0fromworld2Mask)
	}
}

const (
	RegisterCore0statustable2FieldCore0fromentry2Shift = 1
	RegisterCore0statustable2FieldCore0fromentry2Mask  = 0x1e
)

// GetCore0fromentry2 This filed is used to confirm in which entry before enter entry 2
func (r *RegisterCore0statustable2Type) GetCore0fromentry2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable2FieldCore0fromentry2Mask) >> RegisterCore0statustable2FieldCore0fromentry2Shift)
}

// SetCore0fromentry2 This filed is used to confirm in which entry before enter entry 2
func (r *RegisterCore0statustable2Type) SetCore0fromentry2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable2FieldCore0fromentry2Mask)|(uint32(value)<<RegisterCore0statustable2FieldCore0fromentry2Shift))
}

const (
	RegisterCore0statustable2FieldCore0current2Shift = 5
	RegisterCore0statustable2FieldCore0current2Mask  = 0x20
)

// GetCore0current2 This bit is used to confirm whether the current state is in entry 2
func (r *RegisterCore0statustable2Type) GetCore0current2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable2FieldCore0current2Mask) != 0
}

// SetCore0current2 This bit is used to confirm whether the current state is in entry 2
func (r *RegisterCore0statustable2Type) SetCore0current2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable2FieldCore0current2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable2FieldCore0current2Mask)
	}
}

// RegisterCore0statustable3Type Status register of world switch of entry 3
type RegisterCore0statustable3Type uint32

func (r *RegisterCore0statustable3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0statustable3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0statustable3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0statustable3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0statustable3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0statustable3FieldCore0fromworld3Shift = 0
	RegisterCore0statustable3FieldCore0fromworld3Mask  = 0x1
)

// GetCore0fromworld3 This bit is used to confirm world before enter entry 3
func (r *RegisterCore0statustable3Type) GetCore0fromworld3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable3FieldCore0fromworld3Mask) != 0
}

// SetCore0fromworld3 This bit is used to confirm world before enter entry 3
func (r *RegisterCore0statustable3Type) SetCore0fromworld3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable3FieldCore0fromworld3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable3FieldCore0fromworld3Mask)
	}
}

const (
	RegisterCore0statustable3FieldCore0fromentry3Shift = 1
	RegisterCore0statustable3FieldCore0fromentry3Mask  = 0x1e
)

// GetCore0fromentry3 This filed is used to confirm in which entry before enter entry 3
func (r *RegisterCore0statustable3Type) GetCore0fromentry3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable3FieldCore0fromentry3Mask) >> RegisterCore0statustable3FieldCore0fromentry3Shift)
}

// SetCore0fromentry3 This filed is used to confirm in which entry before enter entry 3
func (r *RegisterCore0statustable3Type) SetCore0fromentry3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable3FieldCore0fromentry3Mask)|(uint32(value)<<RegisterCore0statustable3FieldCore0fromentry3Shift))
}

const (
	RegisterCore0statustable3FieldCore0current3Shift = 5
	RegisterCore0statustable3FieldCore0current3Mask  = 0x20
)

// GetCore0current3 This bit is used to confirm whether the current state is in entry 3
func (r *RegisterCore0statustable3Type) GetCore0current3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable3FieldCore0current3Mask) != 0
}

// SetCore0current3 This bit is used to confirm whether the current state is in entry 3
func (r *RegisterCore0statustable3Type) SetCore0current3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable3FieldCore0current3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable3FieldCore0current3Mask)
	}
}

// RegisterCore0statustable4Type Status register of world switch of entry 4
type RegisterCore0statustable4Type uint32

func (r *RegisterCore0statustable4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0statustable4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0statustable4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0statustable4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0statustable4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0statustable4FieldCore0fromworld4Shift = 0
	RegisterCore0statustable4FieldCore0fromworld4Mask  = 0x1
)

// GetCore0fromworld4 This bit is used to confirm world before enter entry 4
func (r *RegisterCore0statustable4Type) GetCore0fromworld4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable4FieldCore0fromworld4Mask) != 0
}

// SetCore0fromworld4 This bit is used to confirm world before enter entry 4
func (r *RegisterCore0statustable4Type) SetCore0fromworld4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable4FieldCore0fromworld4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable4FieldCore0fromworld4Mask)
	}
}

const (
	RegisterCore0statustable4FieldCore0fromentry4Shift = 1
	RegisterCore0statustable4FieldCore0fromentry4Mask  = 0x1e
)

// GetCore0fromentry4 This filed is used to confirm in which entry before enter entry 4
func (r *RegisterCore0statustable4Type) GetCore0fromentry4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable4FieldCore0fromentry4Mask) >> RegisterCore0statustable4FieldCore0fromentry4Shift)
}

// SetCore0fromentry4 This filed is used to confirm in which entry before enter entry 4
func (r *RegisterCore0statustable4Type) SetCore0fromentry4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable4FieldCore0fromentry4Mask)|(uint32(value)<<RegisterCore0statustable4FieldCore0fromentry4Shift))
}

const (
	RegisterCore0statustable4FieldCore0current4Shift = 5
	RegisterCore0statustable4FieldCore0current4Mask  = 0x20
)

// GetCore0current4 This bit is used to confirm whether the current state is in entry 4
func (r *RegisterCore0statustable4Type) GetCore0current4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable4FieldCore0current4Mask) != 0
}

// SetCore0current4 This bit is used to confirm whether the current state is in entry 4
func (r *RegisterCore0statustable4Type) SetCore0current4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable4FieldCore0current4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable4FieldCore0current4Mask)
	}
}

// RegisterCore0statustable5Type Status register of world switch of entry 5
type RegisterCore0statustable5Type uint32

func (r *RegisterCore0statustable5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0statustable5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0statustable5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0statustable5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0statustable5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0statustable5FieldCore0fromworld5Shift = 0
	RegisterCore0statustable5FieldCore0fromworld5Mask  = 0x1
)

// GetCore0fromworld5 This bit is used to confirm world before enter entry 5
func (r *RegisterCore0statustable5Type) GetCore0fromworld5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable5FieldCore0fromworld5Mask) != 0
}

// SetCore0fromworld5 This bit is used to confirm world before enter entry 5
func (r *RegisterCore0statustable5Type) SetCore0fromworld5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable5FieldCore0fromworld5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable5FieldCore0fromworld5Mask)
	}
}

const (
	RegisterCore0statustable5FieldCore0fromentry5Shift = 1
	RegisterCore0statustable5FieldCore0fromentry5Mask  = 0x1e
)

// GetCore0fromentry5 This filed is used to confirm in which entry before enter entry 5
func (r *RegisterCore0statustable5Type) GetCore0fromentry5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable5FieldCore0fromentry5Mask) >> RegisterCore0statustable5FieldCore0fromentry5Shift)
}

// SetCore0fromentry5 This filed is used to confirm in which entry before enter entry 5
func (r *RegisterCore0statustable5Type) SetCore0fromentry5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable5FieldCore0fromentry5Mask)|(uint32(value)<<RegisterCore0statustable5FieldCore0fromentry5Shift))
}

const (
	RegisterCore0statustable5FieldCore0current5Shift = 5
	RegisterCore0statustable5FieldCore0current5Mask  = 0x20
)

// GetCore0current5 This bit is used to confirm whether the current state is in entry 5
func (r *RegisterCore0statustable5Type) GetCore0current5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable5FieldCore0current5Mask) != 0
}

// SetCore0current5 This bit is used to confirm whether the current state is in entry 5
func (r *RegisterCore0statustable5Type) SetCore0current5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable5FieldCore0current5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable5FieldCore0current5Mask)
	}
}

// RegisterCore0statustable6Type Status register of world switch of entry 6
type RegisterCore0statustable6Type uint32

func (r *RegisterCore0statustable6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0statustable6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0statustable6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0statustable6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0statustable6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0statustable6FieldCore0fromworld6Shift = 0
	RegisterCore0statustable6FieldCore0fromworld6Mask  = 0x1
)

// GetCore0fromworld6 This bit is used to confirm world before enter entry 6
func (r *RegisterCore0statustable6Type) GetCore0fromworld6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable6FieldCore0fromworld6Mask) != 0
}

// SetCore0fromworld6 This bit is used to confirm world before enter entry 6
func (r *RegisterCore0statustable6Type) SetCore0fromworld6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable6FieldCore0fromworld6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable6FieldCore0fromworld6Mask)
	}
}

const (
	RegisterCore0statustable6FieldCore0fromentry6Shift = 1
	RegisterCore0statustable6FieldCore0fromentry6Mask  = 0x1e
)

// GetCore0fromentry6 This filed is used to confirm in which entry before enter entry 6
func (r *RegisterCore0statustable6Type) GetCore0fromentry6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable6FieldCore0fromentry6Mask) >> RegisterCore0statustable6FieldCore0fromentry6Shift)
}

// SetCore0fromentry6 This filed is used to confirm in which entry before enter entry 6
func (r *RegisterCore0statustable6Type) SetCore0fromentry6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable6FieldCore0fromentry6Mask)|(uint32(value)<<RegisterCore0statustable6FieldCore0fromentry6Shift))
}

const (
	RegisterCore0statustable6FieldCore0current6Shift = 5
	RegisterCore0statustable6FieldCore0current6Mask  = 0x20
)

// GetCore0current6 This bit is used to confirm whether the current state is in entry 6
func (r *RegisterCore0statustable6Type) GetCore0current6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable6FieldCore0current6Mask) != 0
}

// SetCore0current6 This bit is used to confirm whether the current state is in entry 6
func (r *RegisterCore0statustable6Type) SetCore0current6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable6FieldCore0current6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable6FieldCore0current6Mask)
	}
}

// RegisterCore0statustable7Type Status register of world switch of entry 7
type RegisterCore0statustable7Type uint32

func (r *RegisterCore0statustable7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0statustable7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0statustable7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0statustable7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0statustable7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0statustable7FieldCore0fromworld7Shift = 0
	RegisterCore0statustable7FieldCore0fromworld7Mask  = 0x1
)

// GetCore0fromworld7 This bit is used to confirm world before enter entry 7
func (r *RegisterCore0statustable7Type) GetCore0fromworld7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable7FieldCore0fromworld7Mask) != 0
}

// SetCore0fromworld7 This bit is used to confirm world before enter entry 7
func (r *RegisterCore0statustable7Type) SetCore0fromworld7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable7FieldCore0fromworld7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable7FieldCore0fromworld7Mask)
	}
}

const (
	RegisterCore0statustable7FieldCore0fromentry7Shift = 1
	RegisterCore0statustable7FieldCore0fromentry7Mask  = 0x1e
)

// GetCore0fromentry7 This filed is used to confirm in which entry before enter entry 7
func (r *RegisterCore0statustable7Type) GetCore0fromentry7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable7FieldCore0fromentry7Mask) >> RegisterCore0statustable7FieldCore0fromentry7Shift)
}

// SetCore0fromentry7 This filed is used to confirm in which entry before enter entry 7
func (r *RegisterCore0statustable7Type) SetCore0fromentry7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable7FieldCore0fromentry7Mask)|(uint32(value)<<RegisterCore0statustable7FieldCore0fromentry7Shift))
}

const (
	RegisterCore0statustable7FieldCore0current7Shift = 5
	RegisterCore0statustable7FieldCore0current7Mask  = 0x20
)

// GetCore0current7 This bit is used to confirm whether the current state is in entry 7
func (r *RegisterCore0statustable7Type) GetCore0current7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable7FieldCore0current7Mask) != 0
}

// SetCore0current7 This bit is used to confirm whether the current state is in entry 7
func (r *RegisterCore0statustable7Type) SetCore0current7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable7FieldCore0current7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable7FieldCore0current7Mask)
	}
}

// RegisterCore0statustable8Type Status register of world switch of entry 8
type RegisterCore0statustable8Type uint32

func (r *RegisterCore0statustable8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0statustable8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0statustable8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0statustable8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0statustable8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0statustable8FieldCore0fromworld8Shift = 0
	RegisterCore0statustable8FieldCore0fromworld8Mask  = 0x1
)

// GetCore0fromworld8 This bit is used to confirm world before enter entry 8
func (r *RegisterCore0statustable8Type) GetCore0fromworld8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable8FieldCore0fromworld8Mask) != 0
}

// SetCore0fromworld8 This bit is used to confirm world before enter entry 8
func (r *RegisterCore0statustable8Type) SetCore0fromworld8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable8FieldCore0fromworld8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable8FieldCore0fromworld8Mask)
	}
}

const (
	RegisterCore0statustable8FieldCore0fromentry8Shift = 1
	RegisterCore0statustable8FieldCore0fromentry8Mask  = 0x1e
)

// GetCore0fromentry8 This filed is used to confirm in which entry before enter entry 8
func (r *RegisterCore0statustable8Type) GetCore0fromentry8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable8FieldCore0fromentry8Mask) >> RegisterCore0statustable8FieldCore0fromentry8Shift)
}

// SetCore0fromentry8 This filed is used to confirm in which entry before enter entry 8
func (r *RegisterCore0statustable8Type) SetCore0fromentry8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable8FieldCore0fromentry8Mask)|(uint32(value)<<RegisterCore0statustable8FieldCore0fromentry8Shift))
}

const (
	RegisterCore0statustable8FieldCore0current8Shift = 5
	RegisterCore0statustable8FieldCore0current8Mask  = 0x20
)

// GetCore0current8 This bit is used to confirm whether the current state is in entry 8
func (r *RegisterCore0statustable8Type) GetCore0current8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable8FieldCore0current8Mask) != 0
}

// SetCore0current8 This bit is used to confirm whether the current state is in entry 8
func (r *RegisterCore0statustable8Type) SetCore0current8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable8FieldCore0current8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable8FieldCore0current8Mask)
	}
}

// RegisterCore0statustable9Type Status register of world switch of entry 9
type RegisterCore0statustable9Type uint32

func (r *RegisterCore0statustable9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0statustable9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0statustable9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0statustable9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0statustable9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0statustable9FieldCore0fromworld9Shift = 0
	RegisterCore0statustable9FieldCore0fromworld9Mask  = 0x1
)

// GetCore0fromworld9 This bit is used to confirm world before enter entry 9
func (r *RegisterCore0statustable9Type) GetCore0fromworld9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable9FieldCore0fromworld9Mask) != 0
}

// SetCore0fromworld9 This bit is used to confirm world before enter entry 9
func (r *RegisterCore0statustable9Type) SetCore0fromworld9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable9FieldCore0fromworld9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable9FieldCore0fromworld9Mask)
	}
}

const (
	RegisterCore0statustable9FieldCore0fromentry9Shift = 1
	RegisterCore0statustable9FieldCore0fromentry9Mask  = 0x1e
)

// GetCore0fromentry9 This filed is used to confirm in which entry before enter entry 9
func (r *RegisterCore0statustable9Type) GetCore0fromentry9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable9FieldCore0fromentry9Mask) >> RegisterCore0statustable9FieldCore0fromentry9Shift)
}

// SetCore0fromentry9 This filed is used to confirm in which entry before enter entry 9
func (r *RegisterCore0statustable9Type) SetCore0fromentry9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable9FieldCore0fromentry9Mask)|(uint32(value)<<RegisterCore0statustable9FieldCore0fromentry9Shift))
}

const (
	RegisterCore0statustable9FieldCore0current9Shift = 5
	RegisterCore0statustable9FieldCore0current9Mask  = 0x20
)

// GetCore0current9 This bit is used to confirm whether the current state is in entry 9
func (r *RegisterCore0statustable9Type) GetCore0current9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable9FieldCore0current9Mask) != 0
}

// SetCore0current9 This bit is used to confirm whether the current state is in entry 9
func (r *RegisterCore0statustable9Type) SetCore0current9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable9FieldCore0current9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable9FieldCore0current9Mask)
	}
}

// RegisterCore0statustable10Type Status register of world switch of entry 10
type RegisterCore0statustable10Type uint32

func (r *RegisterCore0statustable10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0statustable10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0statustable10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0statustable10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0statustable10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0statustable10FieldCore0fromworld10Shift = 0
	RegisterCore0statustable10FieldCore0fromworld10Mask  = 0x1
)

// GetCore0fromworld10 This bit is used to confirm world before enter entry 10
func (r *RegisterCore0statustable10Type) GetCore0fromworld10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable10FieldCore0fromworld10Mask) != 0
}

// SetCore0fromworld10 This bit is used to confirm world before enter entry 10
func (r *RegisterCore0statustable10Type) SetCore0fromworld10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable10FieldCore0fromworld10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable10FieldCore0fromworld10Mask)
	}
}

const (
	RegisterCore0statustable10FieldCore0fromentry10Shift = 1
	RegisterCore0statustable10FieldCore0fromentry10Mask  = 0x1e
)

// GetCore0fromentry10 This filed is used to confirm in which entry before enter entry 10
func (r *RegisterCore0statustable10Type) GetCore0fromentry10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable10FieldCore0fromentry10Mask) >> RegisterCore0statustable10FieldCore0fromentry10Shift)
}

// SetCore0fromentry10 This filed is used to confirm in which entry before enter entry 10
func (r *RegisterCore0statustable10Type) SetCore0fromentry10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable10FieldCore0fromentry10Mask)|(uint32(value)<<RegisterCore0statustable10FieldCore0fromentry10Shift))
}

const (
	RegisterCore0statustable10FieldCore0current10Shift = 5
	RegisterCore0statustable10FieldCore0current10Mask  = 0x20
)

// GetCore0current10 This bit is used to confirm whether the current state is in entry 10
func (r *RegisterCore0statustable10Type) GetCore0current10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable10FieldCore0current10Mask) != 0
}

// SetCore0current10 This bit is used to confirm whether the current state is in entry 10
func (r *RegisterCore0statustable10Type) SetCore0current10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable10FieldCore0current10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable10FieldCore0current10Mask)
	}
}

// RegisterCore0statustable11Type Status register of world switch of entry 11
type RegisterCore0statustable11Type uint32

func (r *RegisterCore0statustable11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0statustable11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0statustable11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0statustable11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0statustable11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0statustable11FieldCore0fromworld11Shift = 0
	RegisterCore0statustable11FieldCore0fromworld11Mask  = 0x1
)

// GetCore0fromworld11 This bit is used to confirm world before enter entry 11
func (r *RegisterCore0statustable11Type) GetCore0fromworld11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable11FieldCore0fromworld11Mask) != 0
}

// SetCore0fromworld11 This bit is used to confirm world before enter entry 11
func (r *RegisterCore0statustable11Type) SetCore0fromworld11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable11FieldCore0fromworld11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable11FieldCore0fromworld11Mask)
	}
}

const (
	RegisterCore0statustable11FieldCore0fromentry11Shift = 1
	RegisterCore0statustable11FieldCore0fromentry11Mask  = 0x1e
)

// GetCore0fromentry11 This filed is used to confirm in which entry before enter entry 11
func (r *RegisterCore0statustable11Type) GetCore0fromentry11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable11FieldCore0fromentry11Mask) >> RegisterCore0statustable11FieldCore0fromentry11Shift)
}

// SetCore0fromentry11 This filed is used to confirm in which entry before enter entry 11
func (r *RegisterCore0statustable11Type) SetCore0fromentry11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable11FieldCore0fromentry11Mask)|(uint32(value)<<RegisterCore0statustable11FieldCore0fromentry11Shift))
}

const (
	RegisterCore0statustable11FieldCore0current11Shift = 5
	RegisterCore0statustable11FieldCore0current11Mask  = 0x20
)

// GetCore0current11 This bit is used to confirm whether the current state is in entry 11
func (r *RegisterCore0statustable11Type) GetCore0current11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable11FieldCore0current11Mask) != 0
}

// SetCore0current11 This bit is used to confirm whether the current state is in entry 11
func (r *RegisterCore0statustable11Type) SetCore0current11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable11FieldCore0current11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable11FieldCore0current11Mask)
	}
}

// RegisterCore0statustable12Type Status register of world switch of entry 12
type RegisterCore0statustable12Type uint32

func (r *RegisterCore0statustable12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0statustable12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0statustable12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0statustable12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0statustable12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0statustable12FieldCore0fromworld12Shift = 0
	RegisterCore0statustable12FieldCore0fromworld12Mask  = 0x1
)

// GetCore0fromworld12 This bit is used to confirm world before enter entry 12
func (r *RegisterCore0statustable12Type) GetCore0fromworld12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable12FieldCore0fromworld12Mask) != 0
}

// SetCore0fromworld12 This bit is used to confirm world before enter entry 12
func (r *RegisterCore0statustable12Type) SetCore0fromworld12(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable12FieldCore0fromworld12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable12FieldCore0fromworld12Mask)
	}
}

const (
	RegisterCore0statustable12FieldCore0fromentry12Shift = 1
	RegisterCore0statustable12FieldCore0fromentry12Mask  = 0x1e
)

// GetCore0fromentry12 This filed is used to confirm in which entry before enter entry 12
func (r *RegisterCore0statustable12Type) GetCore0fromentry12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable12FieldCore0fromentry12Mask) >> RegisterCore0statustable12FieldCore0fromentry12Shift)
}

// SetCore0fromentry12 This filed is used to confirm in which entry before enter entry 12
func (r *RegisterCore0statustable12Type) SetCore0fromentry12(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable12FieldCore0fromentry12Mask)|(uint32(value)<<RegisterCore0statustable12FieldCore0fromentry12Shift))
}

const (
	RegisterCore0statustable12FieldCore0current12Shift = 5
	RegisterCore0statustable12FieldCore0current12Mask  = 0x20
)

// GetCore0current12 This bit is used to confirm whether the current state is in entry 12
func (r *RegisterCore0statustable12Type) GetCore0current12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable12FieldCore0current12Mask) != 0
}

// SetCore0current12 This bit is used to confirm whether the current state is in entry 12
func (r *RegisterCore0statustable12Type) SetCore0current12(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable12FieldCore0current12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable12FieldCore0current12Mask)
	}
}

// RegisterCore0statustable13Type Status register of world switch of entry 13
type RegisterCore0statustable13Type uint32

func (r *RegisterCore0statustable13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0statustable13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0statustable13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0statustable13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0statustable13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0statustable13FieldCore0fromworld13Shift = 0
	RegisterCore0statustable13FieldCore0fromworld13Mask  = 0x1
)

// GetCore0fromworld13 This bit is used to confirm world before enter entry 13
func (r *RegisterCore0statustable13Type) GetCore0fromworld13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable13FieldCore0fromworld13Mask) != 0
}

// SetCore0fromworld13 This bit is used to confirm world before enter entry 13
func (r *RegisterCore0statustable13Type) SetCore0fromworld13(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable13FieldCore0fromworld13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable13FieldCore0fromworld13Mask)
	}
}

const (
	RegisterCore0statustable13FieldCore0fromentry13Shift = 1
	RegisterCore0statustable13FieldCore0fromentry13Mask  = 0x1e
)

// GetCore0fromentry13 This filed is used to confirm in which entry before enter entry 13
func (r *RegisterCore0statustable13Type) GetCore0fromentry13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable13FieldCore0fromentry13Mask) >> RegisterCore0statustable13FieldCore0fromentry13Shift)
}

// SetCore0fromentry13 This filed is used to confirm in which entry before enter entry 13
func (r *RegisterCore0statustable13Type) SetCore0fromentry13(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable13FieldCore0fromentry13Mask)|(uint32(value)<<RegisterCore0statustable13FieldCore0fromentry13Shift))
}

const (
	RegisterCore0statustable13FieldCore0current13Shift = 5
	RegisterCore0statustable13FieldCore0current13Mask  = 0x20
)

// GetCore0current13 This bit is used to confirm whether the current state is in entry 13
func (r *RegisterCore0statustable13Type) GetCore0current13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustable13FieldCore0current13Mask) != 0
}

// SetCore0current13 This bit is used to confirm whether the current state is in entry 13
func (r *RegisterCore0statustable13Type) SetCore0current13(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0statustable13FieldCore0current13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustable13FieldCore0current13Mask)
	}
}

// RegisterCore0statustablecurrentType Status register of statustable current
type RegisterCore0statustablecurrentType uint32

func (r *RegisterCore0statustablecurrentType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0statustablecurrentType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0statustablecurrentType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0statustablecurrentType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0statustablecurrentType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0statustablecurrentFieldCore0statustablecurrentShift = 1
	RegisterCore0statustablecurrentFieldCore0statustablecurrentMask  = 0x3ffe
)

// GetCore0statustablecurrent This field is used to quickly read and rewrite the current field of all STATUSTABLE registers,for example,bit 1 represents the current field of STATUSTABLE1,bit2 represents the current field of STATUSTABLE2
func (r *RegisterCore0statustablecurrentType) GetCore0statustablecurrent() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore0statustablecurrentFieldCore0statustablecurrentMask) >> RegisterCore0statustablecurrentFieldCore0statustablecurrentShift)
}

// SetCore0statustablecurrent This field is used to quickly read and rewrite the current field of all STATUSTABLE registers,for example,bit 1 represents the current field of STATUSTABLE1,bit2 represents the current field of STATUSTABLE2
func (r *RegisterCore0statustablecurrentType) SetCore0statustablecurrent(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0statustablecurrentFieldCore0statustablecurrentMask)|(uint32(value)<<RegisterCore0statustablecurrentFieldCore0statustablecurrentShift))
}

// RegisterCore0messageaddrType Clear writer_buffer write address configuration register
type RegisterCore0messageaddrType uint32

func (r *RegisterCore0messageaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0messageaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0messageaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0messageaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0messageaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0messageaddrFieldCore0messageaddrShift = 0
	RegisterCore0messageaddrFieldCore0messageaddrMask  = 0xffffffff
)

// GetCore0messageaddr This field is used to set address that need to write when enter WORLD0
func (r *RegisterCore0messageaddrType) GetCore0messageaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0messageaddrFieldCore0messageaddrMask) >> RegisterCore0messageaddrFieldCore0messageaddrShift)
}

// SetCore0messageaddr This field is used to set address that need to write when enter WORLD0
func (r *RegisterCore0messageaddrType) SetCore0messageaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0messageaddrFieldCore0messageaddrMask)|(uint32(value)<<RegisterCore0messageaddrFieldCore0messageaddrShift))
}

// RegisterCore0messagemaxType Clear writer_buffer write number configuration register
type RegisterCore0messagemaxType uint32

func (r *RegisterCore0messagemaxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0messagemaxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0messagemaxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0messagemaxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0messagemaxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0messagemaxFieldCore0messagemaxShift = 0
	RegisterCore0messagemaxFieldCore0messagemaxMask  = 0xf
)

// GetCore0messagemax This filed is used to set the max value of clear write_buffer
func (r *RegisterCore0messagemaxType) GetCore0messagemax() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0messagemaxFieldCore0messagemaxMask) >> RegisterCore0messagemaxFieldCore0messagemaxShift)
}

// SetCore0messagemax This filed is used to set the max value of clear write_buffer
func (r *RegisterCore0messagemaxType) SetCore0messagemax(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0messagemaxFieldCore0messagemaxMask)|(uint32(value)<<RegisterCore0messagemaxFieldCore0messagemaxShift))
}

// RegisterCore0messagephaseType Clear writer_buffer status register
type RegisterCore0messagephaseType uint32

func (r *RegisterCore0messagephaseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0messagephaseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0messagephaseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0messagephaseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0messagephaseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0messagephaseFieldCore0messagematchShift = 0
	RegisterCore0messagephaseFieldCore0messagematchMask  = 0x1
)

// GetCore0messagematch This bit indicates whether the check is successful
func (r *RegisterCore0messagephaseType) GetCore0messagematch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0messagephaseFieldCore0messagematchMask) != 0
}

const (
	RegisterCore0messagephaseFieldCore0messageexpectShift = 1
	RegisterCore0messagephaseFieldCore0messageexpectMask  = 0x1e
)

// GetCore0messageexpect This field indicates the data to be written next time
func (r *RegisterCore0messagephaseType) GetCore0messageexpect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0messagephaseFieldCore0messageexpectMask) >> RegisterCore0messagephaseFieldCore0messageexpectShift)
}

const (
	RegisterCore0messagephaseFieldCore0messagedataphaseShift = 5
	RegisterCore0messagephaseFieldCore0messagedataphaseMask  = 0x20
)

// GetCore0messagedataphase If this bit is 1, it means that is checking clear write_buffer operation,and is checking data
func (r *RegisterCore0messagephaseType) GetCore0messagedataphase() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0messagephaseFieldCore0messagedataphaseMask) != 0
}

const (
	RegisterCore0messagephaseFieldCore0messageaddressphaseShift = 6
	RegisterCore0messagephaseFieldCore0messageaddressphaseMask  = 0x40
)

// GetCore0messageaddressphase If this bit is 1, it means that is checking clear write_buffer operation,and is checking address.
func (r *RegisterCore0messagephaseType) GetCore0messageaddressphase() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0messagephaseFieldCore0messageaddressphaseMask) != 0
}

// RegisterCore0worldtriggeraddrType Core_0 trigger address configuration Register
type RegisterCore0worldtriggeraddrType uint32

func (r *RegisterCore0worldtriggeraddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0worldtriggeraddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0worldtriggeraddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0worldtriggeraddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0worldtriggeraddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0worldtriggeraddrFieldCore0worldtriggeraddrShift = 0
	RegisterCore0worldtriggeraddrFieldCore0worldtriggeraddrMask  = 0xffffffff
)

// GetCore0worldtriggeraddr This field is used to configure the entry address from WORLD0 to WORLD1,when the CPU executes to this address,switch to WORLD1
func (r *RegisterCore0worldtriggeraddrType) GetCore0worldtriggeraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0worldtriggeraddrFieldCore0worldtriggeraddrMask) >> RegisterCore0worldtriggeraddrFieldCore0worldtriggeraddrShift)
}

// SetCore0worldtriggeraddr This field is used to configure the entry address from WORLD0 to WORLD1,when the CPU executes to this address,switch to WORLD1
func (r *RegisterCore0worldtriggeraddrType) SetCore0worldtriggeraddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0worldtriggeraddrFieldCore0worldtriggeraddrMask)|(uint32(value)<<RegisterCore0worldtriggeraddrFieldCore0worldtriggeraddrShift))
}

// RegisterCore0worldprepareType Core_0 prepare world configuration Register
type RegisterCore0worldprepareType uint32

func (r *RegisterCore0worldprepareType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0worldprepareType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0worldprepareType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0worldprepareType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0worldprepareType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0worldprepareFieldCore0worldprepareShift = 0
	RegisterCore0worldprepareFieldCore0worldprepareMask  = 0x3
)

// GetCore0worldprepare This field to used to set world to enter, 2'b01 means WORLD0, 2'b10 means WORLD1
func (r *RegisterCore0worldprepareType) GetCore0worldprepare() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0worldprepareFieldCore0worldprepareMask) >> RegisterCore0worldprepareFieldCore0worldprepareShift)
}

// SetCore0worldprepare This field to used to set world to enter, 2'b01 means WORLD0, 2'b10 means WORLD1
func (r *RegisterCore0worldprepareType) SetCore0worldprepare(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0worldprepareFieldCore0worldprepareMask)|(uint32(value)<<RegisterCore0worldprepareFieldCore0worldprepareShift))
}

// RegisterCore0worldupdateType Core_0 configuration update register
type RegisterCore0worldupdateType uint32

func (r *RegisterCore0worldupdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0worldupdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0worldupdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0worldupdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0worldupdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0worldupdateFieldCore0updateShift = 0
	RegisterCore0worldupdateFieldCore0updateMask  = 0xffffffff
)

// SetCore0update This field is used to update configuration completed, can write any value,the hardware only checks the write operation of this register and does not case about its value
func (r *RegisterCore0worldupdateType) SetCore0update(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0worldupdateFieldCore0updateMask)|(uint32(value)<<RegisterCore0worldupdateFieldCore0updateShift))
}

// RegisterCore0worldcancelType Core_0 configuration cancel register
type RegisterCore0worldcancelType uint32

func (r *RegisterCore0worldcancelType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0worldcancelType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0worldcancelType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0worldcancelType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0worldcancelType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0worldcancelFieldCore0worldcancelShift = 0
	RegisterCore0worldcancelFieldCore0worldcancelMask  = 0xffffffff
)

// SetCore0worldcancel This field is used to cancel switch world configuration,if the trigger address and update configuration complete,use this register to cancel world switch, jujst need write any value,the hardware only checks the write operation of this register and does not case about its value
func (r *RegisterCore0worldcancelType) SetCore0worldcancel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0worldcancelFieldCore0worldcancelMask)|(uint32(value)<<RegisterCore0worldcancelFieldCore0worldcancelShift))
}

// RegisterCore0worldiram0Type Core_0 Iram0 world register
type RegisterCore0worldiram0Type uint32

func (r *RegisterCore0worldiram0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0worldiram0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0worldiram0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0worldiram0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0worldiram0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0worldiram0FieldCore0worldiram0Shift = 0
	RegisterCore0worldiram0FieldCore0worldiram0Mask  = 0x3
)

// GetCore0worldiram0 this field is used to read current world of Iram0 bus
func (r *RegisterCore0worldiram0Type) GetCore0worldiram0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0worldiram0FieldCore0worldiram0Mask) >> RegisterCore0worldiram0FieldCore0worldiram0Shift)
}

// SetCore0worldiram0 this field is used to read current world of Iram0 bus
func (r *RegisterCore0worldiram0Type) SetCore0worldiram0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0worldiram0FieldCore0worldiram0Mask)|(uint32(value)<<RegisterCore0worldiram0FieldCore0worldiram0Shift))
}

// RegisterCore0worlddram0pifType Core_0 dram0 and PIF world register
type RegisterCore0worlddram0pifType uint32

func (r *RegisterCore0worlddram0pifType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0worlddram0pifType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0worlddram0pifType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0worlddram0pifType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0worlddram0pifType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0worlddram0pifFieldCore0worlddram0pifShift = 0
	RegisterCore0worlddram0pifFieldCore0worlddram0pifMask  = 0x3
)

// GetCore0worlddram0pif this field is used to read current world of Dram0 bus and PIF bus
func (r *RegisterCore0worlddram0pifType) GetCore0worlddram0pif() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore0worlddram0pifFieldCore0worlddram0pifMask) >> RegisterCore0worlddram0pifFieldCore0worlddram0pifShift)
}

// SetCore0worlddram0pif this field is used to read current world of Dram0 bus and PIF bus
func (r *RegisterCore0worlddram0pifType) SetCore0worlddram0pif(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0worlddram0pifFieldCore0worlddram0pifMask)|(uint32(value)<<RegisterCore0worlddram0pifFieldCore0worlddram0pifShift))
}

// RegisterCore0worldphaseType Core_0 world status register
type RegisterCore0worldphaseType uint32

func (r *RegisterCore0worldphaseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0worldphaseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0worldphaseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0worldphaseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0worldphaseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0worldphaseFieldCore0worldphaseShift = 0
	RegisterCore0worldphaseFieldCore0worldphaseMask  = 0x1
)

// GetCore0worldphase This bit indicates whether is preparing to switch to WORLD1, 1 means value.
func (r *RegisterCore0worldphaseType) GetCore0worldphase() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0worldphaseFieldCore0worldphaseMask) != 0
}

// RegisterCore0nmimaskenableType Core_0 NMI mask enable register
type RegisterCore0nmimaskenableType uint32

func (r *RegisterCore0nmimaskenableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0nmimaskenableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0nmimaskenableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0nmimaskenableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0nmimaskenableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0nmimaskenableFieldCore0nmimaskenableShift = 0
	RegisterCore0nmimaskenableFieldCore0nmimaskenableMask  = 0xffffffff
)

// SetCore0nmimaskenable this field is used to set NMI mask,it can write any value,when write this register,the hardware start masking NMI interrupt
func (r *RegisterCore0nmimaskenableType) SetCore0nmimaskenable(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0nmimaskenableFieldCore0nmimaskenableMask)|(uint32(value)<<RegisterCore0nmimaskenableFieldCore0nmimaskenableShift))
}

// RegisterCore0nmimasktriggeraddrType Core_0 NMI mask trigger address register
type RegisterCore0nmimasktriggeraddrType uint32

func (r *RegisterCore0nmimasktriggeraddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0nmimasktriggeraddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0nmimasktriggeraddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0nmimasktriggeraddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0nmimasktriggeraddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0nmimasktriggeraddrFieldCore0nmimasktriggeraddrShift = 0
	RegisterCore0nmimasktriggeraddrFieldCore0nmimasktriggeraddrMask  = 0xffffffff
)

// GetCore0nmimasktriggeraddr this field to used to set trigger address, when CPU executes to this address,NMI mask automatically fails
func (r *RegisterCore0nmimasktriggeraddrType) GetCore0nmimasktriggeraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore0nmimasktriggeraddrFieldCore0nmimasktriggeraddrMask) >> RegisterCore0nmimasktriggeraddrFieldCore0nmimasktriggeraddrShift)
}

// SetCore0nmimasktriggeraddr this field to used to set trigger address, when CPU executes to this address,NMI mask automatically fails
func (r *RegisterCore0nmimasktriggeraddrType) SetCore0nmimasktriggeraddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0nmimasktriggeraddrFieldCore0nmimasktriggeraddrMask)|(uint32(value)<<RegisterCore0nmimasktriggeraddrFieldCore0nmimasktriggeraddrShift))
}

// RegisterCore0nmimaskdisableType Core_0 NMI mask disable register
type RegisterCore0nmimaskdisableType uint32

func (r *RegisterCore0nmimaskdisableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0nmimaskdisableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0nmimaskdisableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0nmimaskdisableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0nmimaskdisableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0nmimaskdisableFieldCore0nmimaskdisableShift = 0
	RegisterCore0nmimaskdisableFieldCore0nmimaskdisableMask  = 0xffffffff
)

// SetCore0nmimaskdisable this field is used to disable NMI mask,it will not take effect immediately,only when the CPU executes to the trigger address will it start to cancel NMI mask
func (r *RegisterCore0nmimaskdisableType) SetCore0nmimaskdisable(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0nmimaskdisableFieldCore0nmimaskdisableMask)|(uint32(value)<<RegisterCore0nmimaskdisableFieldCore0nmimaskdisableShift))
}

// RegisterCore0nmimaskcancleType Core_0 NMI mask disable register
type RegisterCore0nmimaskcancleType uint32

func (r *RegisterCore0nmimaskcancleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0nmimaskcancleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0nmimaskcancleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0nmimaskcancleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0nmimaskcancleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0nmimaskcancleFieldCore0nmimaskcancelShift = 0
	RegisterCore0nmimaskcancleFieldCore0nmimaskcancelMask  = 0xffffffff
)

// SetCore0nmimaskcancel this field is used to cancel NMI mask disable function.
func (r *RegisterCore0nmimaskcancleType) SetCore0nmimaskcancel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore0nmimaskcancleFieldCore0nmimaskcancelMask)|(uint32(value)<<RegisterCore0nmimaskcancleFieldCore0nmimaskcancelShift))
}

// RegisterCore0nmimaskType Core_0 NMI mask register
type RegisterCore0nmimaskType uint32

func (r *RegisterCore0nmimaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0nmimaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0nmimaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0nmimaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0nmimaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0nmimaskFieldCore0nmimaskShift = 0
	RegisterCore0nmimaskFieldCore0nmimaskMask  = 0x1
)

// GetCore0nmimask this bit is used to mask NMI interrupt,it can directly mask NMI interrupt
func (r *RegisterCore0nmimaskType) GetCore0nmimask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0nmimaskFieldCore0nmimaskMask) != 0
}

// SetCore0nmimask this bit is used to mask NMI interrupt,it can directly mask NMI interrupt
func (r *RegisterCore0nmimaskType) SetCore0nmimask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore0nmimaskFieldCore0nmimaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore0nmimaskFieldCore0nmimaskMask)
	}
}

// RegisterCore0nmimaskphaseType Core_0 NMI mask phase register
type RegisterCore0nmimaskphaseType uint32

func (r *RegisterCore0nmimaskphaseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore0nmimaskphaseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore0nmimaskphaseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore0nmimaskphaseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore0nmimaskphaseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore0nmimaskphaseFieldCore0nmimaskphaseShift = 0
	RegisterCore0nmimaskphaseFieldCore0nmimaskphaseMask  = 0x1
)

// GetCore0nmimaskphase this bit is used to indicates whether the NMI interrupt is being masked, 1 means NMI interrupt is being masked
func (r *RegisterCore0nmimaskphaseType) GetCore0nmimaskphase() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore0nmimaskphaseFieldCore0nmimaskphaseMask) != 0
}

// RegisterCore1entry1addrType Core_1 Entry 1 address configuration Register
type RegisterCore1entry1addrType uint32

func (r *RegisterCore1entry1addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1entry1addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1entry1addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1entry1addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1entry1addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1entry1addrFieldCore1entry1addrShift = 0
	RegisterCore1entry1addrFieldCore1entry1addrMask  = 0xffffffff
)

// GetCore1entry1addr Core_1 Entry 1 address from WORLD1 to WORLD0
func (r *RegisterCore1entry1addrType) GetCore1entry1addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1entry1addrFieldCore1entry1addrMask) >> RegisterCore1entry1addrFieldCore1entry1addrShift)
}

// SetCore1entry1addr Core_1 Entry 1 address from WORLD1 to WORLD0
func (r *RegisterCore1entry1addrType) SetCore1entry1addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1entry1addrFieldCore1entry1addrMask)|(uint32(value)<<RegisterCore1entry1addrFieldCore1entry1addrShift))
}

// RegisterCore1entry2addrType Core_1 Entry 2 address configuration Register
type RegisterCore1entry2addrType uint32

func (r *RegisterCore1entry2addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1entry2addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1entry2addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1entry2addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1entry2addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1entry2addrFieldCore1entry2addrShift = 0
	RegisterCore1entry2addrFieldCore1entry2addrMask  = 0xffffffff
)

// GetCore1entry2addr Core_1 Entry 2 address from WORLD1 to WORLD0
func (r *RegisterCore1entry2addrType) GetCore1entry2addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1entry2addrFieldCore1entry2addrMask) >> RegisterCore1entry2addrFieldCore1entry2addrShift)
}

// SetCore1entry2addr Core_1 Entry 2 address from WORLD1 to WORLD0
func (r *RegisterCore1entry2addrType) SetCore1entry2addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1entry2addrFieldCore1entry2addrMask)|(uint32(value)<<RegisterCore1entry2addrFieldCore1entry2addrShift))
}

// RegisterCore1entry3addrType Core_1 Entry 3 address configuration Register
type RegisterCore1entry3addrType uint32

func (r *RegisterCore1entry3addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1entry3addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1entry3addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1entry3addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1entry3addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1entry3addrFieldCore1entry3addrShift = 0
	RegisterCore1entry3addrFieldCore1entry3addrMask  = 0xffffffff
)

// GetCore1entry3addr Core_1 Entry 3 address from WORLD1 to WORLD0
func (r *RegisterCore1entry3addrType) GetCore1entry3addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1entry3addrFieldCore1entry3addrMask) >> RegisterCore1entry3addrFieldCore1entry3addrShift)
}

// SetCore1entry3addr Core_1 Entry 3 address from WORLD1 to WORLD0
func (r *RegisterCore1entry3addrType) SetCore1entry3addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1entry3addrFieldCore1entry3addrMask)|(uint32(value)<<RegisterCore1entry3addrFieldCore1entry3addrShift))
}

// RegisterCore1entry4addrType Core_1 Entry 4 address configuration Register
type RegisterCore1entry4addrType uint32

func (r *RegisterCore1entry4addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1entry4addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1entry4addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1entry4addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1entry4addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1entry4addrFieldCore1entry4addrShift = 0
	RegisterCore1entry4addrFieldCore1entry4addrMask  = 0xffffffff
)

// GetCore1entry4addr Core_1 Entry 4 address from WORLD1 to WORLD0
func (r *RegisterCore1entry4addrType) GetCore1entry4addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1entry4addrFieldCore1entry4addrMask) >> RegisterCore1entry4addrFieldCore1entry4addrShift)
}

// SetCore1entry4addr Core_1 Entry 4 address from WORLD1 to WORLD0
func (r *RegisterCore1entry4addrType) SetCore1entry4addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1entry4addrFieldCore1entry4addrMask)|(uint32(value)<<RegisterCore1entry4addrFieldCore1entry4addrShift))
}

// RegisterCore1entry5addrType Core_1 Entry 5 address configuration Register
type RegisterCore1entry5addrType uint32

func (r *RegisterCore1entry5addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1entry5addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1entry5addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1entry5addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1entry5addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1entry5addrFieldCore1entry5addrShift = 0
	RegisterCore1entry5addrFieldCore1entry5addrMask  = 0xffffffff
)

// GetCore1entry5addr Core_1 Entry 5 address from WORLD1 to WORLD0
func (r *RegisterCore1entry5addrType) GetCore1entry5addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1entry5addrFieldCore1entry5addrMask) >> RegisterCore1entry5addrFieldCore1entry5addrShift)
}

// SetCore1entry5addr Core_1 Entry 5 address from WORLD1 to WORLD0
func (r *RegisterCore1entry5addrType) SetCore1entry5addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1entry5addrFieldCore1entry5addrMask)|(uint32(value)<<RegisterCore1entry5addrFieldCore1entry5addrShift))
}

// RegisterCore1entry6addrType Core_1 Entry 6 address configuration Register
type RegisterCore1entry6addrType uint32

func (r *RegisterCore1entry6addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1entry6addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1entry6addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1entry6addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1entry6addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1entry6addrFieldCore1entry6addrShift = 0
	RegisterCore1entry6addrFieldCore1entry6addrMask  = 0xffffffff
)

// GetCore1entry6addr Core_1 Entry 6 address from WORLD1 to WORLD0
func (r *RegisterCore1entry6addrType) GetCore1entry6addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1entry6addrFieldCore1entry6addrMask) >> RegisterCore1entry6addrFieldCore1entry6addrShift)
}

// SetCore1entry6addr Core_1 Entry 6 address from WORLD1 to WORLD0
func (r *RegisterCore1entry6addrType) SetCore1entry6addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1entry6addrFieldCore1entry6addrMask)|(uint32(value)<<RegisterCore1entry6addrFieldCore1entry6addrShift))
}

// RegisterCore1entry7addrType Core_1 Entry 7 address configuration Register
type RegisterCore1entry7addrType uint32

func (r *RegisterCore1entry7addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1entry7addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1entry7addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1entry7addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1entry7addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1entry7addrFieldCore1entry7addrShift = 0
	RegisterCore1entry7addrFieldCore1entry7addrMask  = 0xffffffff
)

// GetCore1entry7addr Core_1 Entry 7 address from WORLD1 to WORLD0
func (r *RegisterCore1entry7addrType) GetCore1entry7addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1entry7addrFieldCore1entry7addrMask) >> RegisterCore1entry7addrFieldCore1entry7addrShift)
}

// SetCore1entry7addr Core_1 Entry 7 address from WORLD1 to WORLD0
func (r *RegisterCore1entry7addrType) SetCore1entry7addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1entry7addrFieldCore1entry7addrMask)|(uint32(value)<<RegisterCore1entry7addrFieldCore1entry7addrShift))
}

// RegisterCore1entry8addrType Core_1 Entry 8 address configuration Register
type RegisterCore1entry8addrType uint32

func (r *RegisterCore1entry8addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1entry8addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1entry8addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1entry8addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1entry8addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1entry8addrFieldCore1entry8addrShift = 0
	RegisterCore1entry8addrFieldCore1entry8addrMask  = 0xffffffff
)

// GetCore1entry8addr Core_1 Entry 8 address from WORLD1 to WORLD0
func (r *RegisterCore1entry8addrType) GetCore1entry8addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1entry8addrFieldCore1entry8addrMask) >> RegisterCore1entry8addrFieldCore1entry8addrShift)
}

// SetCore1entry8addr Core_1 Entry 8 address from WORLD1 to WORLD0
func (r *RegisterCore1entry8addrType) SetCore1entry8addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1entry8addrFieldCore1entry8addrMask)|(uint32(value)<<RegisterCore1entry8addrFieldCore1entry8addrShift))
}

// RegisterCore1entry9addrType Core_1 Entry 9 address configuration Register
type RegisterCore1entry9addrType uint32

func (r *RegisterCore1entry9addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1entry9addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1entry9addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1entry9addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1entry9addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1entry9addrFieldCore1entry9addrShift = 0
	RegisterCore1entry9addrFieldCore1entry9addrMask  = 0xffffffff
)

// GetCore1entry9addr Core_1 Entry 9 address from WORLD1 to WORLD0
func (r *RegisterCore1entry9addrType) GetCore1entry9addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1entry9addrFieldCore1entry9addrMask) >> RegisterCore1entry9addrFieldCore1entry9addrShift)
}

// SetCore1entry9addr Core_1 Entry 9 address from WORLD1 to WORLD0
func (r *RegisterCore1entry9addrType) SetCore1entry9addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1entry9addrFieldCore1entry9addrMask)|(uint32(value)<<RegisterCore1entry9addrFieldCore1entry9addrShift))
}

// RegisterCore1entry10addrType Core_1 Entry 10 address configuration Register
type RegisterCore1entry10addrType uint32

func (r *RegisterCore1entry10addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1entry10addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1entry10addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1entry10addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1entry10addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1entry10addrFieldCore1entry10addrShift = 0
	RegisterCore1entry10addrFieldCore1entry10addrMask  = 0xffffffff
)

// GetCore1entry10addr Core_1 Entry 10 address from WORLD1 to WORLD0
func (r *RegisterCore1entry10addrType) GetCore1entry10addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1entry10addrFieldCore1entry10addrMask) >> RegisterCore1entry10addrFieldCore1entry10addrShift)
}

// SetCore1entry10addr Core_1 Entry 10 address from WORLD1 to WORLD0
func (r *RegisterCore1entry10addrType) SetCore1entry10addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1entry10addrFieldCore1entry10addrMask)|(uint32(value)<<RegisterCore1entry10addrFieldCore1entry10addrShift))
}

// RegisterCore1entry11addrType Core_1 Entry 11 address configuration Register
type RegisterCore1entry11addrType uint32

func (r *RegisterCore1entry11addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1entry11addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1entry11addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1entry11addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1entry11addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1entry11addrFieldCore1entry11addrShift = 0
	RegisterCore1entry11addrFieldCore1entry11addrMask  = 0xffffffff
)

// GetCore1entry11addr Core_1 Entry 11 address from WORLD1 to WORLD0
func (r *RegisterCore1entry11addrType) GetCore1entry11addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1entry11addrFieldCore1entry11addrMask) >> RegisterCore1entry11addrFieldCore1entry11addrShift)
}

// SetCore1entry11addr Core_1 Entry 11 address from WORLD1 to WORLD0
func (r *RegisterCore1entry11addrType) SetCore1entry11addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1entry11addrFieldCore1entry11addrMask)|(uint32(value)<<RegisterCore1entry11addrFieldCore1entry11addrShift))
}

// RegisterCore1entry12addrType Core_1 Entry 12 address configuration Register
type RegisterCore1entry12addrType uint32

func (r *RegisterCore1entry12addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1entry12addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1entry12addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1entry12addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1entry12addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1entry12addrFieldCore1entry12addrShift = 0
	RegisterCore1entry12addrFieldCore1entry12addrMask  = 0xffffffff
)

// GetCore1entry12addr Core_1 Entry 12 address from WORLD1 to WORLD0
func (r *RegisterCore1entry12addrType) GetCore1entry12addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1entry12addrFieldCore1entry12addrMask) >> RegisterCore1entry12addrFieldCore1entry12addrShift)
}

// SetCore1entry12addr Core_1 Entry 12 address from WORLD1 to WORLD0
func (r *RegisterCore1entry12addrType) SetCore1entry12addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1entry12addrFieldCore1entry12addrMask)|(uint32(value)<<RegisterCore1entry12addrFieldCore1entry12addrShift))
}

// RegisterCore1entry13addrType Core_1 Entry 13 address configuration Register
type RegisterCore1entry13addrType uint32

func (r *RegisterCore1entry13addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1entry13addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1entry13addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1entry13addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1entry13addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1entry13addrFieldCore1entry13addrShift = 0
	RegisterCore1entry13addrFieldCore1entry13addrMask  = 0xffffffff
)

// GetCore1entry13addr Core_1 Entry 13 address from WORLD1 to WORLD0
func (r *RegisterCore1entry13addrType) GetCore1entry13addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1entry13addrFieldCore1entry13addrMask) >> RegisterCore1entry13addrFieldCore1entry13addrShift)
}

// SetCore1entry13addr Core_1 Entry 13 address from WORLD1 to WORLD0
func (r *RegisterCore1entry13addrType) SetCore1entry13addr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1entry13addrFieldCore1entry13addrMask)|(uint32(value)<<RegisterCore1entry13addrFieldCore1entry13addrShift))
}

// RegisterCore1entrycheckType Core_1 Entry check configuration Register
type RegisterCore1entrycheckType uint32

func (r *RegisterCore1entrycheckType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1entrycheckType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1entrycheckType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1entrycheckType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1entrycheckType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1entrycheckFieldCore1entrycheckShift = 1
	RegisterCore1entrycheckFieldCore1entrycheckMask  = 0x3ffe
)

// GetCore1entrycheck This filed is used to enable entry address check
func (r *RegisterCore1entrycheckType) GetCore1entrycheck() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore1entrycheckFieldCore1entrycheckMask) >> RegisterCore1entrycheckFieldCore1entrycheckShift)
}

// SetCore1entrycheck This filed is used to enable entry address check
func (r *RegisterCore1entrycheckType) SetCore1entrycheck(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1entrycheckFieldCore1entrycheckMask)|(uint32(value)<<RegisterCore1entrycheckFieldCore1entrycheckShift))
}

// RegisterCore1statustable1Type Status register of world switch of entry 1
type RegisterCore1statustable1Type uint32

func (r *RegisterCore1statustable1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1statustable1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1statustable1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1statustable1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1statustable1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1statustable1FieldCore1fromworld1Shift = 0
	RegisterCore1statustable1FieldCore1fromworld1Mask  = 0x1
)

// GetCore1fromworld1 This bit is used to confirm world before enter entry 1
func (r *RegisterCore1statustable1Type) GetCore1fromworld1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable1FieldCore1fromworld1Mask) != 0
}

// SetCore1fromworld1 This bit is used to confirm world before enter entry 1
func (r *RegisterCore1statustable1Type) SetCore1fromworld1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable1FieldCore1fromworld1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable1FieldCore1fromworld1Mask)
	}
}

const (
	RegisterCore1statustable1FieldCore1fromentry1Shift = 1
	RegisterCore1statustable1FieldCore1fromentry1Mask  = 0x1e
)

// GetCore1fromentry1 This filed is used to confirm in which entry before enter entry 1
func (r *RegisterCore1statustable1Type) GetCore1fromentry1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable1FieldCore1fromentry1Mask) >> RegisterCore1statustable1FieldCore1fromentry1Shift)
}

// SetCore1fromentry1 This filed is used to confirm in which entry before enter entry 1
func (r *RegisterCore1statustable1Type) SetCore1fromentry1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable1FieldCore1fromentry1Mask)|(uint32(value)<<RegisterCore1statustable1FieldCore1fromentry1Shift))
}

const (
	RegisterCore1statustable1FieldCore1current1Shift = 5
	RegisterCore1statustable1FieldCore1current1Mask  = 0x20
)

// GetCore1current1 This bit is used to confirm whether the current state is in entry 1
func (r *RegisterCore1statustable1Type) GetCore1current1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable1FieldCore1current1Mask) != 0
}

// SetCore1current1 This bit is used to confirm whether the current state is in entry 1
func (r *RegisterCore1statustable1Type) SetCore1current1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable1FieldCore1current1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable1FieldCore1current1Mask)
	}
}

// RegisterCore1statustable2Type Status register of world switch of entry 2
type RegisterCore1statustable2Type uint32

func (r *RegisterCore1statustable2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1statustable2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1statustable2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1statustable2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1statustable2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1statustable2FieldCore1fromworld2Shift = 0
	RegisterCore1statustable2FieldCore1fromworld2Mask  = 0x1
)

// GetCore1fromworld2 This bit is used to confirm world before enter entry 2
func (r *RegisterCore1statustable2Type) GetCore1fromworld2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable2FieldCore1fromworld2Mask) != 0
}

// SetCore1fromworld2 This bit is used to confirm world before enter entry 2
func (r *RegisterCore1statustable2Type) SetCore1fromworld2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable2FieldCore1fromworld2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable2FieldCore1fromworld2Mask)
	}
}

const (
	RegisterCore1statustable2FieldCore1fromentry2Shift = 1
	RegisterCore1statustable2FieldCore1fromentry2Mask  = 0x1e
)

// GetCore1fromentry2 This filed is used to confirm in which entry before enter entry 2
func (r *RegisterCore1statustable2Type) GetCore1fromentry2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable2FieldCore1fromentry2Mask) >> RegisterCore1statustable2FieldCore1fromentry2Shift)
}

// SetCore1fromentry2 This filed is used to confirm in which entry before enter entry 2
func (r *RegisterCore1statustable2Type) SetCore1fromentry2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable2FieldCore1fromentry2Mask)|(uint32(value)<<RegisterCore1statustable2FieldCore1fromentry2Shift))
}

const (
	RegisterCore1statustable2FieldCore1current2Shift = 5
	RegisterCore1statustable2FieldCore1current2Mask  = 0x20
)

// GetCore1current2 This bit is used to confirm whether the current state is in entry 2
func (r *RegisterCore1statustable2Type) GetCore1current2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable2FieldCore1current2Mask) != 0
}

// SetCore1current2 This bit is used to confirm whether the current state is in entry 2
func (r *RegisterCore1statustable2Type) SetCore1current2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable2FieldCore1current2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable2FieldCore1current2Mask)
	}
}

// RegisterCore1statustable3Type Status register of world switch of entry 3
type RegisterCore1statustable3Type uint32

func (r *RegisterCore1statustable3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1statustable3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1statustable3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1statustable3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1statustable3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1statustable3FieldCore1fromworld3Shift = 0
	RegisterCore1statustable3FieldCore1fromworld3Mask  = 0x1
)

// GetCore1fromworld3 This bit is used to confirm world before enter entry 3
func (r *RegisterCore1statustable3Type) GetCore1fromworld3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable3FieldCore1fromworld3Mask) != 0
}

// SetCore1fromworld3 This bit is used to confirm world before enter entry 3
func (r *RegisterCore1statustable3Type) SetCore1fromworld3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable3FieldCore1fromworld3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable3FieldCore1fromworld3Mask)
	}
}

const (
	RegisterCore1statustable3FieldCore1fromentry3Shift = 1
	RegisterCore1statustable3FieldCore1fromentry3Mask  = 0x1e
)

// GetCore1fromentry3 This filed is used to confirm in which entry before enter entry 3
func (r *RegisterCore1statustable3Type) GetCore1fromentry3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable3FieldCore1fromentry3Mask) >> RegisterCore1statustable3FieldCore1fromentry3Shift)
}

// SetCore1fromentry3 This filed is used to confirm in which entry before enter entry 3
func (r *RegisterCore1statustable3Type) SetCore1fromentry3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable3FieldCore1fromentry3Mask)|(uint32(value)<<RegisterCore1statustable3FieldCore1fromentry3Shift))
}

const (
	RegisterCore1statustable3FieldCore1current3Shift = 5
	RegisterCore1statustable3FieldCore1current3Mask  = 0x20
)

// GetCore1current3 This bit is used to confirm whether the current state is in entry 3
func (r *RegisterCore1statustable3Type) GetCore1current3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable3FieldCore1current3Mask) != 0
}

// SetCore1current3 This bit is used to confirm whether the current state is in entry 3
func (r *RegisterCore1statustable3Type) SetCore1current3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable3FieldCore1current3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable3FieldCore1current3Mask)
	}
}

// RegisterCore1statustable4Type Status register of world switch of entry 4
type RegisterCore1statustable4Type uint32

func (r *RegisterCore1statustable4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1statustable4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1statustable4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1statustable4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1statustable4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1statustable4FieldCore1fromworld4Shift = 0
	RegisterCore1statustable4FieldCore1fromworld4Mask  = 0x1
)

// GetCore1fromworld4 This bit is used to confirm world before enter entry 4
func (r *RegisterCore1statustable4Type) GetCore1fromworld4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable4FieldCore1fromworld4Mask) != 0
}

// SetCore1fromworld4 This bit is used to confirm world before enter entry 4
func (r *RegisterCore1statustable4Type) SetCore1fromworld4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable4FieldCore1fromworld4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable4FieldCore1fromworld4Mask)
	}
}

const (
	RegisterCore1statustable4FieldCore1fromentry4Shift = 1
	RegisterCore1statustable4FieldCore1fromentry4Mask  = 0x1e
)

// GetCore1fromentry4 This filed is used to confirm in which entry before enter entry 4
func (r *RegisterCore1statustable4Type) GetCore1fromentry4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable4FieldCore1fromentry4Mask) >> RegisterCore1statustable4FieldCore1fromentry4Shift)
}

// SetCore1fromentry4 This filed is used to confirm in which entry before enter entry 4
func (r *RegisterCore1statustable4Type) SetCore1fromentry4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable4FieldCore1fromentry4Mask)|(uint32(value)<<RegisterCore1statustable4FieldCore1fromentry4Shift))
}

const (
	RegisterCore1statustable4FieldCore1current4Shift = 5
	RegisterCore1statustable4FieldCore1current4Mask  = 0x20
)

// GetCore1current4 This bit is used to confirm whether the current state is in entry 4
func (r *RegisterCore1statustable4Type) GetCore1current4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable4FieldCore1current4Mask) != 0
}

// SetCore1current4 This bit is used to confirm whether the current state is in entry 4
func (r *RegisterCore1statustable4Type) SetCore1current4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable4FieldCore1current4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable4FieldCore1current4Mask)
	}
}

// RegisterCore1statustable5Type Status register of world switch of entry 5
type RegisterCore1statustable5Type uint32

func (r *RegisterCore1statustable5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1statustable5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1statustable5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1statustable5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1statustable5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1statustable5FieldCore1fromworld5Shift = 0
	RegisterCore1statustable5FieldCore1fromworld5Mask  = 0x1
)

// GetCore1fromworld5 This bit is used to confirm world before enter entry 5
func (r *RegisterCore1statustable5Type) GetCore1fromworld5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable5FieldCore1fromworld5Mask) != 0
}

// SetCore1fromworld5 This bit is used to confirm world before enter entry 5
func (r *RegisterCore1statustable5Type) SetCore1fromworld5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable5FieldCore1fromworld5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable5FieldCore1fromworld5Mask)
	}
}

const (
	RegisterCore1statustable5FieldCore1fromentry5Shift = 1
	RegisterCore1statustable5FieldCore1fromentry5Mask  = 0x1e
)

// GetCore1fromentry5 This filed is used to confirm in which entry before enter entry 5
func (r *RegisterCore1statustable5Type) GetCore1fromentry5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable5FieldCore1fromentry5Mask) >> RegisterCore1statustable5FieldCore1fromentry5Shift)
}

// SetCore1fromentry5 This filed is used to confirm in which entry before enter entry 5
func (r *RegisterCore1statustable5Type) SetCore1fromentry5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable5FieldCore1fromentry5Mask)|(uint32(value)<<RegisterCore1statustable5FieldCore1fromentry5Shift))
}

const (
	RegisterCore1statustable5FieldCore1current5Shift = 5
	RegisterCore1statustable5FieldCore1current5Mask  = 0x20
)

// GetCore1current5 This bit is used to confirm whether the current state is in entry 5
func (r *RegisterCore1statustable5Type) GetCore1current5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable5FieldCore1current5Mask) != 0
}

// SetCore1current5 This bit is used to confirm whether the current state is in entry 5
func (r *RegisterCore1statustable5Type) SetCore1current5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable5FieldCore1current5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable5FieldCore1current5Mask)
	}
}

// RegisterCore1statustable6Type Status register of world switch of entry 6
type RegisterCore1statustable6Type uint32

func (r *RegisterCore1statustable6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1statustable6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1statustable6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1statustable6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1statustable6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1statustable6FieldCore1fromworld6Shift = 0
	RegisterCore1statustable6FieldCore1fromworld6Mask  = 0x1
)

// GetCore1fromworld6 This bit is used to confirm world before enter entry 6
func (r *RegisterCore1statustable6Type) GetCore1fromworld6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable6FieldCore1fromworld6Mask) != 0
}

// SetCore1fromworld6 This bit is used to confirm world before enter entry 6
func (r *RegisterCore1statustable6Type) SetCore1fromworld6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable6FieldCore1fromworld6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable6FieldCore1fromworld6Mask)
	}
}

const (
	RegisterCore1statustable6FieldCore1fromentry6Shift = 1
	RegisterCore1statustable6FieldCore1fromentry6Mask  = 0x1e
)

// GetCore1fromentry6 This filed is used to confirm in which entry before enter entry 6
func (r *RegisterCore1statustable6Type) GetCore1fromentry6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable6FieldCore1fromentry6Mask) >> RegisterCore1statustable6FieldCore1fromentry6Shift)
}

// SetCore1fromentry6 This filed is used to confirm in which entry before enter entry 6
func (r *RegisterCore1statustable6Type) SetCore1fromentry6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable6FieldCore1fromentry6Mask)|(uint32(value)<<RegisterCore1statustable6FieldCore1fromentry6Shift))
}

const (
	RegisterCore1statustable6FieldCore1current6Shift = 5
	RegisterCore1statustable6FieldCore1current6Mask  = 0x20
)

// GetCore1current6 This bit is used to confirm whether the current state is in entry 6
func (r *RegisterCore1statustable6Type) GetCore1current6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable6FieldCore1current6Mask) != 0
}

// SetCore1current6 This bit is used to confirm whether the current state is in entry 6
func (r *RegisterCore1statustable6Type) SetCore1current6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable6FieldCore1current6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable6FieldCore1current6Mask)
	}
}

// RegisterCore1statustable7Type Status register of world switch of entry 7
type RegisterCore1statustable7Type uint32

func (r *RegisterCore1statustable7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1statustable7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1statustable7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1statustable7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1statustable7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1statustable7FieldCore1fromworld7Shift = 0
	RegisterCore1statustable7FieldCore1fromworld7Mask  = 0x1
)

// GetCore1fromworld7 This bit is used to confirm world before enter entry 7
func (r *RegisterCore1statustable7Type) GetCore1fromworld7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable7FieldCore1fromworld7Mask) != 0
}

// SetCore1fromworld7 This bit is used to confirm world before enter entry 7
func (r *RegisterCore1statustable7Type) SetCore1fromworld7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable7FieldCore1fromworld7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable7FieldCore1fromworld7Mask)
	}
}

const (
	RegisterCore1statustable7FieldCore1fromentry7Shift = 1
	RegisterCore1statustable7FieldCore1fromentry7Mask  = 0x1e
)

// GetCore1fromentry7 This filed is used to confirm in which entry before enter entry 7
func (r *RegisterCore1statustable7Type) GetCore1fromentry7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable7FieldCore1fromentry7Mask) >> RegisterCore1statustable7FieldCore1fromentry7Shift)
}

// SetCore1fromentry7 This filed is used to confirm in which entry before enter entry 7
func (r *RegisterCore1statustable7Type) SetCore1fromentry7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable7FieldCore1fromentry7Mask)|(uint32(value)<<RegisterCore1statustable7FieldCore1fromentry7Shift))
}

const (
	RegisterCore1statustable7FieldCore1current7Shift = 5
	RegisterCore1statustable7FieldCore1current7Mask  = 0x20
)

// GetCore1current7 This bit is used to confirm whether the current state is in entry 7
func (r *RegisterCore1statustable7Type) GetCore1current7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable7FieldCore1current7Mask) != 0
}

// SetCore1current7 This bit is used to confirm whether the current state is in entry 7
func (r *RegisterCore1statustable7Type) SetCore1current7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable7FieldCore1current7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable7FieldCore1current7Mask)
	}
}

// RegisterCore1statustable8Type Status register of world switch of entry 8
type RegisterCore1statustable8Type uint32

func (r *RegisterCore1statustable8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1statustable8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1statustable8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1statustable8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1statustable8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1statustable8FieldCore1fromworld8Shift = 0
	RegisterCore1statustable8FieldCore1fromworld8Mask  = 0x1
)

// GetCore1fromworld8 This bit is used to confirm world before enter entry 8
func (r *RegisterCore1statustable8Type) GetCore1fromworld8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable8FieldCore1fromworld8Mask) != 0
}

// SetCore1fromworld8 This bit is used to confirm world before enter entry 8
func (r *RegisterCore1statustable8Type) SetCore1fromworld8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable8FieldCore1fromworld8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable8FieldCore1fromworld8Mask)
	}
}

const (
	RegisterCore1statustable8FieldCore1fromentry8Shift = 1
	RegisterCore1statustable8FieldCore1fromentry8Mask  = 0x1e
)

// GetCore1fromentry8 This filed is used to confirm in which entry before enter entry 8
func (r *RegisterCore1statustable8Type) GetCore1fromentry8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable8FieldCore1fromentry8Mask) >> RegisterCore1statustable8FieldCore1fromentry8Shift)
}

// SetCore1fromentry8 This filed is used to confirm in which entry before enter entry 8
func (r *RegisterCore1statustable8Type) SetCore1fromentry8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable8FieldCore1fromentry8Mask)|(uint32(value)<<RegisterCore1statustable8FieldCore1fromentry8Shift))
}

const (
	RegisterCore1statustable8FieldCore1current8Shift = 5
	RegisterCore1statustable8FieldCore1current8Mask  = 0x20
)

// GetCore1current8 This bit is used to confirm whether the current state is in entry 8
func (r *RegisterCore1statustable8Type) GetCore1current8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable8FieldCore1current8Mask) != 0
}

// SetCore1current8 This bit is used to confirm whether the current state is in entry 8
func (r *RegisterCore1statustable8Type) SetCore1current8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable8FieldCore1current8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable8FieldCore1current8Mask)
	}
}

// RegisterCore1statustable9Type Status register of world switch of entry 9
type RegisterCore1statustable9Type uint32

func (r *RegisterCore1statustable9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1statustable9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1statustable9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1statustable9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1statustable9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1statustable9FieldCore1fromworld9Shift = 0
	RegisterCore1statustable9FieldCore1fromworld9Mask  = 0x1
)

// GetCore1fromworld9 This bit is used to confirm world before enter entry 9
func (r *RegisterCore1statustable9Type) GetCore1fromworld9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable9FieldCore1fromworld9Mask) != 0
}

// SetCore1fromworld9 This bit is used to confirm world before enter entry 9
func (r *RegisterCore1statustable9Type) SetCore1fromworld9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable9FieldCore1fromworld9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable9FieldCore1fromworld9Mask)
	}
}

const (
	RegisterCore1statustable9FieldCore1fromentry9Shift = 1
	RegisterCore1statustable9FieldCore1fromentry9Mask  = 0x1e
)

// GetCore1fromentry9 This filed is used to confirm in which entry before enter entry 9
func (r *RegisterCore1statustable9Type) GetCore1fromentry9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable9FieldCore1fromentry9Mask) >> RegisterCore1statustable9FieldCore1fromentry9Shift)
}

// SetCore1fromentry9 This filed is used to confirm in which entry before enter entry 9
func (r *RegisterCore1statustable9Type) SetCore1fromentry9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable9FieldCore1fromentry9Mask)|(uint32(value)<<RegisterCore1statustable9FieldCore1fromentry9Shift))
}

const (
	RegisterCore1statustable9FieldCore1current9Shift = 5
	RegisterCore1statustable9FieldCore1current9Mask  = 0x20
)

// GetCore1current9 This bit is used to confirm whether the current state is in entry 9
func (r *RegisterCore1statustable9Type) GetCore1current9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable9FieldCore1current9Mask) != 0
}

// SetCore1current9 This bit is used to confirm whether the current state is in entry 9
func (r *RegisterCore1statustable9Type) SetCore1current9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable9FieldCore1current9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable9FieldCore1current9Mask)
	}
}

// RegisterCore1statustable10Type Status register of world switch of entry 10
type RegisterCore1statustable10Type uint32

func (r *RegisterCore1statustable10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1statustable10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1statustable10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1statustable10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1statustable10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1statustable10FieldCore1fromworld10Shift = 0
	RegisterCore1statustable10FieldCore1fromworld10Mask  = 0x1
)

// GetCore1fromworld10 This bit is used to confirm world before enter entry 10
func (r *RegisterCore1statustable10Type) GetCore1fromworld10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable10FieldCore1fromworld10Mask) != 0
}

// SetCore1fromworld10 This bit is used to confirm world before enter entry 10
func (r *RegisterCore1statustable10Type) SetCore1fromworld10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable10FieldCore1fromworld10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable10FieldCore1fromworld10Mask)
	}
}

const (
	RegisterCore1statustable10FieldCore1fromentry10Shift = 1
	RegisterCore1statustable10FieldCore1fromentry10Mask  = 0x1e
)

// GetCore1fromentry10 This filed is used to confirm in which entry before enter entry 10
func (r *RegisterCore1statustable10Type) GetCore1fromentry10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable10FieldCore1fromentry10Mask) >> RegisterCore1statustable10FieldCore1fromentry10Shift)
}

// SetCore1fromentry10 This filed is used to confirm in which entry before enter entry 10
func (r *RegisterCore1statustable10Type) SetCore1fromentry10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable10FieldCore1fromentry10Mask)|(uint32(value)<<RegisterCore1statustable10FieldCore1fromentry10Shift))
}

const (
	RegisterCore1statustable10FieldCore1current10Shift = 5
	RegisterCore1statustable10FieldCore1current10Mask  = 0x20
)

// GetCore1current10 This bit is used to confirm whether the current state is in entry 10
func (r *RegisterCore1statustable10Type) GetCore1current10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable10FieldCore1current10Mask) != 0
}

// SetCore1current10 This bit is used to confirm whether the current state is in entry 10
func (r *RegisterCore1statustable10Type) SetCore1current10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable10FieldCore1current10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable10FieldCore1current10Mask)
	}
}

// RegisterCore1statustable11Type Status register of world switch of entry 11
type RegisterCore1statustable11Type uint32

func (r *RegisterCore1statustable11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1statustable11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1statustable11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1statustable11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1statustable11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1statustable11FieldCore1fromworld11Shift = 0
	RegisterCore1statustable11FieldCore1fromworld11Mask  = 0x1
)

// GetCore1fromworld11 This bit is used to confirm world before enter entry 11
func (r *RegisterCore1statustable11Type) GetCore1fromworld11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable11FieldCore1fromworld11Mask) != 0
}

// SetCore1fromworld11 This bit is used to confirm world before enter entry 11
func (r *RegisterCore1statustable11Type) SetCore1fromworld11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable11FieldCore1fromworld11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable11FieldCore1fromworld11Mask)
	}
}

const (
	RegisterCore1statustable11FieldCore1fromentry11Shift = 1
	RegisterCore1statustable11FieldCore1fromentry11Mask  = 0x1e
)

// GetCore1fromentry11 This filed is used to confirm in which entry before enter entry 11
func (r *RegisterCore1statustable11Type) GetCore1fromentry11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable11FieldCore1fromentry11Mask) >> RegisterCore1statustable11FieldCore1fromentry11Shift)
}

// SetCore1fromentry11 This filed is used to confirm in which entry before enter entry 11
func (r *RegisterCore1statustable11Type) SetCore1fromentry11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable11FieldCore1fromentry11Mask)|(uint32(value)<<RegisterCore1statustable11FieldCore1fromentry11Shift))
}

const (
	RegisterCore1statustable11FieldCore1current11Shift = 5
	RegisterCore1statustable11FieldCore1current11Mask  = 0x20
)

// GetCore1current11 This bit is used to confirm whether the current state is in entry 11
func (r *RegisterCore1statustable11Type) GetCore1current11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable11FieldCore1current11Mask) != 0
}

// SetCore1current11 This bit is used to confirm whether the current state is in entry 11
func (r *RegisterCore1statustable11Type) SetCore1current11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable11FieldCore1current11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable11FieldCore1current11Mask)
	}
}

// RegisterCore1statustable12Type Status register of world switch of entry 12
type RegisterCore1statustable12Type uint32

func (r *RegisterCore1statustable12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1statustable12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1statustable12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1statustable12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1statustable12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1statustable12FieldCore1fromworld12Shift = 0
	RegisterCore1statustable12FieldCore1fromworld12Mask  = 0x1
)

// GetCore1fromworld12 This bit is used to confirm world before enter entry 12
func (r *RegisterCore1statustable12Type) GetCore1fromworld12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable12FieldCore1fromworld12Mask) != 0
}

// SetCore1fromworld12 This bit is used to confirm world before enter entry 12
func (r *RegisterCore1statustable12Type) SetCore1fromworld12(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable12FieldCore1fromworld12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable12FieldCore1fromworld12Mask)
	}
}

const (
	RegisterCore1statustable12FieldCore1fromentry12Shift = 1
	RegisterCore1statustable12FieldCore1fromentry12Mask  = 0x1e
)

// GetCore1fromentry12 This filed is used to confirm in which entry before enter entry 12
func (r *RegisterCore1statustable12Type) GetCore1fromentry12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable12FieldCore1fromentry12Mask) >> RegisterCore1statustable12FieldCore1fromentry12Shift)
}

// SetCore1fromentry12 This filed is used to confirm in which entry before enter entry 12
func (r *RegisterCore1statustable12Type) SetCore1fromentry12(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable12FieldCore1fromentry12Mask)|(uint32(value)<<RegisterCore1statustable12FieldCore1fromentry12Shift))
}

const (
	RegisterCore1statustable12FieldCore1current12Shift = 5
	RegisterCore1statustable12FieldCore1current12Mask  = 0x20
)

// GetCore1current12 This bit is used to confirm whether the current state is in entry 12
func (r *RegisterCore1statustable12Type) GetCore1current12() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable12FieldCore1current12Mask) != 0
}

// SetCore1current12 This bit is used to confirm whether the current state is in entry 12
func (r *RegisterCore1statustable12Type) SetCore1current12(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable12FieldCore1current12Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable12FieldCore1current12Mask)
	}
}

// RegisterCore1statustable13Type Status register of world switch of entry 13
type RegisterCore1statustable13Type uint32

func (r *RegisterCore1statustable13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1statustable13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1statustable13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1statustable13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1statustable13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1statustable13FieldCore1fromworld13Shift = 0
	RegisterCore1statustable13FieldCore1fromworld13Mask  = 0x1
)

// GetCore1fromworld13 This bit is used to confirm world before enter entry 13
func (r *RegisterCore1statustable13Type) GetCore1fromworld13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable13FieldCore1fromworld13Mask) != 0
}

// SetCore1fromworld13 This bit is used to confirm world before enter entry 13
func (r *RegisterCore1statustable13Type) SetCore1fromworld13(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable13FieldCore1fromworld13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable13FieldCore1fromworld13Mask)
	}
}

const (
	RegisterCore1statustable13FieldCore1fromentry13Shift = 1
	RegisterCore1statustable13FieldCore1fromentry13Mask  = 0x1e
)

// GetCore1fromentry13 This filed is used to confirm in which entry before enter entry 13
func (r *RegisterCore1statustable13Type) GetCore1fromentry13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable13FieldCore1fromentry13Mask) >> RegisterCore1statustable13FieldCore1fromentry13Shift)
}

// SetCore1fromentry13 This filed is used to confirm in which entry before enter entry 13
func (r *RegisterCore1statustable13Type) SetCore1fromentry13(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable13FieldCore1fromentry13Mask)|(uint32(value)<<RegisterCore1statustable13FieldCore1fromentry13Shift))
}

const (
	RegisterCore1statustable13FieldCore1current13Shift = 5
	RegisterCore1statustable13FieldCore1current13Mask  = 0x20
)

// GetCore1current13 This bit is used to confirm whether the current state is in entry 13
func (r *RegisterCore1statustable13Type) GetCore1current13() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustable13FieldCore1current13Mask) != 0
}

// SetCore1current13 This bit is used to confirm whether the current state is in entry 13
func (r *RegisterCore1statustable13Type) SetCore1current13(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1statustable13FieldCore1current13Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustable13FieldCore1current13Mask)
	}
}

// RegisterCore1statustablecurrentType Status register of statustable current
type RegisterCore1statustablecurrentType uint32

func (r *RegisterCore1statustablecurrentType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1statustablecurrentType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1statustablecurrentType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1statustablecurrentType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1statustablecurrentType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1statustablecurrentFieldCore1statustablecurrentShift = 1
	RegisterCore1statustablecurrentFieldCore1statustablecurrentMask  = 0x3ffe
)

// GetCore1statustablecurrent This field is used to quickly read and rewrite the current field of all STATUSTABLE registers,for example,bit 1 represents the current field of STATUSTABLE1
func (r *RegisterCore1statustablecurrentType) GetCore1statustablecurrent() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCore1statustablecurrentFieldCore1statustablecurrentMask) >> RegisterCore1statustablecurrentFieldCore1statustablecurrentShift)
}

// SetCore1statustablecurrent This field is used to quickly read and rewrite the current field of all STATUSTABLE registers,for example,bit 1 represents the current field of STATUSTABLE1
func (r *RegisterCore1statustablecurrentType) SetCore1statustablecurrent(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1statustablecurrentFieldCore1statustablecurrentMask)|(uint32(value)<<RegisterCore1statustablecurrentFieldCore1statustablecurrentShift))
}

// RegisterCore1messageaddrType Clear writer_buffer write address configuration register
type RegisterCore1messageaddrType uint32

func (r *RegisterCore1messageaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1messageaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1messageaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1messageaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1messageaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1messageaddrFieldCore1messageaddrShift = 0
	RegisterCore1messageaddrFieldCore1messageaddrMask  = 0xffffffff
)

// GetCore1messageaddr This field is used to set address that need to write when enter WORLD0
func (r *RegisterCore1messageaddrType) GetCore1messageaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1messageaddrFieldCore1messageaddrMask) >> RegisterCore1messageaddrFieldCore1messageaddrShift)
}

// SetCore1messageaddr This field is used to set address that need to write when enter WORLD0
func (r *RegisterCore1messageaddrType) SetCore1messageaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1messageaddrFieldCore1messageaddrMask)|(uint32(value)<<RegisterCore1messageaddrFieldCore1messageaddrShift))
}

// RegisterCore1messagemaxType Clear writer_buffer write number configuration register
type RegisterCore1messagemaxType uint32

func (r *RegisterCore1messagemaxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1messagemaxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1messagemaxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1messagemaxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1messagemaxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1messagemaxFieldCore1messagemaxShift = 0
	RegisterCore1messagemaxFieldCore1messagemaxMask  = 0xf
)

// GetCore1messagemax This filed is used to set the max value of clear write_buffer
func (r *RegisterCore1messagemaxType) GetCore1messagemax() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1messagemaxFieldCore1messagemaxMask) >> RegisterCore1messagemaxFieldCore1messagemaxShift)
}

// SetCore1messagemax This filed is used to set the max value of clear write_buffer
func (r *RegisterCore1messagemaxType) SetCore1messagemax(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1messagemaxFieldCore1messagemaxMask)|(uint32(value)<<RegisterCore1messagemaxFieldCore1messagemaxShift))
}

// RegisterCore1messagephaseType Clear writer_buffer status register
type RegisterCore1messagephaseType uint32

func (r *RegisterCore1messagephaseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1messagephaseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1messagephaseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1messagephaseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1messagephaseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1messagephaseFieldCore1messagematchShift = 0
	RegisterCore1messagephaseFieldCore1messagematchMask  = 0x1
)

// GetCore1messagematch This bit indicates whether the check is successful
func (r *RegisterCore1messagephaseType) GetCore1messagematch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1messagephaseFieldCore1messagematchMask) != 0
}

const (
	RegisterCore1messagephaseFieldCore1messageexpectShift = 1
	RegisterCore1messagephaseFieldCore1messageexpectMask  = 0x1e
)

// GetCore1messageexpect This field indicates the data to be written next time
func (r *RegisterCore1messagephaseType) GetCore1messageexpect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1messagephaseFieldCore1messageexpectMask) >> RegisterCore1messagephaseFieldCore1messageexpectShift)
}

const (
	RegisterCore1messagephaseFieldCore1messagedataphaseShift = 5
	RegisterCore1messagephaseFieldCore1messagedataphaseMask  = 0x20
)

// GetCore1messagedataphase If this bit is 1, it means that is checking clear write_buffer operation, and is checking data
func (r *RegisterCore1messagephaseType) GetCore1messagedataphase() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1messagephaseFieldCore1messagedataphaseMask) != 0
}

const (
	RegisterCore1messagephaseFieldCore1messageaddressphaseShift = 6
	RegisterCore1messagephaseFieldCore1messageaddressphaseMask  = 0x40
)

// GetCore1messageaddressphase If this bit is 1, it means that is checking clear write_buffer operation, and is checking address.
func (r *RegisterCore1messagephaseType) GetCore1messageaddressphase() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1messagephaseFieldCore1messageaddressphaseMask) != 0
}

// RegisterCore1worldtriggeraddrType Core_1 trigger address configuration Register
type RegisterCore1worldtriggeraddrType uint32

func (r *RegisterCore1worldtriggeraddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1worldtriggeraddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1worldtriggeraddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1worldtriggeraddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1worldtriggeraddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1worldtriggeraddrFieldCore1worldtriggeraddrShift = 0
	RegisterCore1worldtriggeraddrFieldCore1worldtriggeraddrMask  = 0xffffffff
)

// GetCore1worldtriggeraddr This field is used to configure the entry address from WORLD0 to WORLD1,when the CPU executes to this address,switch to WORLD1
func (r *RegisterCore1worldtriggeraddrType) GetCore1worldtriggeraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1worldtriggeraddrFieldCore1worldtriggeraddrMask) >> RegisterCore1worldtriggeraddrFieldCore1worldtriggeraddrShift)
}

// SetCore1worldtriggeraddr This field is used to configure the entry address from WORLD0 to WORLD1,when the CPU executes to this address,switch to WORLD1
func (r *RegisterCore1worldtriggeraddrType) SetCore1worldtriggeraddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1worldtriggeraddrFieldCore1worldtriggeraddrMask)|(uint32(value)<<RegisterCore1worldtriggeraddrFieldCore1worldtriggeraddrShift))
}

// RegisterCore1worldprepareType Core_1 prepare world configuration Register
type RegisterCore1worldprepareType uint32

func (r *RegisterCore1worldprepareType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1worldprepareType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1worldprepareType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1worldprepareType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1worldprepareType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1worldprepareFieldCore1worldprepareShift = 0
	RegisterCore1worldprepareFieldCore1worldprepareMask  = 0x3
)

// GetCore1worldprepare This field to used to set world to enter,2'b01 means WORLD0, 2'b10 means WORLD1
func (r *RegisterCore1worldprepareType) GetCore1worldprepare() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1worldprepareFieldCore1worldprepareMask) >> RegisterCore1worldprepareFieldCore1worldprepareShift)
}

// SetCore1worldprepare This field to used to set world to enter,2'b01 means WORLD0, 2'b10 means WORLD1
func (r *RegisterCore1worldprepareType) SetCore1worldprepare(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1worldprepareFieldCore1worldprepareMask)|(uint32(value)<<RegisterCore1worldprepareFieldCore1worldprepareShift))
}

// RegisterCore1worldupdateType Core_1 configuration update register
type RegisterCore1worldupdateType uint32

func (r *RegisterCore1worldupdateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1worldupdateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1worldupdateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1worldupdateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1worldupdateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1worldupdateFieldCore1updateShift = 0
	RegisterCore1worldupdateFieldCore1updateMask  = 0xffffffff
)

// SetCore1update This field is used to update configuration completed, can write any value,the hardware only checks the write operation of this register and does not case about its value
func (r *RegisterCore1worldupdateType) SetCore1update(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1worldupdateFieldCore1updateMask)|(uint32(value)<<RegisterCore1worldupdateFieldCore1updateShift))
}

// RegisterCore1worldcancelType Core_1 configuration cancel register
type RegisterCore1worldcancelType uint32

func (r *RegisterCore1worldcancelType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1worldcancelType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1worldcancelType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1worldcancelType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1worldcancelType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1worldcancelFieldCore1worldcancelShift = 0
	RegisterCore1worldcancelFieldCore1worldcancelMask  = 0xffffffff
)

// SetCore1worldcancel This field is used to cancel switch world configuration,if the trigger address and update configuration complete,can use this register to cancel world switch. can write any value, the hardware only checks the write operation of this register and does not case about its value
func (r *RegisterCore1worldcancelType) SetCore1worldcancel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1worldcancelFieldCore1worldcancelMask)|(uint32(value)<<RegisterCore1worldcancelFieldCore1worldcancelShift))
}

// RegisterCore1worldiram0Type Core_1 Iram0 world register
type RegisterCore1worldiram0Type uint32

func (r *RegisterCore1worldiram0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1worldiram0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1worldiram0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1worldiram0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1worldiram0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1worldiram0FieldCore1worldiram0Shift = 0
	RegisterCore1worldiram0FieldCore1worldiram0Mask  = 0x3
)

// GetCore1worldiram0 this field is used to read current world of Iram0 bus
func (r *RegisterCore1worldiram0Type) GetCore1worldiram0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1worldiram0FieldCore1worldiram0Mask) >> RegisterCore1worldiram0FieldCore1worldiram0Shift)
}

// SetCore1worldiram0 this field is used to read current world of Iram0 bus
func (r *RegisterCore1worldiram0Type) SetCore1worldiram0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1worldiram0FieldCore1worldiram0Mask)|(uint32(value)<<RegisterCore1worldiram0FieldCore1worldiram0Shift))
}

// RegisterCore1worlddram0pifType Core_1 dram0 and PIF world register
type RegisterCore1worlddram0pifType uint32

func (r *RegisterCore1worlddram0pifType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1worlddram0pifType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1worlddram0pifType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1worlddram0pifType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1worlddram0pifType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1worlddram0pifFieldCore1worlddram0pifShift = 0
	RegisterCore1worlddram0pifFieldCore1worlddram0pifMask  = 0x3
)

// GetCore1worlddram0pif this field is used to read current world of Dram0 bus and PIF bus
func (r *RegisterCore1worlddram0pifType) GetCore1worlddram0pif() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCore1worlddram0pifFieldCore1worlddram0pifMask) >> RegisterCore1worlddram0pifFieldCore1worlddram0pifShift)
}

// SetCore1worlddram0pif this field is used to read current world of Dram0 bus and PIF bus
func (r *RegisterCore1worlddram0pifType) SetCore1worlddram0pif(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1worlddram0pifFieldCore1worlddram0pifMask)|(uint32(value)<<RegisterCore1worlddram0pifFieldCore1worlddram0pifShift))
}

// RegisterCore1worldphaseType Core_0 world status register
type RegisterCore1worldphaseType uint32

func (r *RegisterCore1worldphaseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1worldphaseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1worldphaseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1worldphaseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1worldphaseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1worldphaseFieldCore1worldphaseShift = 0
	RegisterCore1worldphaseFieldCore1worldphaseMask  = 0x1
)

// GetCore1worldphase This bit indicates whether is preparing to switch to WORLD1,1 means value.
func (r *RegisterCore1worldphaseType) GetCore1worldphase() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1worldphaseFieldCore1worldphaseMask) != 0
}

// RegisterCore1nmimaskenableType Core_1 NMI mask enable register
type RegisterCore1nmimaskenableType uint32

func (r *RegisterCore1nmimaskenableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1nmimaskenableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1nmimaskenableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1nmimaskenableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1nmimaskenableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1nmimaskenableFieldCore1nmimaskenableShift = 0
	RegisterCore1nmimaskenableFieldCore1nmimaskenableMask  = 0xffffffff
)

// SetCore1nmimaskenable this field is used to set NMI mask, it can write any value, when write this register,the hardware start masking NMI interrupt
func (r *RegisterCore1nmimaskenableType) SetCore1nmimaskenable(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1nmimaskenableFieldCore1nmimaskenableMask)|(uint32(value)<<RegisterCore1nmimaskenableFieldCore1nmimaskenableShift))
}

// RegisterCore1nmimasktriggeraddrType Core_1 NMI mask trigger addr register
type RegisterCore1nmimasktriggeraddrType uint32

func (r *RegisterCore1nmimasktriggeraddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1nmimasktriggeraddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1nmimasktriggeraddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1nmimasktriggeraddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1nmimasktriggeraddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1nmimasktriggeraddrFieldCore1nmimasktriggeraddrShift = 0
	RegisterCore1nmimasktriggeraddrFieldCore1nmimasktriggeraddrMask  = 0xffffffff
)

// GetCore1nmimasktriggeraddr this field to used to set trigger address
func (r *RegisterCore1nmimasktriggeraddrType) GetCore1nmimasktriggeraddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCore1nmimasktriggeraddrFieldCore1nmimasktriggeraddrMask) >> RegisterCore1nmimasktriggeraddrFieldCore1nmimasktriggeraddrShift)
}

// SetCore1nmimasktriggeraddr this field to used to set trigger address
func (r *RegisterCore1nmimasktriggeraddrType) SetCore1nmimasktriggeraddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1nmimasktriggeraddrFieldCore1nmimasktriggeraddrMask)|(uint32(value)<<RegisterCore1nmimasktriggeraddrFieldCore1nmimasktriggeraddrShift))
}

// RegisterCore1nmimaskdisableType Core_1 NMI mask disable register
type RegisterCore1nmimaskdisableType uint32

func (r *RegisterCore1nmimaskdisableType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1nmimaskdisableType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1nmimaskdisableType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1nmimaskdisableType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1nmimaskdisableType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1nmimaskdisableFieldCore1nmimaskdisableShift = 0
	RegisterCore1nmimaskdisableFieldCore1nmimaskdisableMask  = 0xffffffff
)

// SetCore1nmimaskdisable this field is used to disable NMI mask, it will not take effect immediately,only when the CPU executes to the trigger address will it start to cancel NMI mask
func (r *RegisterCore1nmimaskdisableType) SetCore1nmimaskdisable(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1nmimaskdisableFieldCore1nmimaskdisableMask)|(uint32(value)<<RegisterCore1nmimaskdisableFieldCore1nmimaskdisableShift))
}

// RegisterCore1nmimaskcancleType Core_1 NMI mask disable register
type RegisterCore1nmimaskcancleType uint32

func (r *RegisterCore1nmimaskcancleType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1nmimaskcancleType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1nmimaskcancleType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1nmimaskcancleType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1nmimaskcancleType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1nmimaskcancleFieldCore1nmimaskcancelShift = 0
	RegisterCore1nmimaskcancleFieldCore1nmimaskcancelMask  = 0xffffffff
)

// SetCore1nmimaskcancel this field is used to cancel NMI mask disable function.
func (r *RegisterCore1nmimaskcancleType) SetCore1nmimaskcancel(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCore1nmimaskcancleFieldCore1nmimaskcancelMask)|(uint32(value)<<RegisterCore1nmimaskcancleFieldCore1nmimaskcancelShift))
}

// RegisterCore1nmimaskType Core_1 NMI mask register
type RegisterCore1nmimaskType uint32

func (r *RegisterCore1nmimaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1nmimaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1nmimaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1nmimaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1nmimaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1nmimaskFieldCore1nmimaskShift = 0
	RegisterCore1nmimaskFieldCore1nmimaskMask  = 0x1
)

// GetCore1nmimask this bit is used to mask NMI interrupt,it can directly mask NMI interrupt
func (r *RegisterCore1nmimaskType) GetCore1nmimask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1nmimaskFieldCore1nmimaskMask) != 0
}

// SetCore1nmimask this bit is used to mask NMI interrupt,it can directly mask NMI interrupt
func (r *RegisterCore1nmimaskType) SetCore1nmimask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCore1nmimaskFieldCore1nmimaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCore1nmimaskFieldCore1nmimaskMask)
	}
}

// RegisterCore1nmimaskphaseType Core_1 NMI mask phase register
type RegisterCore1nmimaskphaseType uint32

func (r *RegisterCore1nmimaskphaseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCore1nmimaskphaseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCore1nmimaskphaseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCore1nmimaskphaseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCore1nmimaskphaseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCore1nmimaskphaseFieldCore1nmimaskphaseShift = 0
	RegisterCore1nmimaskphaseFieldCore1nmimaskphaseMask  = 0x1
)

// GetCore1nmimaskphase this bit is used to indicates whether the NMI interrupt is being masked, 1 means NMI interrupt is being masked
func (r *RegisterCore1nmimaskphaseType) GetCore1nmimaskphase() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCore1nmimaskphaseFieldCore1nmimaskphaseMask) != 0
}
