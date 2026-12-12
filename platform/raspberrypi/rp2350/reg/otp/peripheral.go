//go:build rp2350 || rp2350_riscv

package otp

import (
	"unsafe"
	"volatile"
)

var (
	Otp = (*_otp)(unsafe.Pointer(uintptr(0x40120000)))
)

type _otp struct {
	Swlock0       RegisterSwlock0Type
	Swlock1       RegisterSwlock1Type
	Swlock2       RegisterSwlock2Type
	Swlock3       RegisterSwlock3Type
	Swlock4       RegisterSwlock4Type
	Swlock5       RegisterSwlock5Type
	Swlock6       RegisterSwlock6Type
	Swlock7       RegisterSwlock7Type
	Swlock8       RegisterSwlock8Type
	Swlock9       RegisterSwlock9Type
	Swlock10      RegisterSwlock10Type
	Swlock11      RegisterSwlock11Type
	Swlock12      RegisterSwlock12Type
	Swlock13      RegisterSwlock13Type
	Swlock14      RegisterSwlock14Type
	Swlock15      RegisterSwlock15Type
	Swlock16      RegisterSwlock16Type
	Swlock17      RegisterSwlock17Type
	Swlock18      RegisterSwlock18Type
	Swlock19      RegisterSwlock19Type
	Swlock20      RegisterSwlock20Type
	Swlock21      RegisterSwlock21Type
	Swlock22      RegisterSwlock22Type
	Swlock23      RegisterSwlock23Type
	Swlock24      RegisterSwlock24Type
	Swlock25      RegisterSwlock25Type
	Swlock26      RegisterSwlock26Type
	Swlock27      RegisterSwlock27Type
	Swlock28      RegisterSwlock28Type
	Swlock29      RegisterSwlock29Type
	Swlock30      RegisterSwlock30Type
	Swlock31      RegisterSwlock31Type
	Swlock32      RegisterSwlock32Type
	Swlock33      RegisterSwlock33Type
	Swlock34      RegisterSwlock34Type
	Swlock35      RegisterSwlock35Type
	Swlock36      RegisterSwlock36Type
	Swlock37      RegisterSwlock37Type
	Swlock38      RegisterSwlock38Type
	Swlock39      RegisterSwlock39Type
	Swlock40      RegisterSwlock40Type
	Swlock41      RegisterSwlock41Type
	Swlock42      RegisterSwlock42Type
	Swlock43      RegisterSwlock43Type
	Swlock44      RegisterSwlock44Type
	Swlock45      RegisterSwlock45Type
	Swlock46      RegisterSwlock46Type
	Swlock47      RegisterSwlock47Type
	Swlock48      RegisterSwlock48Type
	Swlock49      RegisterSwlock49Type
	Swlock50      RegisterSwlock50Type
	Swlock51      RegisterSwlock51Type
	Swlock52      RegisterSwlock52Type
	Swlock53      RegisterSwlock53Type
	Swlock54      RegisterSwlock54Type
	Swlock55      RegisterSwlock55Type
	Swlock56      RegisterSwlock56Type
	Swlock57      RegisterSwlock57Type
	Swlock58      RegisterSwlock58Type
	Swlock59      RegisterSwlock59Type
	Swlock60      RegisterSwlock60Type
	Swlock61      RegisterSwlock61Type
	Swlock62      RegisterSwlock62Type
	Swlock63      RegisterSwlock63Type
	Sbpiinstr     RegisterSbpiinstrType
	Sbpiwdata0    RegisterSbpiwdata0Type
	Sbpiwdata1    RegisterSbpiwdata1Type
	Sbpiwdata2    RegisterSbpiwdata2Type
	Sbpiwdata3    RegisterSbpiwdata3Type
	Sbpirdata0    RegisterSbpirdata0Type
	Sbpirdata1    RegisterSbpirdata1Type
	Sbpirdata2    RegisterSbpirdata2Type
	Sbpirdata3    RegisterSbpirdata3Type
	Sbpistatus    RegisterSbpistatusType
	Usr           RegisterUsrType
	Dbg           RegisterDbgType
	_             [4]byte
	Bist          RegisterBistType
	Crtkeyw0      RegisterCrtkeyw0Type
	Crtkeyw1      RegisterCrtkeyw1Type
	Crtkeyw2      RegisterCrtkeyw2Type
	Crtkeyw3      RegisterCrtkeyw3Type
	Critical      RegisterCriticalType
	Keyvalid      RegisterKeyvalidType
	Debugen       RegisterDebugenType
	Debugenlock   RegisterDebugenlockType
	Archsel       RegisterArchselType
	Archselstatus RegisterArchselstatusType
	Bootdis       RegisterBootdisType
	Intr          RegisterIntrType
	Inte          RegisterInteType
	Intf          RegisterIntfType
	Ints          RegisterIntsType
}

// RegisterSwlock0Type Software lock register for page 0. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock0Type uint32

func (r *RegisterSwlock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock0FieldSecEnumType uint8

const (
	RegisterSwlock0FieldSecEnumRead_write   RegisterSwlock0FieldSecEnumType = 0x0
	RegisterSwlock0FieldSecEnumRead_only    RegisterSwlock0FieldSecEnumType = 0x1
	RegisterSwlock0FieldSecEnumInaccessible RegisterSwlock0FieldSecEnumType = 0x3

	RegisterSwlock0FieldSecShift = 0
	RegisterSwlock0FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock0Type) GetSec() RegisterSwlock0FieldSecEnumType {
	return RegisterSwlock0FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock0FieldSecMask) >> RegisterSwlock0FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock0Type) SetSec(value RegisterSwlock0FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock0FieldSecMask)|(uint32(value)<<RegisterSwlock0FieldSecShift))
}

type RegisterSwlock0FieldNsecEnumType uint8

const (
	RegisterSwlock0FieldNsecEnumRead_write   RegisterSwlock0FieldNsecEnumType = 0x0
	RegisterSwlock0FieldNsecEnumRead_only    RegisterSwlock0FieldNsecEnumType = 0x1
	RegisterSwlock0FieldNsecEnumInaccessible RegisterSwlock0FieldNsecEnumType = 0x3

	RegisterSwlock0FieldNsecShift = 2
	RegisterSwlock0FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock0Type) GetNsec() RegisterSwlock0FieldNsecEnumType {
	return RegisterSwlock0FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock0FieldNsecMask) >> RegisterSwlock0FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock0Type) SetNsec(value RegisterSwlock0FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock0FieldNsecMask)|(uint32(value)<<RegisterSwlock0FieldNsecShift))
}

// RegisterSwlock1Type Software lock register for page 1. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock1Type uint32

func (r *RegisterSwlock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock1FieldSecEnumType uint8

const (
	RegisterSwlock1FieldSecEnumRead_write   RegisterSwlock1FieldSecEnumType = 0x0
	RegisterSwlock1FieldSecEnumRead_only    RegisterSwlock1FieldSecEnumType = 0x1
	RegisterSwlock1FieldSecEnumInaccessible RegisterSwlock1FieldSecEnumType = 0x3

	RegisterSwlock1FieldSecShift = 0
	RegisterSwlock1FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock1Type) GetSec() RegisterSwlock1FieldSecEnumType {
	return RegisterSwlock1FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock1FieldSecMask) >> RegisterSwlock1FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock1Type) SetSec(value RegisterSwlock1FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock1FieldSecMask)|(uint32(value)<<RegisterSwlock1FieldSecShift))
}

type RegisterSwlock1FieldNsecEnumType uint8

const (
	RegisterSwlock1FieldNsecEnumRead_write   RegisterSwlock1FieldNsecEnumType = 0x0
	RegisterSwlock1FieldNsecEnumRead_only    RegisterSwlock1FieldNsecEnumType = 0x1
	RegisterSwlock1FieldNsecEnumInaccessible RegisterSwlock1FieldNsecEnumType = 0x3

	RegisterSwlock1FieldNsecShift = 2
	RegisterSwlock1FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock1Type) GetNsec() RegisterSwlock1FieldNsecEnumType {
	return RegisterSwlock1FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock1FieldNsecMask) >> RegisterSwlock1FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock1Type) SetNsec(value RegisterSwlock1FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock1FieldNsecMask)|(uint32(value)<<RegisterSwlock1FieldNsecShift))
}

// RegisterSwlock2Type Software lock register for page 2. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock2Type uint32

func (r *RegisterSwlock2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock2FieldSecEnumType uint8

const (
	RegisterSwlock2FieldSecEnumRead_write   RegisterSwlock2FieldSecEnumType = 0x0
	RegisterSwlock2FieldSecEnumRead_only    RegisterSwlock2FieldSecEnumType = 0x1
	RegisterSwlock2FieldSecEnumInaccessible RegisterSwlock2FieldSecEnumType = 0x3

	RegisterSwlock2FieldSecShift = 0
	RegisterSwlock2FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock2Type) GetSec() RegisterSwlock2FieldSecEnumType {
	return RegisterSwlock2FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock2FieldSecMask) >> RegisterSwlock2FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock2Type) SetSec(value RegisterSwlock2FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock2FieldSecMask)|(uint32(value)<<RegisterSwlock2FieldSecShift))
}

type RegisterSwlock2FieldNsecEnumType uint8

const (
	RegisterSwlock2FieldNsecEnumRead_write   RegisterSwlock2FieldNsecEnumType = 0x0
	RegisterSwlock2FieldNsecEnumRead_only    RegisterSwlock2FieldNsecEnumType = 0x1
	RegisterSwlock2FieldNsecEnumInaccessible RegisterSwlock2FieldNsecEnumType = 0x3

	RegisterSwlock2FieldNsecShift = 2
	RegisterSwlock2FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock2Type) GetNsec() RegisterSwlock2FieldNsecEnumType {
	return RegisterSwlock2FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock2FieldNsecMask) >> RegisterSwlock2FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock2Type) SetNsec(value RegisterSwlock2FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock2FieldNsecMask)|(uint32(value)<<RegisterSwlock2FieldNsecShift))
}

// RegisterSwlock3Type Software lock register for page 3. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock3Type uint32

func (r *RegisterSwlock3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock3FieldSecEnumType uint8

const (
	RegisterSwlock3FieldSecEnumRead_write   RegisterSwlock3FieldSecEnumType = 0x0
	RegisterSwlock3FieldSecEnumRead_only    RegisterSwlock3FieldSecEnumType = 0x1
	RegisterSwlock3FieldSecEnumInaccessible RegisterSwlock3FieldSecEnumType = 0x3

	RegisterSwlock3FieldSecShift = 0
	RegisterSwlock3FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock3Type) GetSec() RegisterSwlock3FieldSecEnumType {
	return RegisterSwlock3FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock3FieldSecMask) >> RegisterSwlock3FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock3Type) SetSec(value RegisterSwlock3FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock3FieldSecMask)|(uint32(value)<<RegisterSwlock3FieldSecShift))
}

type RegisterSwlock3FieldNsecEnumType uint8

const (
	RegisterSwlock3FieldNsecEnumRead_write   RegisterSwlock3FieldNsecEnumType = 0x0
	RegisterSwlock3FieldNsecEnumRead_only    RegisterSwlock3FieldNsecEnumType = 0x1
	RegisterSwlock3FieldNsecEnumInaccessible RegisterSwlock3FieldNsecEnumType = 0x3

	RegisterSwlock3FieldNsecShift = 2
	RegisterSwlock3FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock3Type) GetNsec() RegisterSwlock3FieldNsecEnumType {
	return RegisterSwlock3FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock3FieldNsecMask) >> RegisterSwlock3FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock3Type) SetNsec(value RegisterSwlock3FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock3FieldNsecMask)|(uint32(value)<<RegisterSwlock3FieldNsecShift))
}

// RegisterSwlock4Type Software lock register for page 4. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock4Type uint32

func (r *RegisterSwlock4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock4FieldSecEnumType uint8

const (
	RegisterSwlock4FieldSecEnumRead_write   RegisterSwlock4FieldSecEnumType = 0x0
	RegisterSwlock4FieldSecEnumRead_only    RegisterSwlock4FieldSecEnumType = 0x1
	RegisterSwlock4FieldSecEnumInaccessible RegisterSwlock4FieldSecEnumType = 0x3

	RegisterSwlock4FieldSecShift = 0
	RegisterSwlock4FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock4Type) GetSec() RegisterSwlock4FieldSecEnumType {
	return RegisterSwlock4FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock4FieldSecMask) >> RegisterSwlock4FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock4Type) SetSec(value RegisterSwlock4FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock4FieldSecMask)|(uint32(value)<<RegisterSwlock4FieldSecShift))
}

type RegisterSwlock4FieldNsecEnumType uint8

const (
	RegisterSwlock4FieldNsecEnumRead_write   RegisterSwlock4FieldNsecEnumType = 0x0
	RegisterSwlock4FieldNsecEnumRead_only    RegisterSwlock4FieldNsecEnumType = 0x1
	RegisterSwlock4FieldNsecEnumInaccessible RegisterSwlock4FieldNsecEnumType = 0x3

	RegisterSwlock4FieldNsecShift = 2
	RegisterSwlock4FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock4Type) GetNsec() RegisterSwlock4FieldNsecEnumType {
	return RegisterSwlock4FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock4FieldNsecMask) >> RegisterSwlock4FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock4Type) SetNsec(value RegisterSwlock4FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock4FieldNsecMask)|(uint32(value)<<RegisterSwlock4FieldNsecShift))
}

// RegisterSwlock5Type Software lock register for page 5. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock5Type uint32

func (r *RegisterSwlock5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock5FieldSecEnumType uint8

const (
	RegisterSwlock5FieldSecEnumRead_write   RegisterSwlock5FieldSecEnumType = 0x0
	RegisterSwlock5FieldSecEnumRead_only    RegisterSwlock5FieldSecEnumType = 0x1
	RegisterSwlock5FieldSecEnumInaccessible RegisterSwlock5FieldSecEnumType = 0x3

	RegisterSwlock5FieldSecShift = 0
	RegisterSwlock5FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock5Type) GetSec() RegisterSwlock5FieldSecEnumType {
	return RegisterSwlock5FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock5FieldSecMask) >> RegisterSwlock5FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock5Type) SetSec(value RegisterSwlock5FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock5FieldSecMask)|(uint32(value)<<RegisterSwlock5FieldSecShift))
}

type RegisterSwlock5FieldNsecEnumType uint8

const (
	RegisterSwlock5FieldNsecEnumRead_write   RegisterSwlock5FieldNsecEnumType = 0x0
	RegisterSwlock5FieldNsecEnumRead_only    RegisterSwlock5FieldNsecEnumType = 0x1
	RegisterSwlock5FieldNsecEnumInaccessible RegisterSwlock5FieldNsecEnumType = 0x3

	RegisterSwlock5FieldNsecShift = 2
	RegisterSwlock5FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock5Type) GetNsec() RegisterSwlock5FieldNsecEnumType {
	return RegisterSwlock5FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock5FieldNsecMask) >> RegisterSwlock5FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock5Type) SetNsec(value RegisterSwlock5FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock5FieldNsecMask)|(uint32(value)<<RegisterSwlock5FieldNsecShift))
}

// RegisterSwlock6Type Software lock register for page 6. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock6Type uint32

func (r *RegisterSwlock6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock6FieldSecEnumType uint8

const (
	RegisterSwlock6FieldSecEnumRead_write   RegisterSwlock6FieldSecEnumType = 0x0
	RegisterSwlock6FieldSecEnumRead_only    RegisterSwlock6FieldSecEnumType = 0x1
	RegisterSwlock6FieldSecEnumInaccessible RegisterSwlock6FieldSecEnumType = 0x3

	RegisterSwlock6FieldSecShift = 0
	RegisterSwlock6FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock6Type) GetSec() RegisterSwlock6FieldSecEnumType {
	return RegisterSwlock6FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock6FieldSecMask) >> RegisterSwlock6FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock6Type) SetSec(value RegisterSwlock6FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock6FieldSecMask)|(uint32(value)<<RegisterSwlock6FieldSecShift))
}

type RegisterSwlock6FieldNsecEnumType uint8

const (
	RegisterSwlock6FieldNsecEnumRead_write   RegisterSwlock6FieldNsecEnumType = 0x0
	RegisterSwlock6FieldNsecEnumRead_only    RegisterSwlock6FieldNsecEnumType = 0x1
	RegisterSwlock6FieldNsecEnumInaccessible RegisterSwlock6FieldNsecEnumType = 0x3

	RegisterSwlock6FieldNsecShift = 2
	RegisterSwlock6FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock6Type) GetNsec() RegisterSwlock6FieldNsecEnumType {
	return RegisterSwlock6FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock6FieldNsecMask) >> RegisterSwlock6FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock6Type) SetNsec(value RegisterSwlock6FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock6FieldNsecMask)|(uint32(value)<<RegisterSwlock6FieldNsecShift))
}

// RegisterSwlock7Type Software lock register for page 7. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock7Type uint32

func (r *RegisterSwlock7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock7FieldSecEnumType uint8

const (
	RegisterSwlock7FieldSecEnumRead_write   RegisterSwlock7FieldSecEnumType = 0x0
	RegisterSwlock7FieldSecEnumRead_only    RegisterSwlock7FieldSecEnumType = 0x1
	RegisterSwlock7FieldSecEnumInaccessible RegisterSwlock7FieldSecEnumType = 0x3

	RegisterSwlock7FieldSecShift = 0
	RegisterSwlock7FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock7Type) GetSec() RegisterSwlock7FieldSecEnumType {
	return RegisterSwlock7FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock7FieldSecMask) >> RegisterSwlock7FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock7Type) SetSec(value RegisterSwlock7FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock7FieldSecMask)|(uint32(value)<<RegisterSwlock7FieldSecShift))
}

type RegisterSwlock7FieldNsecEnumType uint8

const (
	RegisterSwlock7FieldNsecEnumRead_write   RegisterSwlock7FieldNsecEnumType = 0x0
	RegisterSwlock7FieldNsecEnumRead_only    RegisterSwlock7FieldNsecEnumType = 0x1
	RegisterSwlock7FieldNsecEnumInaccessible RegisterSwlock7FieldNsecEnumType = 0x3

	RegisterSwlock7FieldNsecShift = 2
	RegisterSwlock7FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock7Type) GetNsec() RegisterSwlock7FieldNsecEnumType {
	return RegisterSwlock7FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock7FieldNsecMask) >> RegisterSwlock7FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock7Type) SetNsec(value RegisterSwlock7FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock7FieldNsecMask)|(uint32(value)<<RegisterSwlock7FieldNsecShift))
}

// RegisterSwlock8Type Software lock register for page 8. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock8Type uint32

func (r *RegisterSwlock8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock8FieldSecEnumType uint8

const (
	RegisterSwlock8FieldSecEnumRead_write   RegisterSwlock8FieldSecEnumType = 0x0
	RegisterSwlock8FieldSecEnumRead_only    RegisterSwlock8FieldSecEnumType = 0x1
	RegisterSwlock8FieldSecEnumInaccessible RegisterSwlock8FieldSecEnumType = 0x3

	RegisterSwlock8FieldSecShift = 0
	RegisterSwlock8FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock8Type) GetSec() RegisterSwlock8FieldSecEnumType {
	return RegisterSwlock8FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock8FieldSecMask) >> RegisterSwlock8FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock8Type) SetSec(value RegisterSwlock8FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock8FieldSecMask)|(uint32(value)<<RegisterSwlock8FieldSecShift))
}

type RegisterSwlock8FieldNsecEnumType uint8

const (
	RegisterSwlock8FieldNsecEnumRead_write   RegisterSwlock8FieldNsecEnumType = 0x0
	RegisterSwlock8FieldNsecEnumRead_only    RegisterSwlock8FieldNsecEnumType = 0x1
	RegisterSwlock8FieldNsecEnumInaccessible RegisterSwlock8FieldNsecEnumType = 0x3

	RegisterSwlock8FieldNsecShift = 2
	RegisterSwlock8FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock8Type) GetNsec() RegisterSwlock8FieldNsecEnumType {
	return RegisterSwlock8FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock8FieldNsecMask) >> RegisterSwlock8FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock8Type) SetNsec(value RegisterSwlock8FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock8FieldNsecMask)|(uint32(value)<<RegisterSwlock8FieldNsecShift))
}

// RegisterSwlock9Type Software lock register for page 9. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock9Type uint32

func (r *RegisterSwlock9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock9FieldSecEnumType uint8

const (
	RegisterSwlock9FieldSecEnumRead_write   RegisterSwlock9FieldSecEnumType = 0x0
	RegisterSwlock9FieldSecEnumRead_only    RegisterSwlock9FieldSecEnumType = 0x1
	RegisterSwlock9FieldSecEnumInaccessible RegisterSwlock9FieldSecEnumType = 0x3

	RegisterSwlock9FieldSecShift = 0
	RegisterSwlock9FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock9Type) GetSec() RegisterSwlock9FieldSecEnumType {
	return RegisterSwlock9FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock9FieldSecMask) >> RegisterSwlock9FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock9Type) SetSec(value RegisterSwlock9FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock9FieldSecMask)|(uint32(value)<<RegisterSwlock9FieldSecShift))
}

type RegisterSwlock9FieldNsecEnumType uint8

const (
	RegisterSwlock9FieldNsecEnumRead_write   RegisterSwlock9FieldNsecEnumType = 0x0
	RegisterSwlock9FieldNsecEnumRead_only    RegisterSwlock9FieldNsecEnumType = 0x1
	RegisterSwlock9FieldNsecEnumInaccessible RegisterSwlock9FieldNsecEnumType = 0x3

	RegisterSwlock9FieldNsecShift = 2
	RegisterSwlock9FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock9Type) GetNsec() RegisterSwlock9FieldNsecEnumType {
	return RegisterSwlock9FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock9FieldNsecMask) >> RegisterSwlock9FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock9Type) SetNsec(value RegisterSwlock9FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock9FieldNsecMask)|(uint32(value)<<RegisterSwlock9FieldNsecShift))
}

// RegisterSwlock10Type Software lock register for page 10. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock10Type uint32

func (r *RegisterSwlock10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock10FieldSecEnumType uint8

const (
	RegisterSwlock10FieldSecEnumRead_write   RegisterSwlock10FieldSecEnumType = 0x0
	RegisterSwlock10FieldSecEnumRead_only    RegisterSwlock10FieldSecEnumType = 0x1
	RegisterSwlock10FieldSecEnumInaccessible RegisterSwlock10FieldSecEnumType = 0x3

	RegisterSwlock10FieldSecShift = 0
	RegisterSwlock10FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock10Type) GetSec() RegisterSwlock10FieldSecEnumType {
	return RegisterSwlock10FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock10FieldSecMask) >> RegisterSwlock10FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock10Type) SetSec(value RegisterSwlock10FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock10FieldSecMask)|(uint32(value)<<RegisterSwlock10FieldSecShift))
}

type RegisterSwlock10FieldNsecEnumType uint8

const (
	RegisterSwlock10FieldNsecEnumRead_write   RegisterSwlock10FieldNsecEnumType = 0x0
	RegisterSwlock10FieldNsecEnumRead_only    RegisterSwlock10FieldNsecEnumType = 0x1
	RegisterSwlock10FieldNsecEnumInaccessible RegisterSwlock10FieldNsecEnumType = 0x3

	RegisterSwlock10FieldNsecShift = 2
	RegisterSwlock10FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock10Type) GetNsec() RegisterSwlock10FieldNsecEnumType {
	return RegisterSwlock10FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock10FieldNsecMask) >> RegisterSwlock10FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock10Type) SetNsec(value RegisterSwlock10FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock10FieldNsecMask)|(uint32(value)<<RegisterSwlock10FieldNsecShift))
}

// RegisterSwlock11Type Software lock register for page 11. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock11Type uint32

func (r *RegisterSwlock11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock11FieldSecEnumType uint8

const (
	RegisterSwlock11FieldSecEnumRead_write   RegisterSwlock11FieldSecEnumType = 0x0
	RegisterSwlock11FieldSecEnumRead_only    RegisterSwlock11FieldSecEnumType = 0x1
	RegisterSwlock11FieldSecEnumInaccessible RegisterSwlock11FieldSecEnumType = 0x3

	RegisterSwlock11FieldSecShift = 0
	RegisterSwlock11FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock11Type) GetSec() RegisterSwlock11FieldSecEnumType {
	return RegisterSwlock11FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock11FieldSecMask) >> RegisterSwlock11FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock11Type) SetSec(value RegisterSwlock11FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock11FieldSecMask)|(uint32(value)<<RegisterSwlock11FieldSecShift))
}

type RegisterSwlock11FieldNsecEnumType uint8

const (
	RegisterSwlock11FieldNsecEnumRead_write   RegisterSwlock11FieldNsecEnumType = 0x0
	RegisterSwlock11FieldNsecEnumRead_only    RegisterSwlock11FieldNsecEnumType = 0x1
	RegisterSwlock11FieldNsecEnumInaccessible RegisterSwlock11FieldNsecEnumType = 0x3

	RegisterSwlock11FieldNsecShift = 2
	RegisterSwlock11FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock11Type) GetNsec() RegisterSwlock11FieldNsecEnumType {
	return RegisterSwlock11FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock11FieldNsecMask) >> RegisterSwlock11FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock11Type) SetNsec(value RegisterSwlock11FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock11FieldNsecMask)|(uint32(value)<<RegisterSwlock11FieldNsecShift))
}

// RegisterSwlock12Type Software lock register for page 12. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock12Type uint32

func (r *RegisterSwlock12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock12FieldSecEnumType uint8

const (
	RegisterSwlock12FieldSecEnumRead_write   RegisterSwlock12FieldSecEnumType = 0x0
	RegisterSwlock12FieldSecEnumRead_only    RegisterSwlock12FieldSecEnumType = 0x1
	RegisterSwlock12FieldSecEnumInaccessible RegisterSwlock12FieldSecEnumType = 0x3

	RegisterSwlock12FieldSecShift = 0
	RegisterSwlock12FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock12Type) GetSec() RegisterSwlock12FieldSecEnumType {
	return RegisterSwlock12FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock12FieldSecMask) >> RegisterSwlock12FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock12Type) SetSec(value RegisterSwlock12FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock12FieldSecMask)|(uint32(value)<<RegisterSwlock12FieldSecShift))
}

type RegisterSwlock12FieldNsecEnumType uint8

const (
	RegisterSwlock12FieldNsecEnumRead_write   RegisterSwlock12FieldNsecEnumType = 0x0
	RegisterSwlock12FieldNsecEnumRead_only    RegisterSwlock12FieldNsecEnumType = 0x1
	RegisterSwlock12FieldNsecEnumInaccessible RegisterSwlock12FieldNsecEnumType = 0x3

	RegisterSwlock12FieldNsecShift = 2
	RegisterSwlock12FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock12Type) GetNsec() RegisterSwlock12FieldNsecEnumType {
	return RegisterSwlock12FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock12FieldNsecMask) >> RegisterSwlock12FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock12Type) SetNsec(value RegisterSwlock12FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock12FieldNsecMask)|(uint32(value)<<RegisterSwlock12FieldNsecShift))
}

// RegisterSwlock13Type Software lock register for page 13. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock13Type uint32

func (r *RegisterSwlock13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock13FieldSecEnumType uint8

const (
	RegisterSwlock13FieldSecEnumRead_write   RegisterSwlock13FieldSecEnumType = 0x0
	RegisterSwlock13FieldSecEnumRead_only    RegisterSwlock13FieldSecEnumType = 0x1
	RegisterSwlock13FieldSecEnumInaccessible RegisterSwlock13FieldSecEnumType = 0x3

	RegisterSwlock13FieldSecShift = 0
	RegisterSwlock13FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock13Type) GetSec() RegisterSwlock13FieldSecEnumType {
	return RegisterSwlock13FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock13FieldSecMask) >> RegisterSwlock13FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock13Type) SetSec(value RegisterSwlock13FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock13FieldSecMask)|(uint32(value)<<RegisterSwlock13FieldSecShift))
}

type RegisterSwlock13FieldNsecEnumType uint8

const (
	RegisterSwlock13FieldNsecEnumRead_write   RegisterSwlock13FieldNsecEnumType = 0x0
	RegisterSwlock13FieldNsecEnumRead_only    RegisterSwlock13FieldNsecEnumType = 0x1
	RegisterSwlock13FieldNsecEnumInaccessible RegisterSwlock13FieldNsecEnumType = 0x3

	RegisterSwlock13FieldNsecShift = 2
	RegisterSwlock13FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock13Type) GetNsec() RegisterSwlock13FieldNsecEnumType {
	return RegisterSwlock13FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock13FieldNsecMask) >> RegisterSwlock13FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock13Type) SetNsec(value RegisterSwlock13FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock13FieldNsecMask)|(uint32(value)<<RegisterSwlock13FieldNsecShift))
}

// RegisterSwlock14Type Software lock register for page 14. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock14Type uint32

func (r *RegisterSwlock14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock14FieldSecEnumType uint8

const (
	RegisterSwlock14FieldSecEnumRead_write   RegisterSwlock14FieldSecEnumType = 0x0
	RegisterSwlock14FieldSecEnumRead_only    RegisterSwlock14FieldSecEnumType = 0x1
	RegisterSwlock14FieldSecEnumInaccessible RegisterSwlock14FieldSecEnumType = 0x3

	RegisterSwlock14FieldSecShift = 0
	RegisterSwlock14FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock14Type) GetSec() RegisterSwlock14FieldSecEnumType {
	return RegisterSwlock14FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock14FieldSecMask) >> RegisterSwlock14FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock14Type) SetSec(value RegisterSwlock14FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock14FieldSecMask)|(uint32(value)<<RegisterSwlock14FieldSecShift))
}

type RegisterSwlock14FieldNsecEnumType uint8

const (
	RegisterSwlock14FieldNsecEnumRead_write   RegisterSwlock14FieldNsecEnumType = 0x0
	RegisterSwlock14FieldNsecEnumRead_only    RegisterSwlock14FieldNsecEnumType = 0x1
	RegisterSwlock14FieldNsecEnumInaccessible RegisterSwlock14FieldNsecEnumType = 0x3

	RegisterSwlock14FieldNsecShift = 2
	RegisterSwlock14FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock14Type) GetNsec() RegisterSwlock14FieldNsecEnumType {
	return RegisterSwlock14FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock14FieldNsecMask) >> RegisterSwlock14FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock14Type) SetNsec(value RegisterSwlock14FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock14FieldNsecMask)|(uint32(value)<<RegisterSwlock14FieldNsecShift))
}

// RegisterSwlock15Type Software lock register for page 15. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock15Type uint32

func (r *RegisterSwlock15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock15FieldSecEnumType uint8

const (
	RegisterSwlock15FieldSecEnumRead_write   RegisterSwlock15FieldSecEnumType = 0x0
	RegisterSwlock15FieldSecEnumRead_only    RegisterSwlock15FieldSecEnumType = 0x1
	RegisterSwlock15FieldSecEnumInaccessible RegisterSwlock15FieldSecEnumType = 0x3

	RegisterSwlock15FieldSecShift = 0
	RegisterSwlock15FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock15Type) GetSec() RegisterSwlock15FieldSecEnumType {
	return RegisterSwlock15FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock15FieldSecMask) >> RegisterSwlock15FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock15Type) SetSec(value RegisterSwlock15FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock15FieldSecMask)|(uint32(value)<<RegisterSwlock15FieldSecShift))
}

type RegisterSwlock15FieldNsecEnumType uint8

const (
	RegisterSwlock15FieldNsecEnumRead_write   RegisterSwlock15FieldNsecEnumType = 0x0
	RegisterSwlock15FieldNsecEnumRead_only    RegisterSwlock15FieldNsecEnumType = 0x1
	RegisterSwlock15FieldNsecEnumInaccessible RegisterSwlock15FieldNsecEnumType = 0x3

	RegisterSwlock15FieldNsecShift = 2
	RegisterSwlock15FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock15Type) GetNsec() RegisterSwlock15FieldNsecEnumType {
	return RegisterSwlock15FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock15FieldNsecMask) >> RegisterSwlock15FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock15Type) SetNsec(value RegisterSwlock15FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock15FieldNsecMask)|(uint32(value)<<RegisterSwlock15FieldNsecShift))
}

// RegisterSwlock16Type Software lock register for page 16. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock16Type uint32

func (r *RegisterSwlock16Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock16Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock16Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock16Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock16Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock16FieldSecEnumType uint8

const (
	RegisterSwlock16FieldSecEnumRead_write   RegisterSwlock16FieldSecEnumType = 0x0
	RegisterSwlock16FieldSecEnumRead_only    RegisterSwlock16FieldSecEnumType = 0x1
	RegisterSwlock16FieldSecEnumInaccessible RegisterSwlock16FieldSecEnumType = 0x3

	RegisterSwlock16FieldSecShift = 0
	RegisterSwlock16FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock16Type) GetSec() RegisterSwlock16FieldSecEnumType {
	return RegisterSwlock16FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock16FieldSecMask) >> RegisterSwlock16FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock16Type) SetSec(value RegisterSwlock16FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock16FieldSecMask)|(uint32(value)<<RegisterSwlock16FieldSecShift))
}

type RegisterSwlock16FieldNsecEnumType uint8

const (
	RegisterSwlock16FieldNsecEnumRead_write   RegisterSwlock16FieldNsecEnumType = 0x0
	RegisterSwlock16FieldNsecEnumRead_only    RegisterSwlock16FieldNsecEnumType = 0x1
	RegisterSwlock16FieldNsecEnumInaccessible RegisterSwlock16FieldNsecEnumType = 0x3

	RegisterSwlock16FieldNsecShift = 2
	RegisterSwlock16FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock16Type) GetNsec() RegisterSwlock16FieldNsecEnumType {
	return RegisterSwlock16FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock16FieldNsecMask) >> RegisterSwlock16FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock16Type) SetNsec(value RegisterSwlock16FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock16FieldNsecMask)|(uint32(value)<<RegisterSwlock16FieldNsecShift))
}

// RegisterSwlock17Type Software lock register for page 17. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock17Type uint32

func (r *RegisterSwlock17Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock17Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock17Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock17Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock17Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock17FieldSecEnumType uint8

const (
	RegisterSwlock17FieldSecEnumRead_write   RegisterSwlock17FieldSecEnumType = 0x0
	RegisterSwlock17FieldSecEnumRead_only    RegisterSwlock17FieldSecEnumType = 0x1
	RegisterSwlock17FieldSecEnumInaccessible RegisterSwlock17FieldSecEnumType = 0x3

	RegisterSwlock17FieldSecShift = 0
	RegisterSwlock17FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock17Type) GetSec() RegisterSwlock17FieldSecEnumType {
	return RegisterSwlock17FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock17FieldSecMask) >> RegisterSwlock17FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock17Type) SetSec(value RegisterSwlock17FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock17FieldSecMask)|(uint32(value)<<RegisterSwlock17FieldSecShift))
}

type RegisterSwlock17FieldNsecEnumType uint8

const (
	RegisterSwlock17FieldNsecEnumRead_write   RegisterSwlock17FieldNsecEnumType = 0x0
	RegisterSwlock17FieldNsecEnumRead_only    RegisterSwlock17FieldNsecEnumType = 0x1
	RegisterSwlock17FieldNsecEnumInaccessible RegisterSwlock17FieldNsecEnumType = 0x3

	RegisterSwlock17FieldNsecShift = 2
	RegisterSwlock17FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock17Type) GetNsec() RegisterSwlock17FieldNsecEnumType {
	return RegisterSwlock17FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock17FieldNsecMask) >> RegisterSwlock17FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock17Type) SetNsec(value RegisterSwlock17FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock17FieldNsecMask)|(uint32(value)<<RegisterSwlock17FieldNsecShift))
}

// RegisterSwlock18Type Software lock register for page 18. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock18Type uint32

func (r *RegisterSwlock18Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock18Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock18Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock18Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock18Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock18FieldSecEnumType uint8

const (
	RegisterSwlock18FieldSecEnumRead_write   RegisterSwlock18FieldSecEnumType = 0x0
	RegisterSwlock18FieldSecEnumRead_only    RegisterSwlock18FieldSecEnumType = 0x1
	RegisterSwlock18FieldSecEnumInaccessible RegisterSwlock18FieldSecEnumType = 0x3

	RegisterSwlock18FieldSecShift = 0
	RegisterSwlock18FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock18Type) GetSec() RegisterSwlock18FieldSecEnumType {
	return RegisterSwlock18FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock18FieldSecMask) >> RegisterSwlock18FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock18Type) SetSec(value RegisterSwlock18FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock18FieldSecMask)|(uint32(value)<<RegisterSwlock18FieldSecShift))
}

type RegisterSwlock18FieldNsecEnumType uint8

const (
	RegisterSwlock18FieldNsecEnumRead_write   RegisterSwlock18FieldNsecEnumType = 0x0
	RegisterSwlock18FieldNsecEnumRead_only    RegisterSwlock18FieldNsecEnumType = 0x1
	RegisterSwlock18FieldNsecEnumInaccessible RegisterSwlock18FieldNsecEnumType = 0x3

	RegisterSwlock18FieldNsecShift = 2
	RegisterSwlock18FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock18Type) GetNsec() RegisterSwlock18FieldNsecEnumType {
	return RegisterSwlock18FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock18FieldNsecMask) >> RegisterSwlock18FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock18Type) SetNsec(value RegisterSwlock18FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock18FieldNsecMask)|(uint32(value)<<RegisterSwlock18FieldNsecShift))
}

// RegisterSwlock19Type Software lock register for page 19. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock19Type uint32

func (r *RegisterSwlock19Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock19Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock19Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock19Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock19Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock19FieldSecEnumType uint8

const (
	RegisterSwlock19FieldSecEnumRead_write   RegisterSwlock19FieldSecEnumType = 0x0
	RegisterSwlock19FieldSecEnumRead_only    RegisterSwlock19FieldSecEnumType = 0x1
	RegisterSwlock19FieldSecEnumInaccessible RegisterSwlock19FieldSecEnumType = 0x3

	RegisterSwlock19FieldSecShift = 0
	RegisterSwlock19FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock19Type) GetSec() RegisterSwlock19FieldSecEnumType {
	return RegisterSwlock19FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock19FieldSecMask) >> RegisterSwlock19FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock19Type) SetSec(value RegisterSwlock19FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock19FieldSecMask)|(uint32(value)<<RegisterSwlock19FieldSecShift))
}

type RegisterSwlock19FieldNsecEnumType uint8

const (
	RegisterSwlock19FieldNsecEnumRead_write   RegisterSwlock19FieldNsecEnumType = 0x0
	RegisterSwlock19FieldNsecEnumRead_only    RegisterSwlock19FieldNsecEnumType = 0x1
	RegisterSwlock19FieldNsecEnumInaccessible RegisterSwlock19FieldNsecEnumType = 0x3

	RegisterSwlock19FieldNsecShift = 2
	RegisterSwlock19FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock19Type) GetNsec() RegisterSwlock19FieldNsecEnumType {
	return RegisterSwlock19FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock19FieldNsecMask) >> RegisterSwlock19FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock19Type) SetNsec(value RegisterSwlock19FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock19FieldNsecMask)|(uint32(value)<<RegisterSwlock19FieldNsecShift))
}

// RegisterSwlock20Type Software lock register for page 20. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock20Type uint32

func (r *RegisterSwlock20Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock20Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock20Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock20Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock20Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock20FieldSecEnumType uint8

const (
	RegisterSwlock20FieldSecEnumRead_write   RegisterSwlock20FieldSecEnumType = 0x0
	RegisterSwlock20FieldSecEnumRead_only    RegisterSwlock20FieldSecEnumType = 0x1
	RegisterSwlock20FieldSecEnumInaccessible RegisterSwlock20FieldSecEnumType = 0x3

	RegisterSwlock20FieldSecShift = 0
	RegisterSwlock20FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock20Type) GetSec() RegisterSwlock20FieldSecEnumType {
	return RegisterSwlock20FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock20FieldSecMask) >> RegisterSwlock20FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock20Type) SetSec(value RegisterSwlock20FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock20FieldSecMask)|(uint32(value)<<RegisterSwlock20FieldSecShift))
}

type RegisterSwlock20FieldNsecEnumType uint8

const (
	RegisterSwlock20FieldNsecEnumRead_write   RegisterSwlock20FieldNsecEnumType = 0x0
	RegisterSwlock20FieldNsecEnumRead_only    RegisterSwlock20FieldNsecEnumType = 0x1
	RegisterSwlock20FieldNsecEnumInaccessible RegisterSwlock20FieldNsecEnumType = 0x3

	RegisterSwlock20FieldNsecShift = 2
	RegisterSwlock20FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock20Type) GetNsec() RegisterSwlock20FieldNsecEnumType {
	return RegisterSwlock20FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock20FieldNsecMask) >> RegisterSwlock20FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock20Type) SetNsec(value RegisterSwlock20FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock20FieldNsecMask)|(uint32(value)<<RegisterSwlock20FieldNsecShift))
}

// RegisterSwlock21Type Software lock register for page 21. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock21Type uint32

func (r *RegisterSwlock21Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock21Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock21Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock21Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock21Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock21FieldSecEnumType uint8

const (
	RegisterSwlock21FieldSecEnumRead_write   RegisterSwlock21FieldSecEnumType = 0x0
	RegisterSwlock21FieldSecEnumRead_only    RegisterSwlock21FieldSecEnumType = 0x1
	RegisterSwlock21FieldSecEnumInaccessible RegisterSwlock21FieldSecEnumType = 0x3

	RegisterSwlock21FieldSecShift = 0
	RegisterSwlock21FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock21Type) GetSec() RegisterSwlock21FieldSecEnumType {
	return RegisterSwlock21FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock21FieldSecMask) >> RegisterSwlock21FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock21Type) SetSec(value RegisterSwlock21FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock21FieldSecMask)|(uint32(value)<<RegisterSwlock21FieldSecShift))
}

type RegisterSwlock21FieldNsecEnumType uint8

const (
	RegisterSwlock21FieldNsecEnumRead_write   RegisterSwlock21FieldNsecEnumType = 0x0
	RegisterSwlock21FieldNsecEnumRead_only    RegisterSwlock21FieldNsecEnumType = 0x1
	RegisterSwlock21FieldNsecEnumInaccessible RegisterSwlock21FieldNsecEnumType = 0x3

	RegisterSwlock21FieldNsecShift = 2
	RegisterSwlock21FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock21Type) GetNsec() RegisterSwlock21FieldNsecEnumType {
	return RegisterSwlock21FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock21FieldNsecMask) >> RegisterSwlock21FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock21Type) SetNsec(value RegisterSwlock21FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock21FieldNsecMask)|(uint32(value)<<RegisterSwlock21FieldNsecShift))
}

// RegisterSwlock22Type Software lock register for page 22. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock22Type uint32

func (r *RegisterSwlock22Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock22Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock22Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock22Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock22Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock22FieldSecEnumType uint8

const (
	RegisterSwlock22FieldSecEnumRead_write   RegisterSwlock22FieldSecEnumType = 0x0
	RegisterSwlock22FieldSecEnumRead_only    RegisterSwlock22FieldSecEnumType = 0x1
	RegisterSwlock22FieldSecEnumInaccessible RegisterSwlock22FieldSecEnumType = 0x3

	RegisterSwlock22FieldSecShift = 0
	RegisterSwlock22FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock22Type) GetSec() RegisterSwlock22FieldSecEnumType {
	return RegisterSwlock22FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock22FieldSecMask) >> RegisterSwlock22FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock22Type) SetSec(value RegisterSwlock22FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock22FieldSecMask)|(uint32(value)<<RegisterSwlock22FieldSecShift))
}

type RegisterSwlock22FieldNsecEnumType uint8

const (
	RegisterSwlock22FieldNsecEnumRead_write   RegisterSwlock22FieldNsecEnumType = 0x0
	RegisterSwlock22FieldNsecEnumRead_only    RegisterSwlock22FieldNsecEnumType = 0x1
	RegisterSwlock22FieldNsecEnumInaccessible RegisterSwlock22FieldNsecEnumType = 0x3

	RegisterSwlock22FieldNsecShift = 2
	RegisterSwlock22FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock22Type) GetNsec() RegisterSwlock22FieldNsecEnumType {
	return RegisterSwlock22FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock22FieldNsecMask) >> RegisterSwlock22FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock22Type) SetNsec(value RegisterSwlock22FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock22FieldNsecMask)|(uint32(value)<<RegisterSwlock22FieldNsecShift))
}

// RegisterSwlock23Type Software lock register for page 23. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock23Type uint32

func (r *RegisterSwlock23Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock23Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock23Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock23Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock23Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock23FieldSecEnumType uint8

const (
	RegisterSwlock23FieldSecEnumRead_write   RegisterSwlock23FieldSecEnumType = 0x0
	RegisterSwlock23FieldSecEnumRead_only    RegisterSwlock23FieldSecEnumType = 0x1
	RegisterSwlock23FieldSecEnumInaccessible RegisterSwlock23FieldSecEnumType = 0x3

	RegisterSwlock23FieldSecShift = 0
	RegisterSwlock23FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock23Type) GetSec() RegisterSwlock23FieldSecEnumType {
	return RegisterSwlock23FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock23FieldSecMask) >> RegisterSwlock23FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock23Type) SetSec(value RegisterSwlock23FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock23FieldSecMask)|(uint32(value)<<RegisterSwlock23FieldSecShift))
}

type RegisterSwlock23FieldNsecEnumType uint8

const (
	RegisterSwlock23FieldNsecEnumRead_write   RegisterSwlock23FieldNsecEnumType = 0x0
	RegisterSwlock23FieldNsecEnumRead_only    RegisterSwlock23FieldNsecEnumType = 0x1
	RegisterSwlock23FieldNsecEnumInaccessible RegisterSwlock23FieldNsecEnumType = 0x3

	RegisterSwlock23FieldNsecShift = 2
	RegisterSwlock23FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock23Type) GetNsec() RegisterSwlock23FieldNsecEnumType {
	return RegisterSwlock23FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock23FieldNsecMask) >> RegisterSwlock23FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock23Type) SetNsec(value RegisterSwlock23FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock23FieldNsecMask)|(uint32(value)<<RegisterSwlock23FieldNsecShift))
}

// RegisterSwlock24Type Software lock register for page 24. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock24Type uint32

func (r *RegisterSwlock24Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock24Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock24Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock24Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock24Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock24FieldSecEnumType uint8

const (
	RegisterSwlock24FieldSecEnumRead_write   RegisterSwlock24FieldSecEnumType = 0x0
	RegisterSwlock24FieldSecEnumRead_only    RegisterSwlock24FieldSecEnumType = 0x1
	RegisterSwlock24FieldSecEnumInaccessible RegisterSwlock24FieldSecEnumType = 0x3

	RegisterSwlock24FieldSecShift = 0
	RegisterSwlock24FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock24Type) GetSec() RegisterSwlock24FieldSecEnumType {
	return RegisterSwlock24FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock24FieldSecMask) >> RegisterSwlock24FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock24Type) SetSec(value RegisterSwlock24FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock24FieldSecMask)|(uint32(value)<<RegisterSwlock24FieldSecShift))
}

type RegisterSwlock24FieldNsecEnumType uint8

const (
	RegisterSwlock24FieldNsecEnumRead_write   RegisterSwlock24FieldNsecEnumType = 0x0
	RegisterSwlock24FieldNsecEnumRead_only    RegisterSwlock24FieldNsecEnumType = 0x1
	RegisterSwlock24FieldNsecEnumInaccessible RegisterSwlock24FieldNsecEnumType = 0x3

	RegisterSwlock24FieldNsecShift = 2
	RegisterSwlock24FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock24Type) GetNsec() RegisterSwlock24FieldNsecEnumType {
	return RegisterSwlock24FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock24FieldNsecMask) >> RegisterSwlock24FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock24Type) SetNsec(value RegisterSwlock24FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock24FieldNsecMask)|(uint32(value)<<RegisterSwlock24FieldNsecShift))
}

// RegisterSwlock25Type Software lock register for page 25. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock25Type uint32

func (r *RegisterSwlock25Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock25Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock25Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock25Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock25Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock25FieldSecEnumType uint8

const (
	RegisterSwlock25FieldSecEnumRead_write   RegisterSwlock25FieldSecEnumType = 0x0
	RegisterSwlock25FieldSecEnumRead_only    RegisterSwlock25FieldSecEnumType = 0x1
	RegisterSwlock25FieldSecEnumInaccessible RegisterSwlock25FieldSecEnumType = 0x3

	RegisterSwlock25FieldSecShift = 0
	RegisterSwlock25FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock25Type) GetSec() RegisterSwlock25FieldSecEnumType {
	return RegisterSwlock25FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock25FieldSecMask) >> RegisterSwlock25FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock25Type) SetSec(value RegisterSwlock25FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock25FieldSecMask)|(uint32(value)<<RegisterSwlock25FieldSecShift))
}

type RegisterSwlock25FieldNsecEnumType uint8

const (
	RegisterSwlock25FieldNsecEnumRead_write   RegisterSwlock25FieldNsecEnumType = 0x0
	RegisterSwlock25FieldNsecEnumRead_only    RegisterSwlock25FieldNsecEnumType = 0x1
	RegisterSwlock25FieldNsecEnumInaccessible RegisterSwlock25FieldNsecEnumType = 0x3

	RegisterSwlock25FieldNsecShift = 2
	RegisterSwlock25FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock25Type) GetNsec() RegisterSwlock25FieldNsecEnumType {
	return RegisterSwlock25FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock25FieldNsecMask) >> RegisterSwlock25FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock25Type) SetNsec(value RegisterSwlock25FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock25FieldNsecMask)|(uint32(value)<<RegisterSwlock25FieldNsecShift))
}

// RegisterSwlock26Type Software lock register for page 26. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock26Type uint32

func (r *RegisterSwlock26Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock26Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock26Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock26Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock26Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock26FieldSecEnumType uint8

const (
	RegisterSwlock26FieldSecEnumRead_write   RegisterSwlock26FieldSecEnumType = 0x0
	RegisterSwlock26FieldSecEnumRead_only    RegisterSwlock26FieldSecEnumType = 0x1
	RegisterSwlock26FieldSecEnumInaccessible RegisterSwlock26FieldSecEnumType = 0x3

	RegisterSwlock26FieldSecShift = 0
	RegisterSwlock26FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock26Type) GetSec() RegisterSwlock26FieldSecEnumType {
	return RegisterSwlock26FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock26FieldSecMask) >> RegisterSwlock26FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock26Type) SetSec(value RegisterSwlock26FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock26FieldSecMask)|(uint32(value)<<RegisterSwlock26FieldSecShift))
}

type RegisterSwlock26FieldNsecEnumType uint8

const (
	RegisterSwlock26FieldNsecEnumRead_write   RegisterSwlock26FieldNsecEnumType = 0x0
	RegisterSwlock26FieldNsecEnumRead_only    RegisterSwlock26FieldNsecEnumType = 0x1
	RegisterSwlock26FieldNsecEnumInaccessible RegisterSwlock26FieldNsecEnumType = 0x3

	RegisterSwlock26FieldNsecShift = 2
	RegisterSwlock26FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock26Type) GetNsec() RegisterSwlock26FieldNsecEnumType {
	return RegisterSwlock26FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock26FieldNsecMask) >> RegisterSwlock26FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock26Type) SetNsec(value RegisterSwlock26FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock26FieldNsecMask)|(uint32(value)<<RegisterSwlock26FieldNsecShift))
}

// RegisterSwlock27Type Software lock register for page 27. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock27Type uint32

func (r *RegisterSwlock27Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock27Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock27Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock27Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock27Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock27FieldSecEnumType uint8

const (
	RegisterSwlock27FieldSecEnumRead_write   RegisterSwlock27FieldSecEnumType = 0x0
	RegisterSwlock27FieldSecEnumRead_only    RegisterSwlock27FieldSecEnumType = 0x1
	RegisterSwlock27FieldSecEnumInaccessible RegisterSwlock27FieldSecEnumType = 0x3

	RegisterSwlock27FieldSecShift = 0
	RegisterSwlock27FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock27Type) GetSec() RegisterSwlock27FieldSecEnumType {
	return RegisterSwlock27FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock27FieldSecMask) >> RegisterSwlock27FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock27Type) SetSec(value RegisterSwlock27FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock27FieldSecMask)|(uint32(value)<<RegisterSwlock27FieldSecShift))
}

type RegisterSwlock27FieldNsecEnumType uint8

const (
	RegisterSwlock27FieldNsecEnumRead_write   RegisterSwlock27FieldNsecEnumType = 0x0
	RegisterSwlock27FieldNsecEnumRead_only    RegisterSwlock27FieldNsecEnumType = 0x1
	RegisterSwlock27FieldNsecEnumInaccessible RegisterSwlock27FieldNsecEnumType = 0x3

	RegisterSwlock27FieldNsecShift = 2
	RegisterSwlock27FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock27Type) GetNsec() RegisterSwlock27FieldNsecEnumType {
	return RegisterSwlock27FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock27FieldNsecMask) >> RegisterSwlock27FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock27Type) SetNsec(value RegisterSwlock27FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock27FieldNsecMask)|(uint32(value)<<RegisterSwlock27FieldNsecShift))
}

// RegisterSwlock28Type Software lock register for page 28. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock28Type uint32

func (r *RegisterSwlock28Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock28Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock28Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock28Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock28Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock28FieldSecEnumType uint8

const (
	RegisterSwlock28FieldSecEnumRead_write   RegisterSwlock28FieldSecEnumType = 0x0
	RegisterSwlock28FieldSecEnumRead_only    RegisterSwlock28FieldSecEnumType = 0x1
	RegisterSwlock28FieldSecEnumInaccessible RegisterSwlock28FieldSecEnumType = 0x3

	RegisterSwlock28FieldSecShift = 0
	RegisterSwlock28FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock28Type) GetSec() RegisterSwlock28FieldSecEnumType {
	return RegisterSwlock28FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock28FieldSecMask) >> RegisterSwlock28FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock28Type) SetSec(value RegisterSwlock28FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock28FieldSecMask)|(uint32(value)<<RegisterSwlock28FieldSecShift))
}

type RegisterSwlock28FieldNsecEnumType uint8

const (
	RegisterSwlock28FieldNsecEnumRead_write   RegisterSwlock28FieldNsecEnumType = 0x0
	RegisterSwlock28FieldNsecEnumRead_only    RegisterSwlock28FieldNsecEnumType = 0x1
	RegisterSwlock28FieldNsecEnumInaccessible RegisterSwlock28FieldNsecEnumType = 0x3

	RegisterSwlock28FieldNsecShift = 2
	RegisterSwlock28FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock28Type) GetNsec() RegisterSwlock28FieldNsecEnumType {
	return RegisterSwlock28FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock28FieldNsecMask) >> RegisterSwlock28FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock28Type) SetNsec(value RegisterSwlock28FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock28FieldNsecMask)|(uint32(value)<<RegisterSwlock28FieldNsecShift))
}

// RegisterSwlock29Type Software lock register for page 29. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock29Type uint32

func (r *RegisterSwlock29Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock29Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock29Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock29Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock29Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock29FieldSecEnumType uint8

const (
	RegisterSwlock29FieldSecEnumRead_write   RegisterSwlock29FieldSecEnumType = 0x0
	RegisterSwlock29FieldSecEnumRead_only    RegisterSwlock29FieldSecEnumType = 0x1
	RegisterSwlock29FieldSecEnumInaccessible RegisterSwlock29FieldSecEnumType = 0x3

	RegisterSwlock29FieldSecShift = 0
	RegisterSwlock29FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock29Type) GetSec() RegisterSwlock29FieldSecEnumType {
	return RegisterSwlock29FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock29FieldSecMask) >> RegisterSwlock29FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock29Type) SetSec(value RegisterSwlock29FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock29FieldSecMask)|(uint32(value)<<RegisterSwlock29FieldSecShift))
}

type RegisterSwlock29FieldNsecEnumType uint8

const (
	RegisterSwlock29FieldNsecEnumRead_write   RegisterSwlock29FieldNsecEnumType = 0x0
	RegisterSwlock29FieldNsecEnumRead_only    RegisterSwlock29FieldNsecEnumType = 0x1
	RegisterSwlock29FieldNsecEnumInaccessible RegisterSwlock29FieldNsecEnumType = 0x3

	RegisterSwlock29FieldNsecShift = 2
	RegisterSwlock29FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock29Type) GetNsec() RegisterSwlock29FieldNsecEnumType {
	return RegisterSwlock29FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock29FieldNsecMask) >> RegisterSwlock29FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock29Type) SetNsec(value RegisterSwlock29FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock29FieldNsecMask)|(uint32(value)<<RegisterSwlock29FieldNsecShift))
}

// RegisterSwlock30Type Software lock register for page 30. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock30Type uint32

func (r *RegisterSwlock30Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock30Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock30Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock30Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock30Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock30FieldSecEnumType uint8

const (
	RegisterSwlock30FieldSecEnumRead_write   RegisterSwlock30FieldSecEnumType = 0x0
	RegisterSwlock30FieldSecEnumRead_only    RegisterSwlock30FieldSecEnumType = 0x1
	RegisterSwlock30FieldSecEnumInaccessible RegisterSwlock30FieldSecEnumType = 0x3

	RegisterSwlock30FieldSecShift = 0
	RegisterSwlock30FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock30Type) GetSec() RegisterSwlock30FieldSecEnumType {
	return RegisterSwlock30FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock30FieldSecMask) >> RegisterSwlock30FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock30Type) SetSec(value RegisterSwlock30FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock30FieldSecMask)|(uint32(value)<<RegisterSwlock30FieldSecShift))
}

type RegisterSwlock30FieldNsecEnumType uint8

const (
	RegisterSwlock30FieldNsecEnumRead_write   RegisterSwlock30FieldNsecEnumType = 0x0
	RegisterSwlock30FieldNsecEnumRead_only    RegisterSwlock30FieldNsecEnumType = 0x1
	RegisterSwlock30FieldNsecEnumInaccessible RegisterSwlock30FieldNsecEnumType = 0x3

	RegisterSwlock30FieldNsecShift = 2
	RegisterSwlock30FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock30Type) GetNsec() RegisterSwlock30FieldNsecEnumType {
	return RegisterSwlock30FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock30FieldNsecMask) >> RegisterSwlock30FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock30Type) SetNsec(value RegisterSwlock30FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock30FieldNsecMask)|(uint32(value)<<RegisterSwlock30FieldNsecShift))
}

// RegisterSwlock31Type Software lock register for page 31. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock31Type uint32

func (r *RegisterSwlock31Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock31Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock31Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock31Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock31Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock31FieldSecEnumType uint8

const (
	RegisterSwlock31FieldSecEnumRead_write   RegisterSwlock31FieldSecEnumType = 0x0
	RegisterSwlock31FieldSecEnumRead_only    RegisterSwlock31FieldSecEnumType = 0x1
	RegisterSwlock31FieldSecEnumInaccessible RegisterSwlock31FieldSecEnumType = 0x3

	RegisterSwlock31FieldSecShift = 0
	RegisterSwlock31FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock31Type) GetSec() RegisterSwlock31FieldSecEnumType {
	return RegisterSwlock31FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock31FieldSecMask) >> RegisterSwlock31FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock31Type) SetSec(value RegisterSwlock31FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock31FieldSecMask)|(uint32(value)<<RegisterSwlock31FieldSecShift))
}

type RegisterSwlock31FieldNsecEnumType uint8

const (
	RegisterSwlock31FieldNsecEnumRead_write   RegisterSwlock31FieldNsecEnumType = 0x0
	RegisterSwlock31FieldNsecEnumRead_only    RegisterSwlock31FieldNsecEnumType = 0x1
	RegisterSwlock31FieldNsecEnumInaccessible RegisterSwlock31FieldNsecEnumType = 0x3

	RegisterSwlock31FieldNsecShift = 2
	RegisterSwlock31FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock31Type) GetNsec() RegisterSwlock31FieldNsecEnumType {
	return RegisterSwlock31FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock31FieldNsecMask) >> RegisterSwlock31FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock31Type) SetNsec(value RegisterSwlock31FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock31FieldNsecMask)|(uint32(value)<<RegisterSwlock31FieldNsecShift))
}

// RegisterSwlock32Type Software lock register for page 32. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock32Type uint32

func (r *RegisterSwlock32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock32FieldSecEnumType uint8

const (
	RegisterSwlock32FieldSecEnumRead_write   RegisterSwlock32FieldSecEnumType = 0x0
	RegisterSwlock32FieldSecEnumRead_only    RegisterSwlock32FieldSecEnumType = 0x1
	RegisterSwlock32FieldSecEnumInaccessible RegisterSwlock32FieldSecEnumType = 0x3

	RegisterSwlock32FieldSecShift = 0
	RegisterSwlock32FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock32Type) GetSec() RegisterSwlock32FieldSecEnumType {
	return RegisterSwlock32FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock32FieldSecMask) >> RegisterSwlock32FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock32Type) SetSec(value RegisterSwlock32FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock32FieldSecMask)|(uint32(value)<<RegisterSwlock32FieldSecShift))
}

type RegisterSwlock32FieldNsecEnumType uint8

const (
	RegisterSwlock32FieldNsecEnumRead_write   RegisterSwlock32FieldNsecEnumType = 0x0
	RegisterSwlock32FieldNsecEnumRead_only    RegisterSwlock32FieldNsecEnumType = 0x1
	RegisterSwlock32FieldNsecEnumInaccessible RegisterSwlock32FieldNsecEnumType = 0x3

	RegisterSwlock32FieldNsecShift = 2
	RegisterSwlock32FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock32Type) GetNsec() RegisterSwlock32FieldNsecEnumType {
	return RegisterSwlock32FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock32FieldNsecMask) >> RegisterSwlock32FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock32Type) SetNsec(value RegisterSwlock32FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock32FieldNsecMask)|(uint32(value)<<RegisterSwlock32FieldNsecShift))
}

// RegisterSwlock33Type Software lock register for page 33. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock33Type uint32

func (r *RegisterSwlock33Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock33Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock33Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock33Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock33Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock33FieldSecEnumType uint8

const (
	RegisterSwlock33FieldSecEnumRead_write   RegisterSwlock33FieldSecEnumType = 0x0
	RegisterSwlock33FieldSecEnumRead_only    RegisterSwlock33FieldSecEnumType = 0x1
	RegisterSwlock33FieldSecEnumInaccessible RegisterSwlock33FieldSecEnumType = 0x3

	RegisterSwlock33FieldSecShift = 0
	RegisterSwlock33FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock33Type) GetSec() RegisterSwlock33FieldSecEnumType {
	return RegisterSwlock33FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock33FieldSecMask) >> RegisterSwlock33FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock33Type) SetSec(value RegisterSwlock33FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock33FieldSecMask)|(uint32(value)<<RegisterSwlock33FieldSecShift))
}

type RegisterSwlock33FieldNsecEnumType uint8

const (
	RegisterSwlock33FieldNsecEnumRead_write   RegisterSwlock33FieldNsecEnumType = 0x0
	RegisterSwlock33FieldNsecEnumRead_only    RegisterSwlock33FieldNsecEnumType = 0x1
	RegisterSwlock33FieldNsecEnumInaccessible RegisterSwlock33FieldNsecEnumType = 0x3

	RegisterSwlock33FieldNsecShift = 2
	RegisterSwlock33FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock33Type) GetNsec() RegisterSwlock33FieldNsecEnumType {
	return RegisterSwlock33FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock33FieldNsecMask) >> RegisterSwlock33FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock33Type) SetNsec(value RegisterSwlock33FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock33FieldNsecMask)|(uint32(value)<<RegisterSwlock33FieldNsecShift))
}

// RegisterSwlock34Type Software lock register for page 34. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock34Type uint32

func (r *RegisterSwlock34Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock34Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock34Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock34Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock34Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock34FieldSecEnumType uint8

const (
	RegisterSwlock34FieldSecEnumRead_write   RegisterSwlock34FieldSecEnumType = 0x0
	RegisterSwlock34FieldSecEnumRead_only    RegisterSwlock34FieldSecEnumType = 0x1
	RegisterSwlock34FieldSecEnumInaccessible RegisterSwlock34FieldSecEnumType = 0x3

	RegisterSwlock34FieldSecShift = 0
	RegisterSwlock34FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock34Type) GetSec() RegisterSwlock34FieldSecEnumType {
	return RegisterSwlock34FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock34FieldSecMask) >> RegisterSwlock34FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock34Type) SetSec(value RegisterSwlock34FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock34FieldSecMask)|(uint32(value)<<RegisterSwlock34FieldSecShift))
}

type RegisterSwlock34FieldNsecEnumType uint8

const (
	RegisterSwlock34FieldNsecEnumRead_write   RegisterSwlock34FieldNsecEnumType = 0x0
	RegisterSwlock34FieldNsecEnumRead_only    RegisterSwlock34FieldNsecEnumType = 0x1
	RegisterSwlock34FieldNsecEnumInaccessible RegisterSwlock34FieldNsecEnumType = 0x3

	RegisterSwlock34FieldNsecShift = 2
	RegisterSwlock34FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock34Type) GetNsec() RegisterSwlock34FieldNsecEnumType {
	return RegisterSwlock34FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock34FieldNsecMask) >> RegisterSwlock34FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock34Type) SetNsec(value RegisterSwlock34FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock34FieldNsecMask)|(uint32(value)<<RegisterSwlock34FieldNsecShift))
}

// RegisterSwlock35Type Software lock register for page 35. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock35Type uint32

func (r *RegisterSwlock35Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock35Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock35Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock35Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock35Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock35FieldSecEnumType uint8

const (
	RegisterSwlock35FieldSecEnumRead_write   RegisterSwlock35FieldSecEnumType = 0x0
	RegisterSwlock35FieldSecEnumRead_only    RegisterSwlock35FieldSecEnumType = 0x1
	RegisterSwlock35FieldSecEnumInaccessible RegisterSwlock35FieldSecEnumType = 0x3

	RegisterSwlock35FieldSecShift = 0
	RegisterSwlock35FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock35Type) GetSec() RegisterSwlock35FieldSecEnumType {
	return RegisterSwlock35FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock35FieldSecMask) >> RegisterSwlock35FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock35Type) SetSec(value RegisterSwlock35FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock35FieldSecMask)|(uint32(value)<<RegisterSwlock35FieldSecShift))
}

type RegisterSwlock35FieldNsecEnumType uint8

const (
	RegisterSwlock35FieldNsecEnumRead_write   RegisterSwlock35FieldNsecEnumType = 0x0
	RegisterSwlock35FieldNsecEnumRead_only    RegisterSwlock35FieldNsecEnumType = 0x1
	RegisterSwlock35FieldNsecEnumInaccessible RegisterSwlock35FieldNsecEnumType = 0x3

	RegisterSwlock35FieldNsecShift = 2
	RegisterSwlock35FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock35Type) GetNsec() RegisterSwlock35FieldNsecEnumType {
	return RegisterSwlock35FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock35FieldNsecMask) >> RegisterSwlock35FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock35Type) SetNsec(value RegisterSwlock35FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock35FieldNsecMask)|(uint32(value)<<RegisterSwlock35FieldNsecShift))
}

// RegisterSwlock36Type Software lock register for page 36. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock36Type uint32

func (r *RegisterSwlock36Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock36Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock36Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock36Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock36Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock36FieldSecEnumType uint8

const (
	RegisterSwlock36FieldSecEnumRead_write   RegisterSwlock36FieldSecEnumType = 0x0
	RegisterSwlock36FieldSecEnumRead_only    RegisterSwlock36FieldSecEnumType = 0x1
	RegisterSwlock36FieldSecEnumInaccessible RegisterSwlock36FieldSecEnumType = 0x3

	RegisterSwlock36FieldSecShift = 0
	RegisterSwlock36FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock36Type) GetSec() RegisterSwlock36FieldSecEnumType {
	return RegisterSwlock36FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock36FieldSecMask) >> RegisterSwlock36FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock36Type) SetSec(value RegisterSwlock36FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock36FieldSecMask)|(uint32(value)<<RegisterSwlock36FieldSecShift))
}

type RegisterSwlock36FieldNsecEnumType uint8

const (
	RegisterSwlock36FieldNsecEnumRead_write   RegisterSwlock36FieldNsecEnumType = 0x0
	RegisterSwlock36FieldNsecEnumRead_only    RegisterSwlock36FieldNsecEnumType = 0x1
	RegisterSwlock36FieldNsecEnumInaccessible RegisterSwlock36FieldNsecEnumType = 0x3

	RegisterSwlock36FieldNsecShift = 2
	RegisterSwlock36FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock36Type) GetNsec() RegisterSwlock36FieldNsecEnumType {
	return RegisterSwlock36FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock36FieldNsecMask) >> RegisterSwlock36FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock36Type) SetNsec(value RegisterSwlock36FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock36FieldNsecMask)|(uint32(value)<<RegisterSwlock36FieldNsecShift))
}

// RegisterSwlock37Type Software lock register for page 37. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock37Type uint32

func (r *RegisterSwlock37Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock37Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock37Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock37Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock37Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock37FieldSecEnumType uint8

const (
	RegisterSwlock37FieldSecEnumRead_write   RegisterSwlock37FieldSecEnumType = 0x0
	RegisterSwlock37FieldSecEnumRead_only    RegisterSwlock37FieldSecEnumType = 0x1
	RegisterSwlock37FieldSecEnumInaccessible RegisterSwlock37FieldSecEnumType = 0x3

	RegisterSwlock37FieldSecShift = 0
	RegisterSwlock37FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock37Type) GetSec() RegisterSwlock37FieldSecEnumType {
	return RegisterSwlock37FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock37FieldSecMask) >> RegisterSwlock37FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock37Type) SetSec(value RegisterSwlock37FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock37FieldSecMask)|(uint32(value)<<RegisterSwlock37FieldSecShift))
}

type RegisterSwlock37FieldNsecEnumType uint8

const (
	RegisterSwlock37FieldNsecEnumRead_write   RegisterSwlock37FieldNsecEnumType = 0x0
	RegisterSwlock37FieldNsecEnumRead_only    RegisterSwlock37FieldNsecEnumType = 0x1
	RegisterSwlock37FieldNsecEnumInaccessible RegisterSwlock37FieldNsecEnumType = 0x3

	RegisterSwlock37FieldNsecShift = 2
	RegisterSwlock37FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock37Type) GetNsec() RegisterSwlock37FieldNsecEnumType {
	return RegisterSwlock37FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock37FieldNsecMask) >> RegisterSwlock37FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock37Type) SetNsec(value RegisterSwlock37FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock37FieldNsecMask)|(uint32(value)<<RegisterSwlock37FieldNsecShift))
}

// RegisterSwlock38Type Software lock register for page 38. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock38Type uint32

func (r *RegisterSwlock38Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock38Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock38Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock38Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock38Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock38FieldSecEnumType uint8

const (
	RegisterSwlock38FieldSecEnumRead_write   RegisterSwlock38FieldSecEnumType = 0x0
	RegisterSwlock38FieldSecEnumRead_only    RegisterSwlock38FieldSecEnumType = 0x1
	RegisterSwlock38FieldSecEnumInaccessible RegisterSwlock38FieldSecEnumType = 0x3

	RegisterSwlock38FieldSecShift = 0
	RegisterSwlock38FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock38Type) GetSec() RegisterSwlock38FieldSecEnumType {
	return RegisterSwlock38FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock38FieldSecMask) >> RegisterSwlock38FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock38Type) SetSec(value RegisterSwlock38FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock38FieldSecMask)|(uint32(value)<<RegisterSwlock38FieldSecShift))
}

type RegisterSwlock38FieldNsecEnumType uint8

const (
	RegisterSwlock38FieldNsecEnumRead_write   RegisterSwlock38FieldNsecEnumType = 0x0
	RegisterSwlock38FieldNsecEnumRead_only    RegisterSwlock38FieldNsecEnumType = 0x1
	RegisterSwlock38FieldNsecEnumInaccessible RegisterSwlock38FieldNsecEnumType = 0x3

	RegisterSwlock38FieldNsecShift = 2
	RegisterSwlock38FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock38Type) GetNsec() RegisterSwlock38FieldNsecEnumType {
	return RegisterSwlock38FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock38FieldNsecMask) >> RegisterSwlock38FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock38Type) SetNsec(value RegisterSwlock38FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock38FieldNsecMask)|(uint32(value)<<RegisterSwlock38FieldNsecShift))
}

// RegisterSwlock39Type Software lock register for page 39. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock39Type uint32

func (r *RegisterSwlock39Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock39Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock39Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock39Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock39Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock39FieldSecEnumType uint8

const (
	RegisterSwlock39FieldSecEnumRead_write   RegisterSwlock39FieldSecEnumType = 0x0
	RegisterSwlock39FieldSecEnumRead_only    RegisterSwlock39FieldSecEnumType = 0x1
	RegisterSwlock39FieldSecEnumInaccessible RegisterSwlock39FieldSecEnumType = 0x3

	RegisterSwlock39FieldSecShift = 0
	RegisterSwlock39FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock39Type) GetSec() RegisterSwlock39FieldSecEnumType {
	return RegisterSwlock39FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock39FieldSecMask) >> RegisterSwlock39FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock39Type) SetSec(value RegisterSwlock39FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock39FieldSecMask)|(uint32(value)<<RegisterSwlock39FieldSecShift))
}

type RegisterSwlock39FieldNsecEnumType uint8

const (
	RegisterSwlock39FieldNsecEnumRead_write   RegisterSwlock39FieldNsecEnumType = 0x0
	RegisterSwlock39FieldNsecEnumRead_only    RegisterSwlock39FieldNsecEnumType = 0x1
	RegisterSwlock39FieldNsecEnumInaccessible RegisterSwlock39FieldNsecEnumType = 0x3

	RegisterSwlock39FieldNsecShift = 2
	RegisterSwlock39FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock39Type) GetNsec() RegisterSwlock39FieldNsecEnumType {
	return RegisterSwlock39FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock39FieldNsecMask) >> RegisterSwlock39FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock39Type) SetNsec(value RegisterSwlock39FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock39FieldNsecMask)|(uint32(value)<<RegisterSwlock39FieldNsecShift))
}

// RegisterSwlock40Type Software lock register for page 40. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock40Type uint32

func (r *RegisterSwlock40Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock40Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock40Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock40Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock40Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock40FieldSecEnumType uint8

const (
	RegisterSwlock40FieldSecEnumRead_write   RegisterSwlock40FieldSecEnumType = 0x0
	RegisterSwlock40FieldSecEnumRead_only    RegisterSwlock40FieldSecEnumType = 0x1
	RegisterSwlock40FieldSecEnumInaccessible RegisterSwlock40FieldSecEnumType = 0x3

	RegisterSwlock40FieldSecShift = 0
	RegisterSwlock40FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock40Type) GetSec() RegisterSwlock40FieldSecEnumType {
	return RegisterSwlock40FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock40FieldSecMask) >> RegisterSwlock40FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock40Type) SetSec(value RegisterSwlock40FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock40FieldSecMask)|(uint32(value)<<RegisterSwlock40FieldSecShift))
}

type RegisterSwlock40FieldNsecEnumType uint8

const (
	RegisterSwlock40FieldNsecEnumRead_write   RegisterSwlock40FieldNsecEnumType = 0x0
	RegisterSwlock40FieldNsecEnumRead_only    RegisterSwlock40FieldNsecEnumType = 0x1
	RegisterSwlock40FieldNsecEnumInaccessible RegisterSwlock40FieldNsecEnumType = 0x3

	RegisterSwlock40FieldNsecShift = 2
	RegisterSwlock40FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock40Type) GetNsec() RegisterSwlock40FieldNsecEnumType {
	return RegisterSwlock40FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock40FieldNsecMask) >> RegisterSwlock40FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock40Type) SetNsec(value RegisterSwlock40FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock40FieldNsecMask)|(uint32(value)<<RegisterSwlock40FieldNsecShift))
}

// RegisterSwlock41Type Software lock register for page 41. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock41Type uint32

func (r *RegisterSwlock41Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock41Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock41Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock41Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock41Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock41FieldSecEnumType uint8

const (
	RegisterSwlock41FieldSecEnumRead_write   RegisterSwlock41FieldSecEnumType = 0x0
	RegisterSwlock41FieldSecEnumRead_only    RegisterSwlock41FieldSecEnumType = 0x1
	RegisterSwlock41FieldSecEnumInaccessible RegisterSwlock41FieldSecEnumType = 0x3

	RegisterSwlock41FieldSecShift = 0
	RegisterSwlock41FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock41Type) GetSec() RegisterSwlock41FieldSecEnumType {
	return RegisterSwlock41FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock41FieldSecMask) >> RegisterSwlock41FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock41Type) SetSec(value RegisterSwlock41FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock41FieldSecMask)|(uint32(value)<<RegisterSwlock41FieldSecShift))
}

type RegisterSwlock41FieldNsecEnumType uint8

const (
	RegisterSwlock41FieldNsecEnumRead_write   RegisterSwlock41FieldNsecEnumType = 0x0
	RegisterSwlock41FieldNsecEnumRead_only    RegisterSwlock41FieldNsecEnumType = 0x1
	RegisterSwlock41FieldNsecEnumInaccessible RegisterSwlock41FieldNsecEnumType = 0x3

	RegisterSwlock41FieldNsecShift = 2
	RegisterSwlock41FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock41Type) GetNsec() RegisterSwlock41FieldNsecEnumType {
	return RegisterSwlock41FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock41FieldNsecMask) >> RegisterSwlock41FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock41Type) SetNsec(value RegisterSwlock41FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock41FieldNsecMask)|(uint32(value)<<RegisterSwlock41FieldNsecShift))
}

// RegisterSwlock42Type Software lock register for page 42. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock42Type uint32

func (r *RegisterSwlock42Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock42Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock42Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock42Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock42Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock42FieldSecEnumType uint8

const (
	RegisterSwlock42FieldSecEnumRead_write   RegisterSwlock42FieldSecEnumType = 0x0
	RegisterSwlock42FieldSecEnumRead_only    RegisterSwlock42FieldSecEnumType = 0x1
	RegisterSwlock42FieldSecEnumInaccessible RegisterSwlock42FieldSecEnumType = 0x3

	RegisterSwlock42FieldSecShift = 0
	RegisterSwlock42FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock42Type) GetSec() RegisterSwlock42FieldSecEnumType {
	return RegisterSwlock42FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock42FieldSecMask) >> RegisterSwlock42FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock42Type) SetSec(value RegisterSwlock42FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock42FieldSecMask)|(uint32(value)<<RegisterSwlock42FieldSecShift))
}

type RegisterSwlock42FieldNsecEnumType uint8

const (
	RegisterSwlock42FieldNsecEnumRead_write   RegisterSwlock42FieldNsecEnumType = 0x0
	RegisterSwlock42FieldNsecEnumRead_only    RegisterSwlock42FieldNsecEnumType = 0x1
	RegisterSwlock42FieldNsecEnumInaccessible RegisterSwlock42FieldNsecEnumType = 0x3

	RegisterSwlock42FieldNsecShift = 2
	RegisterSwlock42FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock42Type) GetNsec() RegisterSwlock42FieldNsecEnumType {
	return RegisterSwlock42FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock42FieldNsecMask) >> RegisterSwlock42FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock42Type) SetNsec(value RegisterSwlock42FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock42FieldNsecMask)|(uint32(value)<<RegisterSwlock42FieldNsecShift))
}

// RegisterSwlock43Type Software lock register for page 43. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock43Type uint32

func (r *RegisterSwlock43Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock43Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock43Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock43Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock43Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock43FieldSecEnumType uint8

const (
	RegisterSwlock43FieldSecEnumRead_write   RegisterSwlock43FieldSecEnumType = 0x0
	RegisterSwlock43FieldSecEnumRead_only    RegisterSwlock43FieldSecEnumType = 0x1
	RegisterSwlock43FieldSecEnumInaccessible RegisterSwlock43FieldSecEnumType = 0x3

	RegisterSwlock43FieldSecShift = 0
	RegisterSwlock43FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock43Type) GetSec() RegisterSwlock43FieldSecEnumType {
	return RegisterSwlock43FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock43FieldSecMask) >> RegisterSwlock43FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock43Type) SetSec(value RegisterSwlock43FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock43FieldSecMask)|(uint32(value)<<RegisterSwlock43FieldSecShift))
}

type RegisterSwlock43FieldNsecEnumType uint8

const (
	RegisterSwlock43FieldNsecEnumRead_write   RegisterSwlock43FieldNsecEnumType = 0x0
	RegisterSwlock43FieldNsecEnumRead_only    RegisterSwlock43FieldNsecEnumType = 0x1
	RegisterSwlock43FieldNsecEnumInaccessible RegisterSwlock43FieldNsecEnumType = 0x3

	RegisterSwlock43FieldNsecShift = 2
	RegisterSwlock43FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock43Type) GetNsec() RegisterSwlock43FieldNsecEnumType {
	return RegisterSwlock43FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock43FieldNsecMask) >> RegisterSwlock43FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock43Type) SetNsec(value RegisterSwlock43FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock43FieldNsecMask)|(uint32(value)<<RegisterSwlock43FieldNsecShift))
}

// RegisterSwlock44Type Software lock register for page 44. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock44Type uint32

func (r *RegisterSwlock44Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock44Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock44Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock44Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock44Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock44FieldSecEnumType uint8

const (
	RegisterSwlock44FieldSecEnumRead_write   RegisterSwlock44FieldSecEnumType = 0x0
	RegisterSwlock44FieldSecEnumRead_only    RegisterSwlock44FieldSecEnumType = 0x1
	RegisterSwlock44FieldSecEnumInaccessible RegisterSwlock44FieldSecEnumType = 0x3

	RegisterSwlock44FieldSecShift = 0
	RegisterSwlock44FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock44Type) GetSec() RegisterSwlock44FieldSecEnumType {
	return RegisterSwlock44FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock44FieldSecMask) >> RegisterSwlock44FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock44Type) SetSec(value RegisterSwlock44FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock44FieldSecMask)|(uint32(value)<<RegisterSwlock44FieldSecShift))
}

type RegisterSwlock44FieldNsecEnumType uint8

const (
	RegisterSwlock44FieldNsecEnumRead_write   RegisterSwlock44FieldNsecEnumType = 0x0
	RegisterSwlock44FieldNsecEnumRead_only    RegisterSwlock44FieldNsecEnumType = 0x1
	RegisterSwlock44FieldNsecEnumInaccessible RegisterSwlock44FieldNsecEnumType = 0x3

	RegisterSwlock44FieldNsecShift = 2
	RegisterSwlock44FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock44Type) GetNsec() RegisterSwlock44FieldNsecEnumType {
	return RegisterSwlock44FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock44FieldNsecMask) >> RegisterSwlock44FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock44Type) SetNsec(value RegisterSwlock44FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock44FieldNsecMask)|(uint32(value)<<RegisterSwlock44FieldNsecShift))
}

// RegisterSwlock45Type Software lock register for page 45. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock45Type uint32

func (r *RegisterSwlock45Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock45Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock45Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock45Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock45Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock45FieldSecEnumType uint8

const (
	RegisterSwlock45FieldSecEnumRead_write   RegisterSwlock45FieldSecEnumType = 0x0
	RegisterSwlock45FieldSecEnumRead_only    RegisterSwlock45FieldSecEnumType = 0x1
	RegisterSwlock45FieldSecEnumInaccessible RegisterSwlock45FieldSecEnumType = 0x3

	RegisterSwlock45FieldSecShift = 0
	RegisterSwlock45FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock45Type) GetSec() RegisterSwlock45FieldSecEnumType {
	return RegisterSwlock45FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock45FieldSecMask) >> RegisterSwlock45FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock45Type) SetSec(value RegisterSwlock45FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock45FieldSecMask)|(uint32(value)<<RegisterSwlock45FieldSecShift))
}

type RegisterSwlock45FieldNsecEnumType uint8

const (
	RegisterSwlock45FieldNsecEnumRead_write   RegisterSwlock45FieldNsecEnumType = 0x0
	RegisterSwlock45FieldNsecEnumRead_only    RegisterSwlock45FieldNsecEnumType = 0x1
	RegisterSwlock45FieldNsecEnumInaccessible RegisterSwlock45FieldNsecEnumType = 0x3

	RegisterSwlock45FieldNsecShift = 2
	RegisterSwlock45FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock45Type) GetNsec() RegisterSwlock45FieldNsecEnumType {
	return RegisterSwlock45FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock45FieldNsecMask) >> RegisterSwlock45FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock45Type) SetNsec(value RegisterSwlock45FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock45FieldNsecMask)|(uint32(value)<<RegisterSwlock45FieldNsecShift))
}

// RegisterSwlock46Type Software lock register for page 46. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock46Type uint32

func (r *RegisterSwlock46Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock46Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock46Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock46Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock46Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock46FieldSecEnumType uint8

const (
	RegisterSwlock46FieldSecEnumRead_write   RegisterSwlock46FieldSecEnumType = 0x0
	RegisterSwlock46FieldSecEnumRead_only    RegisterSwlock46FieldSecEnumType = 0x1
	RegisterSwlock46FieldSecEnumInaccessible RegisterSwlock46FieldSecEnumType = 0x3

	RegisterSwlock46FieldSecShift = 0
	RegisterSwlock46FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock46Type) GetSec() RegisterSwlock46FieldSecEnumType {
	return RegisterSwlock46FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock46FieldSecMask) >> RegisterSwlock46FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock46Type) SetSec(value RegisterSwlock46FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock46FieldSecMask)|(uint32(value)<<RegisterSwlock46FieldSecShift))
}

type RegisterSwlock46FieldNsecEnumType uint8

const (
	RegisterSwlock46FieldNsecEnumRead_write   RegisterSwlock46FieldNsecEnumType = 0x0
	RegisterSwlock46FieldNsecEnumRead_only    RegisterSwlock46FieldNsecEnumType = 0x1
	RegisterSwlock46FieldNsecEnumInaccessible RegisterSwlock46FieldNsecEnumType = 0x3

	RegisterSwlock46FieldNsecShift = 2
	RegisterSwlock46FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock46Type) GetNsec() RegisterSwlock46FieldNsecEnumType {
	return RegisterSwlock46FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock46FieldNsecMask) >> RegisterSwlock46FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock46Type) SetNsec(value RegisterSwlock46FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock46FieldNsecMask)|(uint32(value)<<RegisterSwlock46FieldNsecShift))
}

// RegisterSwlock47Type Software lock register for page 47. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock47Type uint32

func (r *RegisterSwlock47Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock47Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock47Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock47Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock47Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock47FieldSecEnumType uint8

const (
	RegisterSwlock47FieldSecEnumRead_write   RegisterSwlock47FieldSecEnumType = 0x0
	RegisterSwlock47FieldSecEnumRead_only    RegisterSwlock47FieldSecEnumType = 0x1
	RegisterSwlock47FieldSecEnumInaccessible RegisterSwlock47FieldSecEnumType = 0x3

	RegisterSwlock47FieldSecShift = 0
	RegisterSwlock47FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock47Type) GetSec() RegisterSwlock47FieldSecEnumType {
	return RegisterSwlock47FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock47FieldSecMask) >> RegisterSwlock47FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock47Type) SetSec(value RegisterSwlock47FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock47FieldSecMask)|(uint32(value)<<RegisterSwlock47FieldSecShift))
}

type RegisterSwlock47FieldNsecEnumType uint8

const (
	RegisterSwlock47FieldNsecEnumRead_write   RegisterSwlock47FieldNsecEnumType = 0x0
	RegisterSwlock47FieldNsecEnumRead_only    RegisterSwlock47FieldNsecEnumType = 0x1
	RegisterSwlock47FieldNsecEnumInaccessible RegisterSwlock47FieldNsecEnumType = 0x3

	RegisterSwlock47FieldNsecShift = 2
	RegisterSwlock47FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock47Type) GetNsec() RegisterSwlock47FieldNsecEnumType {
	return RegisterSwlock47FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock47FieldNsecMask) >> RegisterSwlock47FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock47Type) SetNsec(value RegisterSwlock47FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock47FieldNsecMask)|(uint32(value)<<RegisterSwlock47FieldNsecShift))
}

// RegisterSwlock48Type Software lock register for page 48. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock48Type uint32

func (r *RegisterSwlock48Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock48Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock48Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock48Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock48Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock48FieldSecEnumType uint8

const (
	RegisterSwlock48FieldSecEnumRead_write   RegisterSwlock48FieldSecEnumType = 0x0
	RegisterSwlock48FieldSecEnumRead_only    RegisterSwlock48FieldSecEnumType = 0x1
	RegisterSwlock48FieldSecEnumInaccessible RegisterSwlock48FieldSecEnumType = 0x3

	RegisterSwlock48FieldSecShift = 0
	RegisterSwlock48FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock48Type) GetSec() RegisterSwlock48FieldSecEnumType {
	return RegisterSwlock48FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock48FieldSecMask) >> RegisterSwlock48FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock48Type) SetSec(value RegisterSwlock48FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock48FieldSecMask)|(uint32(value)<<RegisterSwlock48FieldSecShift))
}

type RegisterSwlock48FieldNsecEnumType uint8

const (
	RegisterSwlock48FieldNsecEnumRead_write   RegisterSwlock48FieldNsecEnumType = 0x0
	RegisterSwlock48FieldNsecEnumRead_only    RegisterSwlock48FieldNsecEnumType = 0x1
	RegisterSwlock48FieldNsecEnumInaccessible RegisterSwlock48FieldNsecEnumType = 0x3

	RegisterSwlock48FieldNsecShift = 2
	RegisterSwlock48FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock48Type) GetNsec() RegisterSwlock48FieldNsecEnumType {
	return RegisterSwlock48FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock48FieldNsecMask) >> RegisterSwlock48FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock48Type) SetNsec(value RegisterSwlock48FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock48FieldNsecMask)|(uint32(value)<<RegisterSwlock48FieldNsecShift))
}

// RegisterSwlock49Type Software lock register for page 49. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock49Type uint32

func (r *RegisterSwlock49Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock49Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock49Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock49Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock49Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock49FieldSecEnumType uint8

const (
	RegisterSwlock49FieldSecEnumRead_write   RegisterSwlock49FieldSecEnumType = 0x0
	RegisterSwlock49FieldSecEnumRead_only    RegisterSwlock49FieldSecEnumType = 0x1
	RegisterSwlock49FieldSecEnumInaccessible RegisterSwlock49FieldSecEnumType = 0x3

	RegisterSwlock49FieldSecShift = 0
	RegisterSwlock49FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock49Type) GetSec() RegisterSwlock49FieldSecEnumType {
	return RegisterSwlock49FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock49FieldSecMask) >> RegisterSwlock49FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock49Type) SetSec(value RegisterSwlock49FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock49FieldSecMask)|(uint32(value)<<RegisterSwlock49FieldSecShift))
}

type RegisterSwlock49FieldNsecEnumType uint8

const (
	RegisterSwlock49FieldNsecEnumRead_write   RegisterSwlock49FieldNsecEnumType = 0x0
	RegisterSwlock49FieldNsecEnumRead_only    RegisterSwlock49FieldNsecEnumType = 0x1
	RegisterSwlock49FieldNsecEnumInaccessible RegisterSwlock49FieldNsecEnumType = 0x3

	RegisterSwlock49FieldNsecShift = 2
	RegisterSwlock49FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock49Type) GetNsec() RegisterSwlock49FieldNsecEnumType {
	return RegisterSwlock49FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock49FieldNsecMask) >> RegisterSwlock49FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock49Type) SetNsec(value RegisterSwlock49FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock49FieldNsecMask)|(uint32(value)<<RegisterSwlock49FieldNsecShift))
}

// RegisterSwlock50Type Software lock register for page 50. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock50Type uint32

func (r *RegisterSwlock50Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock50Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock50Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock50Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock50Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock50FieldSecEnumType uint8

const (
	RegisterSwlock50FieldSecEnumRead_write   RegisterSwlock50FieldSecEnumType = 0x0
	RegisterSwlock50FieldSecEnumRead_only    RegisterSwlock50FieldSecEnumType = 0x1
	RegisterSwlock50FieldSecEnumInaccessible RegisterSwlock50FieldSecEnumType = 0x3

	RegisterSwlock50FieldSecShift = 0
	RegisterSwlock50FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock50Type) GetSec() RegisterSwlock50FieldSecEnumType {
	return RegisterSwlock50FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock50FieldSecMask) >> RegisterSwlock50FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock50Type) SetSec(value RegisterSwlock50FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock50FieldSecMask)|(uint32(value)<<RegisterSwlock50FieldSecShift))
}

type RegisterSwlock50FieldNsecEnumType uint8

const (
	RegisterSwlock50FieldNsecEnumRead_write   RegisterSwlock50FieldNsecEnumType = 0x0
	RegisterSwlock50FieldNsecEnumRead_only    RegisterSwlock50FieldNsecEnumType = 0x1
	RegisterSwlock50FieldNsecEnumInaccessible RegisterSwlock50FieldNsecEnumType = 0x3

	RegisterSwlock50FieldNsecShift = 2
	RegisterSwlock50FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock50Type) GetNsec() RegisterSwlock50FieldNsecEnumType {
	return RegisterSwlock50FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock50FieldNsecMask) >> RegisterSwlock50FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock50Type) SetNsec(value RegisterSwlock50FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock50FieldNsecMask)|(uint32(value)<<RegisterSwlock50FieldNsecShift))
}

// RegisterSwlock51Type Software lock register for page 51. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock51Type uint32

func (r *RegisterSwlock51Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock51Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock51Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock51Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock51Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock51FieldSecEnumType uint8

const (
	RegisterSwlock51FieldSecEnumRead_write   RegisterSwlock51FieldSecEnumType = 0x0
	RegisterSwlock51FieldSecEnumRead_only    RegisterSwlock51FieldSecEnumType = 0x1
	RegisterSwlock51FieldSecEnumInaccessible RegisterSwlock51FieldSecEnumType = 0x3

	RegisterSwlock51FieldSecShift = 0
	RegisterSwlock51FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock51Type) GetSec() RegisterSwlock51FieldSecEnumType {
	return RegisterSwlock51FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock51FieldSecMask) >> RegisterSwlock51FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock51Type) SetSec(value RegisterSwlock51FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock51FieldSecMask)|(uint32(value)<<RegisterSwlock51FieldSecShift))
}

type RegisterSwlock51FieldNsecEnumType uint8

const (
	RegisterSwlock51FieldNsecEnumRead_write   RegisterSwlock51FieldNsecEnumType = 0x0
	RegisterSwlock51FieldNsecEnumRead_only    RegisterSwlock51FieldNsecEnumType = 0x1
	RegisterSwlock51FieldNsecEnumInaccessible RegisterSwlock51FieldNsecEnumType = 0x3

	RegisterSwlock51FieldNsecShift = 2
	RegisterSwlock51FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock51Type) GetNsec() RegisterSwlock51FieldNsecEnumType {
	return RegisterSwlock51FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock51FieldNsecMask) >> RegisterSwlock51FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock51Type) SetNsec(value RegisterSwlock51FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock51FieldNsecMask)|(uint32(value)<<RegisterSwlock51FieldNsecShift))
}

// RegisterSwlock52Type Software lock register for page 52. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock52Type uint32

func (r *RegisterSwlock52Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock52Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock52Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock52Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock52Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock52FieldSecEnumType uint8

const (
	RegisterSwlock52FieldSecEnumRead_write   RegisterSwlock52FieldSecEnumType = 0x0
	RegisterSwlock52FieldSecEnumRead_only    RegisterSwlock52FieldSecEnumType = 0x1
	RegisterSwlock52FieldSecEnumInaccessible RegisterSwlock52FieldSecEnumType = 0x3

	RegisterSwlock52FieldSecShift = 0
	RegisterSwlock52FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock52Type) GetSec() RegisterSwlock52FieldSecEnumType {
	return RegisterSwlock52FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock52FieldSecMask) >> RegisterSwlock52FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock52Type) SetSec(value RegisterSwlock52FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock52FieldSecMask)|(uint32(value)<<RegisterSwlock52FieldSecShift))
}

type RegisterSwlock52FieldNsecEnumType uint8

const (
	RegisterSwlock52FieldNsecEnumRead_write   RegisterSwlock52FieldNsecEnumType = 0x0
	RegisterSwlock52FieldNsecEnumRead_only    RegisterSwlock52FieldNsecEnumType = 0x1
	RegisterSwlock52FieldNsecEnumInaccessible RegisterSwlock52FieldNsecEnumType = 0x3

	RegisterSwlock52FieldNsecShift = 2
	RegisterSwlock52FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock52Type) GetNsec() RegisterSwlock52FieldNsecEnumType {
	return RegisterSwlock52FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock52FieldNsecMask) >> RegisterSwlock52FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock52Type) SetNsec(value RegisterSwlock52FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock52FieldNsecMask)|(uint32(value)<<RegisterSwlock52FieldNsecShift))
}

// RegisterSwlock53Type Software lock register for page 53. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock53Type uint32

func (r *RegisterSwlock53Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock53Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock53Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock53Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock53Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock53FieldSecEnumType uint8

const (
	RegisterSwlock53FieldSecEnumRead_write   RegisterSwlock53FieldSecEnumType = 0x0
	RegisterSwlock53FieldSecEnumRead_only    RegisterSwlock53FieldSecEnumType = 0x1
	RegisterSwlock53FieldSecEnumInaccessible RegisterSwlock53FieldSecEnumType = 0x3

	RegisterSwlock53FieldSecShift = 0
	RegisterSwlock53FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock53Type) GetSec() RegisterSwlock53FieldSecEnumType {
	return RegisterSwlock53FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock53FieldSecMask) >> RegisterSwlock53FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock53Type) SetSec(value RegisterSwlock53FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock53FieldSecMask)|(uint32(value)<<RegisterSwlock53FieldSecShift))
}

type RegisterSwlock53FieldNsecEnumType uint8

const (
	RegisterSwlock53FieldNsecEnumRead_write   RegisterSwlock53FieldNsecEnumType = 0x0
	RegisterSwlock53FieldNsecEnumRead_only    RegisterSwlock53FieldNsecEnumType = 0x1
	RegisterSwlock53FieldNsecEnumInaccessible RegisterSwlock53FieldNsecEnumType = 0x3

	RegisterSwlock53FieldNsecShift = 2
	RegisterSwlock53FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock53Type) GetNsec() RegisterSwlock53FieldNsecEnumType {
	return RegisterSwlock53FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock53FieldNsecMask) >> RegisterSwlock53FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock53Type) SetNsec(value RegisterSwlock53FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock53FieldNsecMask)|(uint32(value)<<RegisterSwlock53FieldNsecShift))
}

// RegisterSwlock54Type Software lock register for page 54. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock54Type uint32

func (r *RegisterSwlock54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock54FieldSecEnumType uint8

const (
	RegisterSwlock54FieldSecEnumRead_write   RegisterSwlock54FieldSecEnumType = 0x0
	RegisterSwlock54FieldSecEnumRead_only    RegisterSwlock54FieldSecEnumType = 0x1
	RegisterSwlock54FieldSecEnumInaccessible RegisterSwlock54FieldSecEnumType = 0x3

	RegisterSwlock54FieldSecShift = 0
	RegisterSwlock54FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock54Type) GetSec() RegisterSwlock54FieldSecEnumType {
	return RegisterSwlock54FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock54FieldSecMask) >> RegisterSwlock54FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock54Type) SetSec(value RegisterSwlock54FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock54FieldSecMask)|(uint32(value)<<RegisterSwlock54FieldSecShift))
}

type RegisterSwlock54FieldNsecEnumType uint8

const (
	RegisterSwlock54FieldNsecEnumRead_write   RegisterSwlock54FieldNsecEnumType = 0x0
	RegisterSwlock54FieldNsecEnumRead_only    RegisterSwlock54FieldNsecEnumType = 0x1
	RegisterSwlock54FieldNsecEnumInaccessible RegisterSwlock54FieldNsecEnumType = 0x3

	RegisterSwlock54FieldNsecShift = 2
	RegisterSwlock54FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock54Type) GetNsec() RegisterSwlock54FieldNsecEnumType {
	return RegisterSwlock54FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock54FieldNsecMask) >> RegisterSwlock54FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock54Type) SetNsec(value RegisterSwlock54FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock54FieldNsecMask)|(uint32(value)<<RegisterSwlock54FieldNsecShift))
}

// RegisterSwlock55Type Software lock register for page 55. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock55Type uint32

func (r *RegisterSwlock55Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock55Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock55Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock55Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock55Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock55FieldSecEnumType uint8

const (
	RegisterSwlock55FieldSecEnumRead_write   RegisterSwlock55FieldSecEnumType = 0x0
	RegisterSwlock55FieldSecEnumRead_only    RegisterSwlock55FieldSecEnumType = 0x1
	RegisterSwlock55FieldSecEnumInaccessible RegisterSwlock55FieldSecEnumType = 0x3

	RegisterSwlock55FieldSecShift = 0
	RegisterSwlock55FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock55Type) GetSec() RegisterSwlock55FieldSecEnumType {
	return RegisterSwlock55FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock55FieldSecMask) >> RegisterSwlock55FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock55Type) SetSec(value RegisterSwlock55FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock55FieldSecMask)|(uint32(value)<<RegisterSwlock55FieldSecShift))
}

type RegisterSwlock55FieldNsecEnumType uint8

const (
	RegisterSwlock55FieldNsecEnumRead_write   RegisterSwlock55FieldNsecEnumType = 0x0
	RegisterSwlock55FieldNsecEnumRead_only    RegisterSwlock55FieldNsecEnumType = 0x1
	RegisterSwlock55FieldNsecEnumInaccessible RegisterSwlock55FieldNsecEnumType = 0x3

	RegisterSwlock55FieldNsecShift = 2
	RegisterSwlock55FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock55Type) GetNsec() RegisterSwlock55FieldNsecEnumType {
	return RegisterSwlock55FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock55FieldNsecMask) >> RegisterSwlock55FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock55Type) SetNsec(value RegisterSwlock55FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock55FieldNsecMask)|(uint32(value)<<RegisterSwlock55FieldNsecShift))
}

// RegisterSwlock56Type Software lock register for page 56. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock56Type uint32

func (r *RegisterSwlock56Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock56Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock56Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock56Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock56Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock56FieldSecEnumType uint8

const (
	RegisterSwlock56FieldSecEnumRead_write   RegisterSwlock56FieldSecEnumType = 0x0
	RegisterSwlock56FieldSecEnumRead_only    RegisterSwlock56FieldSecEnumType = 0x1
	RegisterSwlock56FieldSecEnumInaccessible RegisterSwlock56FieldSecEnumType = 0x3

	RegisterSwlock56FieldSecShift = 0
	RegisterSwlock56FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock56Type) GetSec() RegisterSwlock56FieldSecEnumType {
	return RegisterSwlock56FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock56FieldSecMask) >> RegisterSwlock56FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock56Type) SetSec(value RegisterSwlock56FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock56FieldSecMask)|(uint32(value)<<RegisterSwlock56FieldSecShift))
}

type RegisterSwlock56FieldNsecEnumType uint8

const (
	RegisterSwlock56FieldNsecEnumRead_write   RegisterSwlock56FieldNsecEnumType = 0x0
	RegisterSwlock56FieldNsecEnumRead_only    RegisterSwlock56FieldNsecEnumType = 0x1
	RegisterSwlock56FieldNsecEnumInaccessible RegisterSwlock56FieldNsecEnumType = 0x3

	RegisterSwlock56FieldNsecShift = 2
	RegisterSwlock56FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock56Type) GetNsec() RegisterSwlock56FieldNsecEnumType {
	return RegisterSwlock56FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock56FieldNsecMask) >> RegisterSwlock56FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock56Type) SetNsec(value RegisterSwlock56FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock56FieldNsecMask)|(uint32(value)<<RegisterSwlock56FieldNsecShift))
}

// RegisterSwlock57Type Software lock register for page 57. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock57Type uint32

func (r *RegisterSwlock57Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock57Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock57Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock57Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock57Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock57FieldSecEnumType uint8

const (
	RegisterSwlock57FieldSecEnumRead_write   RegisterSwlock57FieldSecEnumType = 0x0
	RegisterSwlock57FieldSecEnumRead_only    RegisterSwlock57FieldSecEnumType = 0x1
	RegisterSwlock57FieldSecEnumInaccessible RegisterSwlock57FieldSecEnumType = 0x3

	RegisterSwlock57FieldSecShift = 0
	RegisterSwlock57FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock57Type) GetSec() RegisterSwlock57FieldSecEnumType {
	return RegisterSwlock57FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock57FieldSecMask) >> RegisterSwlock57FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock57Type) SetSec(value RegisterSwlock57FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock57FieldSecMask)|(uint32(value)<<RegisterSwlock57FieldSecShift))
}

type RegisterSwlock57FieldNsecEnumType uint8

const (
	RegisterSwlock57FieldNsecEnumRead_write   RegisterSwlock57FieldNsecEnumType = 0x0
	RegisterSwlock57FieldNsecEnumRead_only    RegisterSwlock57FieldNsecEnumType = 0x1
	RegisterSwlock57FieldNsecEnumInaccessible RegisterSwlock57FieldNsecEnumType = 0x3

	RegisterSwlock57FieldNsecShift = 2
	RegisterSwlock57FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock57Type) GetNsec() RegisterSwlock57FieldNsecEnumType {
	return RegisterSwlock57FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock57FieldNsecMask) >> RegisterSwlock57FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock57Type) SetNsec(value RegisterSwlock57FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock57FieldNsecMask)|(uint32(value)<<RegisterSwlock57FieldNsecShift))
}

// RegisterSwlock58Type Software lock register for page 58. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock58Type uint32

func (r *RegisterSwlock58Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock58Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock58Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock58Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock58Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock58FieldSecEnumType uint8

const (
	RegisterSwlock58FieldSecEnumRead_write   RegisterSwlock58FieldSecEnumType = 0x0
	RegisterSwlock58FieldSecEnumRead_only    RegisterSwlock58FieldSecEnumType = 0x1
	RegisterSwlock58FieldSecEnumInaccessible RegisterSwlock58FieldSecEnumType = 0x3

	RegisterSwlock58FieldSecShift = 0
	RegisterSwlock58FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock58Type) GetSec() RegisterSwlock58FieldSecEnumType {
	return RegisterSwlock58FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock58FieldSecMask) >> RegisterSwlock58FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock58Type) SetSec(value RegisterSwlock58FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock58FieldSecMask)|(uint32(value)<<RegisterSwlock58FieldSecShift))
}

type RegisterSwlock58FieldNsecEnumType uint8

const (
	RegisterSwlock58FieldNsecEnumRead_write   RegisterSwlock58FieldNsecEnumType = 0x0
	RegisterSwlock58FieldNsecEnumRead_only    RegisterSwlock58FieldNsecEnumType = 0x1
	RegisterSwlock58FieldNsecEnumInaccessible RegisterSwlock58FieldNsecEnumType = 0x3

	RegisterSwlock58FieldNsecShift = 2
	RegisterSwlock58FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock58Type) GetNsec() RegisterSwlock58FieldNsecEnumType {
	return RegisterSwlock58FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock58FieldNsecMask) >> RegisterSwlock58FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock58Type) SetNsec(value RegisterSwlock58FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock58FieldNsecMask)|(uint32(value)<<RegisterSwlock58FieldNsecShift))
}

// RegisterSwlock59Type Software lock register for page 59. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock59Type uint32

func (r *RegisterSwlock59Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock59Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock59Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock59Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock59Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock59FieldSecEnumType uint8

const (
	RegisterSwlock59FieldSecEnumRead_write   RegisterSwlock59FieldSecEnumType = 0x0
	RegisterSwlock59FieldSecEnumRead_only    RegisterSwlock59FieldSecEnumType = 0x1
	RegisterSwlock59FieldSecEnumInaccessible RegisterSwlock59FieldSecEnumType = 0x3

	RegisterSwlock59FieldSecShift = 0
	RegisterSwlock59FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock59Type) GetSec() RegisterSwlock59FieldSecEnumType {
	return RegisterSwlock59FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock59FieldSecMask) >> RegisterSwlock59FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock59Type) SetSec(value RegisterSwlock59FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock59FieldSecMask)|(uint32(value)<<RegisterSwlock59FieldSecShift))
}

type RegisterSwlock59FieldNsecEnumType uint8

const (
	RegisterSwlock59FieldNsecEnumRead_write   RegisterSwlock59FieldNsecEnumType = 0x0
	RegisterSwlock59FieldNsecEnumRead_only    RegisterSwlock59FieldNsecEnumType = 0x1
	RegisterSwlock59FieldNsecEnumInaccessible RegisterSwlock59FieldNsecEnumType = 0x3

	RegisterSwlock59FieldNsecShift = 2
	RegisterSwlock59FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock59Type) GetNsec() RegisterSwlock59FieldNsecEnumType {
	return RegisterSwlock59FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock59FieldNsecMask) >> RegisterSwlock59FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock59Type) SetNsec(value RegisterSwlock59FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock59FieldNsecMask)|(uint32(value)<<RegisterSwlock59FieldNsecShift))
}

// RegisterSwlock60Type Software lock register for page 60. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock60Type uint32

func (r *RegisterSwlock60Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock60Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock60Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock60Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock60Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock60FieldSecEnumType uint8

const (
	RegisterSwlock60FieldSecEnumRead_write   RegisterSwlock60FieldSecEnumType = 0x0
	RegisterSwlock60FieldSecEnumRead_only    RegisterSwlock60FieldSecEnumType = 0x1
	RegisterSwlock60FieldSecEnumInaccessible RegisterSwlock60FieldSecEnumType = 0x3

	RegisterSwlock60FieldSecShift = 0
	RegisterSwlock60FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock60Type) GetSec() RegisterSwlock60FieldSecEnumType {
	return RegisterSwlock60FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock60FieldSecMask) >> RegisterSwlock60FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock60Type) SetSec(value RegisterSwlock60FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock60FieldSecMask)|(uint32(value)<<RegisterSwlock60FieldSecShift))
}

type RegisterSwlock60FieldNsecEnumType uint8

const (
	RegisterSwlock60FieldNsecEnumRead_write   RegisterSwlock60FieldNsecEnumType = 0x0
	RegisterSwlock60FieldNsecEnumRead_only    RegisterSwlock60FieldNsecEnumType = 0x1
	RegisterSwlock60FieldNsecEnumInaccessible RegisterSwlock60FieldNsecEnumType = 0x3

	RegisterSwlock60FieldNsecShift = 2
	RegisterSwlock60FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock60Type) GetNsec() RegisterSwlock60FieldNsecEnumType {
	return RegisterSwlock60FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock60FieldNsecMask) >> RegisterSwlock60FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock60Type) SetNsec(value RegisterSwlock60FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock60FieldNsecMask)|(uint32(value)<<RegisterSwlock60FieldNsecShift))
}

// RegisterSwlock61Type Software lock register for page 61. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock61Type uint32

func (r *RegisterSwlock61Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock61Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock61Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock61Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock61Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock61FieldSecEnumType uint8

const (
	RegisterSwlock61FieldSecEnumRead_write   RegisterSwlock61FieldSecEnumType = 0x0
	RegisterSwlock61FieldSecEnumRead_only    RegisterSwlock61FieldSecEnumType = 0x1
	RegisterSwlock61FieldSecEnumInaccessible RegisterSwlock61FieldSecEnumType = 0x3

	RegisterSwlock61FieldSecShift = 0
	RegisterSwlock61FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock61Type) GetSec() RegisterSwlock61FieldSecEnumType {
	return RegisterSwlock61FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock61FieldSecMask) >> RegisterSwlock61FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock61Type) SetSec(value RegisterSwlock61FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock61FieldSecMask)|(uint32(value)<<RegisterSwlock61FieldSecShift))
}

type RegisterSwlock61FieldNsecEnumType uint8

const (
	RegisterSwlock61FieldNsecEnumRead_write   RegisterSwlock61FieldNsecEnumType = 0x0
	RegisterSwlock61FieldNsecEnumRead_only    RegisterSwlock61FieldNsecEnumType = 0x1
	RegisterSwlock61FieldNsecEnumInaccessible RegisterSwlock61FieldNsecEnumType = 0x3

	RegisterSwlock61FieldNsecShift = 2
	RegisterSwlock61FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock61Type) GetNsec() RegisterSwlock61FieldNsecEnumType {
	return RegisterSwlock61FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock61FieldNsecMask) >> RegisterSwlock61FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock61Type) SetNsec(value RegisterSwlock61FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock61FieldNsecMask)|(uint32(value)<<RegisterSwlock61FieldNsecShift))
}

// RegisterSwlock62Type Software lock register for page 62. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock62Type uint32

func (r *RegisterSwlock62Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock62Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock62Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock62Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock62Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock62FieldSecEnumType uint8

const (
	RegisterSwlock62FieldSecEnumRead_write   RegisterSwlock62FieldSecEnumType = 0x0
	RegisterSwlock62FieldSecEnumRead_only    RegisterSwlock62FieldSecEnumType = 0x1
	RegisterSwlock62FieldSecEnumInaccessible RegisterSwlock62FieldSecEnumType = 0x3

	RegisterSwlock62FieldSecShift = 0
	RegisterSwlock62FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock62Type) GetSec() RegisterSwlock62FieldSecEnumType {
	return RegisterSwlock62FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock62FieldSecMask) >> RegisterSwlock62FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock62Type) SetSec(value RegisterSwlock62FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock62FieldSecMask)|(uint32(value)<<RegisterSwlock62FieldSecShift))
}

type RegisterSwlock62FieldNsecEnumType uint8

const (
	RegisterSwlock62FieldNsecEnumRead_write   RegisterSwlock62FieldNsecEnumType = 0x0
	RegisterSwlock62FieldNsecEnumRead_only    RegisterSwlock62FieldNsecEnumType = 0x1
	RegisterSwlock62FieldNsecEnumInaccessible RegisterSwlock62FieldNsecEnumType = 0x3

	RegisterSwlock62FieldNsecShift = 2
	RegisterSwlock62FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock62Type) GetNsec() RegisterSwlock62FieldNsecEnumType {
	return RegisterSwlock62FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock62FieldNsecMask) >> RegisterSwlock62FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock62Type) SetNsec(value RegisterSwlock62FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock62FieldNsecMask)|(uint32(value)<<RegisterSwlock62FieldNsecShift))
}

// RegisterSwlock63Type Software lock register for page 63. Locks are initialised from the OTP lock pages at reset. This register can be written to further advance the lock state of each page (until next reset), and read to check the current lock state of a page.
type RegisterSwlock63Type uint32

func (r *RegisterSwlock63Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSwlock63Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSwlock63Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSwlock63Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSwlock63Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSwlock63FieldSecEnumType uint8

const (
	RegisterSwlock63FieldSecEnumRead_write   RegisterSwlock63FieldSecEnumType = 0x0
	RegisterSwlock63FieldSecEnumRead_only    RegisterSwlock63FieldSecEnumType = 0x1
	RegisterSwlock63FieldSecEnumInaccessible RegisterSwlock63FieldSecEnumType = 0x3

	RegisterSwlock63FieldSecShift = 0
	RegisterSwlock63FieldSecMask  = 0x3
)

// GetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock63Type) GetSec() RegisterSwlock63FieldSecEnumType {
	return RegisterSwlock63FieldSecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock63FieldSecMask) >> RegisterSwlock63FieldSecShift)
}

// SetSec Secure lock status. Writes are OR'd with the current value. This field is read-only to Non-secure code.
func (r *RegisterSwlock63Type) SetSec(value RegisterSwlock63FieldSecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock63FieldSecMask)|(uint32(value)<<RegisterSwlock63FieldSecShift))
}

type RegisterSwlock63FieldNsecEnumType uint8

const (
	RegisterSwlock63FieldNsecEnumRead_write   RegisterSwlock63FieldNsecEnumType = 0x0
	RegisterSwlock63FieldNsecEnumRead_only    RegisterSwlock63FieldNsecEnumType = 0x1
	RegisterSwlock63FieldNsecEnumInaccessible RegisterSwlock63FieldNsecEnumType = 0x3

	RegisterSwlock63FieldNsecShift = 2
	RegisterSwlock63FieldNsecMask  = 0xc
)

// GetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock63Type) GetNsec() RegisterSwlock63FieldNsecEnumType {
	return RegisterSwlock63FieldNsecEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSwlock63FieldNsecMask) >> RegisterSwlock63FieldNsecShift)
}

// SetNsec Non-secure lock status. Writes are OR'd with the current value.
func (r *RegisterSwlock63Type) SetNsec(value RegisterSwlock63FieldNsecEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSwlock63FieldNsecMask)|(uint32(value)<<RegisterSwlock63FieldNsecShift))
}

// RegisterSbpiinstrType Dispatch instructions to the SBPI interface, used for programming the OTP fuses.
type RegisterSbpiinstrType uint32

func (r *RegisterSbpiinstrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSbpiinstrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSbpiinstrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3fffffff)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSbpiinstrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3fffffff)&^mask)
}

func (r *RegisterSbpiinstrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSbpiinstrFieldShortwdataShift = 0
	RegisterSbpiinstrFieldShortwdataMask  = 0xff
)

// GetShortwdata wdata to be used only when payload_size_m1=0
func (r *RegisterSbpiinstrType) GetShortwdata() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSbpiinstrFieldShortwdataMask) >> RegisterSbpiinstrFieldShortwdataShift)
}

// SetShortwdata wdata to be used only when payload_size_m1=0
func (r *RegisterSbpiinstrType) SetShortwdata(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3fffff00)|(uint32(value)<<RegisterSbpiinstrFieldShortwdataShift))
}

const (
	RegisterSbpiinstrFieldCmdShift = 8
	RegisterSbpiinstrFieldCmdMask  = 0xff00
)

func (r *RegisterSbpiinstrType) GetCmd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSbpiinstrFieldCmdMask) >> RegisterSbpiinstrFieldCmdShift)
}

func (r *RegisterSbpiinstrType) SetCmd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3fff00ff)|(uint32(value)<<RegisterSbpiinstrFieldCmdShift))
}

const (
	RegisterSbpiinstrFieldTargetShift = 16
	RegisterSbpiinstrFieldTargetMask  = 0xff0000
)

// GetTarget Instruction target, it can be PMC (0x3a) or DAP (0x02)
func (r *RegisterSbpiinstrType) GetTarget() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSbpiinstrFieldTargetMask) >> RegisterSbpiinstrFieldTargetShift)
}

// SetTarget Instruction target, it can be PMC (0x3a) or DAP (0x02)
func (r *RegisterSbpiinstrType) SetTarget(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3f00ffff)|(uint32(value)<<RegisterSbpiinstrFieldTargetShift))
}

const (
	RegisterSbpiinstrFieldPayloadsizem1Shift = 24
	RegisterSbpiinstrFieldPayloadsizem1Mask  = 0xf000000
)

// GetPayloadsizem1 Instruction payload size in bytes minus 1
func (r *RegisterSbpiinstrType) GetPayloadsizem1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSbpiinstrFieldPayloadsizem1Mask) >> RegisterSbpiinstrFieldPayloadsizem1Shift)
}

// SetPayloadsizem1 Instruction payload size in bytes minus 1
func (r *RegisterSbpiinstrType) SetPayloadsizem1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x30ffffff)|(uint32(value)<<RegisterSbpiinstrFieldPayloadsizem1Shift))
}

const (
	RegisterSbpiinstrFieldHaspayloadShift = 28
	RegisterSbpiinstrFieldHaspayloadMask  = 0x10000000
)

// GetHaspayload Instruction has payload (data to be written or to be read)
func (r *RegisterSbpiinstrType) GetHaspayload() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSbpiinstrFieldHaspayloadMask) != 0
}

// SetHaspayload Instruction has payload (data to be written or to be read)
func (r *RegisterSbpiinstrType) SetHaspayload(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2fffffff)|RegisterSbpiinstrFieldHaspayloadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2fffffff)&^RegisterSbpiinstrFieldHaspayloadMask)
	}
}

const (
	RegisterSbpiinstrFieldIswrShift = 29
	RegisterSbpiinstrFieldIswrMask  = 0x20000000
)

// GetIswr Payload type is write
func (r *RegisterSbpiinstrType) GetIswr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSbpiinstrFieldIswrMask) != 0
}

// SetIswr Payload type is write
func (r *RegisterSbpiinstrType) SetIswr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fffffff)|RegisterSbpiinstrFieldIswrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fffffff)&^RegisterSbpiinstrFieldIswrMask)
	}
}

const (
	RegisterSbpiinstrFieldExecShift = 30
	RegisterSbpiinstrFieldExecMask  = 0x40000000
)

// GetExec Execute instruction
func (r *RegisterSbpiinstrType) GetExec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSbpiinstrFieldExecMask) != 0
}

// SetExec Execute instruction
//
// SetExec sets the field, leaving the other action fields of the register as they are.
func (r *RegisterSbpiinstrType) SetExec() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3fffffff)|RegisterSbpiinstrFieldExecMask)
}

// RegisterSbpiwdata0Type SBPI write payload bytes 3..0
type RegisterSbpiwdata0Type uint32

func (r *RegisterSbpiwdata0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSbpiwdata0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSbpiwdata0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSbpiwdata0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSbpiwdata0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSbpiwdata0FieldSbpiwdata0Shift = 0
	RegisterSbpiwdata0FieldSbpiwdata0Mask  = 0xffffffff
)

func (r *RegisterSbpiwdata0Type) GetSbpiwdata0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSbpiwdata0FieldSbpiwdata0Mask) >> RegisterSbpiwdata0FieldSbpiwdata0Shift)
}

func (r *RegisterSbpiwdata0Type) SetSbpiwdata0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSbpiwdata0FieldSbpiwdata0Mask)|(uint32(value)<<RegisterSbpiwdata0FieldSbpiwdata0Shift))
}

// RegisterSbpiwdata1Type SBPI write payload bytes 7..4
type RegisterSbpiwdata1Type uint32

func (r *RegisterSbpiwdata1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSbpiwdata1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSbpiwdata1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSbpiwdata1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSbpiwdata1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSbpiwdata1FieldSbpiwdata1Shift = 0
	RegisterSbpiwdata1FieldSbpiwdata1Mask  = 0xffffffff
)

func (r *RegisterSbpiwdata1Type) GetSbpiwdata1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSbpiwdata1FieldSbpiwdata1Mask) >> RegisterSbpiwdata1FieldSbpiwdata1Shift)
}

func (r *RegisterSbpiwdata1Type) SetSbpiwdata1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSbpiwdata1FieldSbpiwdata1Mask)|(uint32(value)<<RegisterSbpiwdata1FieldSbpiwdata1Shift))
}

// RegisterSbpiwdata2Type SBPI write payload bytes 11..8
type RegisterSbpiwdata2Type uint32

func (r *RegisterSbpiwdata2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSbpiwdata2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSbpiwdata2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSbpiwdata2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSbpiwdata2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSbpiwdata2FieldSbpiwdata2Shift = 0
	RegisterSbpiwdata2FieldSbpiwdata2Mask  = 0xffffffff
)

func (r *RegisterSbpiwdata2Type) GetSbpiwdata2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSbpiwdata2FieldSbpiwdata2Mask) >> RegisterSbpiwdata2FieldSbpiwdata2Shift)
}

func (r *RegisterSbpiwdata2Type) SetSbpiwdata2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSbpiwdata2FieldSbpiwdata2Mask)|(uint32(value)<<RegisterSbpiwdata2FieldSbpiwdata2Shift))
}

// RegisterSbpiwdata3Type SBPI write payload bytes 15..12
type RegisterSbpiwdata3Type uint32

func (r *RegisterSbpiwdata3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSbpiwdata3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSbpiwdata3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSbpiwdata3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSbpiwdata3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSbpiwdata3FieldSbpiwdata3Shift = 0
	RegisterSbpiwdata3FieldSbpiwdata3Mask  = 0xffffffff
)

func (r *RegisterSbpiwdata3Type) GetSbpiwdata3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSbpiwdata3FieldSbpiwdata3Mask) >> RegisterSbpiwdata3FieldSbpiwdata3Shift)
}

func (r *RegisterSbpiwdata3Type) SetSbpiwdata3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSbpiwdata3FieldSbpiwdata3Mask)|(uint32(value)<<RegisterSbpiwdata3FieldSbpiwdata3Shift))
}

// RegisterSbpirdata0Type Read payload bytes 3..0. Once read, the data in the register will automatically clear to 0.
type RegisterSbpirdata0Type uint32

func (r *RegisterSbpirdata0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSbpirdata0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSbpirdata0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSbpirdata0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSbpirdata0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSbpirdata0FieldSbpirdata0Shift = 0
	RegisterSbpirdata0FieldSbpirdata0Mask  = 0xffffffff
)

func (r *RegisterSbpirdata0Type) GetSbpirdata0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSbpirdata0FieldSbpirdata0Mask) >> RegisterSbpirdata0FieldSbpirdata0Shift)
}

// RegisterSbpirdata1Type Read payload bytes 7..4. Once read, the data in the register will automatically clear to 0.
type RegisterSbpirdata1Type uint32

func (r *RegisterSbpirdata1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSbpirdata1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSbpirdata1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSbpirdata1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSbpirdata1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSbpirdata1FieldSbpirdata1Shift = 0
	RegisterSbpirdata1FieldSbpirdata1Mask  = 0xffffffff
)

func (r *RegisterSbpirdata1Type) GetSbpirdata1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSbpirdata1FieldSbpirdata1Mask) >> RegisterSbpirdata1FieldSbpirdata1Shift)
}

// RegisterSbpirdata2Type Read payload bytes 11..8. Once read, the data in the register will automatically clear to 0.
type RegisterSbpirdata2Type uint32

func (r *RegisterSbpirdata2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSbpirdata2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSbpirdata2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSbpirdata2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSbpirdata2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSbpirdata2FieldSbpirdata2Shift = 0
	RegisterSbpirdata2FieldSbpirdata2Mask  = 0xffffffff
)

func (r *RegisterSbpirdata2Type) GetSbpirdata2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSbpirdata2FieldSbpirdata2Mask) >> RegisterSbpirdata2FieldSbpirdata2Shift)
}

// RegisterSbpirdata3Type Read payload bytes 15..12. Once read, the data in the register will automatically clear to 0.
type RegisterSbpirdata3Type uint32

func (r *RegisterSbpirdata3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSbpirdata3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSbpirdata3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSbpirdata3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSbpirdata3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSbpirdata3FieldSbpirdata3Shift = 0
	RegisterSbpirdata3FieldSbpirdata3Mask  = 0xffffffff
)

func (r *RegisterSbpirdata3Type) GetSbpirdata3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSbpirdata3FieldSbpirdata3Mask) >> RegisterSbpirdata3FieldSbpirdata3Shift)
}

type RegisterSbpistatusType uint32

func (r *RegisterSbpistatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSbpistatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSbpistatusType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSbpistatusType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSbpistatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSbpistatusFieldRdatavldShift = 0
	RegisterSbpistatusFieldRdatavldMask  = 0x1
)

// GetRdatavld Read command has returned data
func (r *RegisterSbpistatusType) GetRdatavld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSbpistatusFieldRdatavldMask) != 0
}

// ClearRdatavld Read command has returned data
//
// ClearRdatavld clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSbpistatusType) ClearRdatavld() {
	volatile.StoreUint32((*uint32)(r), RegisterSbpistatusFieldRdatavldMask)
}

const (
	RegisterSbpistatusFieldInstrdoneShift = 4
	RegisterSbpistatusFieldInstrdoneMask  = 0x10
)

// GetInstrdone Last instruction done
func (r *RegisterSbpistatusType) GetInstrdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSbpistatusFieldInstrdoneMask) != 0
}

// ClearInstrdone Last instruction done
//
// ClearInstrdone clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSbpistatusType) ClearInstrdone() {
	volatile.StoreUint32((*uint32)(r), RegisterSbpistatusFieldInstrdoneMask)
}

const (
	RegisterSbpistatusFieldInstrmissShift = 8
	RegisterSbpistatusFieldInstrmissMask  = 0x100
)

// GetInstrmiss Last instruction missed (dropped), as the previous has not finished running
func (r *RegisterSbpistatusType) GetInstrmiss() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSbpistatusFieldInstrmissMask) != 0
}

// ClearInstrmiss Last instruction missed (dropped), as the previous has not finished running
//
// ClearInstrmiss clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSbpistatusType) ClearInstrmiss() {
	volatile.StoreUint32((*uint32)(r), RegisterSbpistatusFieldInstrmissMask)
}

const (
	RegisterSbpistatusFieldFlagShift = 12
	RegisterSbpistatusFieldFlagMask  = 0x1000
)

// GetFlag SBPI flag
func (r *RegisterSbpistatusType) GetFlag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSbpistatusFieldFlagMask) != 0
}

const (
	RegisterSbpistatusFieldMisoShift = 16
	RegisterSbpistatusFieldMisoMask  = 0xff0000
)

// GetMiso SBPI MISO (master in - slave out): response from SBPI
func (r *RegisterSbpistatusType) GetMiso() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSbpistatusFieldMisoMask) >> RegisterSbpistatusFieldMisoShift)
}

// RegisterUsrType Controls for APB data read interface (USER interface)
type RegisterUsrType uint32

func (r *RegisterUsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsrFieldDctrlShift = 0
	RegisterUsrFieldDctrlMask  = 0x1
)

// GetDctrl 1 enables USER interface; 0 disables USER interface (enables SBPI). This bit must be cleared before performing any SBPI access, such as when programming the OTP. The APB data read interface (USER interface) will be inaccessible during this time, and will return a bus error if any read is attempted.
func (r *RegisterUsrType) GetDctrl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsrFieldDctrlMask) != 0
}

// SetDctrl 1 enables USER interface; 0 disables USER interface (enables SBPI). This bit must be cleared before performing any SBPI access, such as when programming the OTP. The APB data read interface (USER interface) will be inaccessible during this time, and will return a bus error if any read is attempted.
func (r *RegisterUsrType) SetDctrl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsrFieldDctrlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsrFieldDctrlMask)
	}
}

const (
	RegisterUsrFieldPdShift = 4
	RegisterUsrFieldPdMask  = 0x10
)

// GetPd Power-down; 1 disables current reference. Must be 0 to read data from the OTP.
func (r *RegisterUsrType) GetPd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsrFieldPdMask) != 0
}

// SetPd Power-down; 1 disables current reference. Must be 0 to read data from the OTP.
func (r *RegisterUsrType) SetPd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterUsrFieldPdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterUsrFieldPdMask)
	}
}

// RegisterDbgType Debug for OTP power-on state machine
type RegisterDbgType uint32

func (r *RegisterDbgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterDbgType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterDbgType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterDbgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbgFieldPsmdoneShift = 0
	RegisterDbgFieldPsmdoneMask  = 0x1
)

// GetPsmdone PSM done status flag
func (r *RegisterDbgType) GetPsmdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgFieldPsmdoneMask) != 0
}

const (
	RegisterDbgFieldBootdoneShift = 1
	RegisterDbgFieldBootdoneMask  = 0x2
)

// GetBootdone PSM boot done status flag
func (r *RegisterDbgType) GetBootdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgFieldBootdoneMask) != 0
}

const (
	RegisterDbgFieldRoscupseenShift = 2
	RegisterDbgFieldRoscupseenMask  = 0x4
)

// GetRoscupseen Ring oscillator was seen up and running
func (r *RegisterDbgType) GetRoscupseen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgFieldRoscupseenMask) != 0
}

// ClearRoscupseen Ring oscillator was seen up and running
//
// ClearRoscupseen clears the field, leaving the other action fields of the register as they are.
func (r *RegisterDbgType) ClearRoscupseen() {
	volatile.StoreUint32((*uint32)(r), RegisterDbgFieldRoscupseenMask)
}

const (
	RegisterDbgFieldRoscupShift = 3
	RegisterDbgFieldRoscupMask  = 0x8
)

// GetRoscup Ring oscillator is up and running
func (r *RegisterDbgType) GetRoscup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgFieldRoscupMask) != 0
}

const (
	RegisterDbgFieldPsmstateShift = 4
	RegisterDbgFieldPsmstateMask  = 0xf0
)

// GetPsmstate Monitor the PSM FSM's state
func (r *RegisterDbgType) GetPsmstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbgFieldPsmstateMask) >> RegisterDbgFieldPsmstateShift)
}

const (
	RegisterDbgFieldCustomerrmaflagShift = 12
	RegisterDbgFieldCustomerrmaflagMask  = 0x1000
)

// GetCustomerrmaflag The chip is in RMA mode
func (r *RegisterDbgType) GetCustomerrmaflag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbgFieldCustomerrmaflagMask) != 0
}

// RegisterBistType During BIST, count address locations that have at least one leaky bit
type RegisterBistType uint32

func (r *RegisterBistType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBistType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterBistType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fff0000)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterBistType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fff0000)&^mask)
}

func (r *RegisterBistType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBistFieldCntShift = 0
	RegisterBistFieldCntMask  = 0x1fff
)

// GetCnt Number of locations that have at least one leaky bit. Note: This count is true only if the BIST was initiated without the fix option.
func (r *RegisterBistType) GetCnt() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBistFieldCntMask) >> RegisterBistFieldCntShift)
}

const (
	RegisterBistFieldCntmaxShift = 16
	RegisterBistFieldCntmaxMask  = 0xfff0000
)

// GetCntmax The cnt_fail flag will be set if the number of leaky locations exceeds this number
func (r *RegisterBistType) GetCntmax() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBistFieldCntmaxMask) >> RegisterBistFieldCntmaxShift)
}

// SetCntmax The cnt_fail flag will be set if the number of leaky locations exceeds this number
func (r *RegisterBistType) SetCntmax(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x10000000)|(uint32(value)<<RegisterBistFieldCntmaxShift))
}

const (
	RegisterBistFieldCntenaShift = 28
	RegisterBistFieldCntenaMask  = 0x10000000
)

// GetCntena Enable the counter before the BIST function is initiated
func (r *RegisterBistType) GetCntena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBistFieldCntenaMask) != 0
}

// SetCntena Enable the counter before the BIST function is initiated
func (r *RegisterBistType) SetCntena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfff0000)|RegisterBistFieldCntenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xfff0000)&^RegisterBistFieldCntenaMask)
	}
}

const (
	RegisterBistFieldCntclrShift = 29
	RegisterBistFieldCntclrMask  = 0x20000000
)

// GetCntclr Clear counter before use
func (r *RegisterBistType) GetCntclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBistFieldCntclrMask) != 0
}

// SetCntclr Clear counter before use
//
// SetCntclr sets the field, leaving the other action fields of the register as they are.
func (r *RegisterBistType) SetCntclr() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1fff0000)|RegisterBistFieldCntclrMask)
}

const (
	RegisterBistFieldCntfailShift = 30
	RegisterBistFieldCntfailMask  = 0x40000000
)

// GetCntfail Flag if the count of address locations with at least one leaky bit exceeds cnt_max
func (r *RegisterBistType) GetCntfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBistFieldCntfailMask) != 0
}

// RegisterCrtkeyw0Type Word 0 (bits 31..0) of the key. Write only, read returns 0x0
type RegisterCrtkeyw0Type uint32

func (r *RegisterCrtkeyw0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrtkeyw0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrtkeyw0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrtkeyw0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrtkeyw0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrtkeyw0FieldCrtkeyw0Shift = 0
	RegisterCrtkeyw0FieldCrtkeyw0Mask  = 0xffffffff
)

func (r *RegisterCrtkeyw0Type) SetCrtkeyw0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrtkeyw0FieldCrtkeyw0Mask)|(uint32(value)<<RegisterCrtkeyw0FieldCrtkeyw0Shift))
}

// RegisterCrtkeyw1Type Word 1 (bits 63..32) of the key. Write only, read returns 0x0
type RegisterCrtkeyw1Type uint32

func (r *RegisterCrtkeyw1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrtkeyw1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrtkeyw1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrtkeyw1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrtkeyw1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrtkeyw1FieldCrtkeyw1Shift = 0
	RegisterCrtkeyw1FieldCrtkeyw1Mask  = 0xffffffff
)

func (r *RegisterCrtkeyw1Type) SetCrtkeyw1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrtkeyw1FieldCrtkeyw1Mask)|(uint32(value)<<RegisterCrtkeyw1FieldCrtkeyw1Shift))
}

// RegisterCrtkeyw2Type Word 2 (bits 95..64) of the key. Write only, read returns 0x0
type RegisterCrtkeyw2Type uint32

func (r *RegisterCrtkeyw2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrtkeyw2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrtkeyw2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrtkeyw2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrtkeyw2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrtkeyw2FieldCrtkeyw2Shift = 0
	RegisterCrtkeyw2FieldCrtkeyw2Mask  = 0xffffffff
)

func (r *RegisterCrtkeyw2Type) SetCrtkeyw2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrtkeyw2FieldCrtkeyw2Mask)|(uint32(value)<<RegisterCrtkeyw2FieldCrtkeyw2Shift))
}

// RegisterCrtkeyw3Type Word 3 (bits 127..96) of the key. Write only, read returns 0x0
type RegisterCrtkeyw3Type uint32

func (r *RegisterCrtkeyw3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrtkeyw3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrtkeyw3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrtkeyw3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrtkeyw3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrtkeyw3FieldCrtkeyw3Shift = 0
	RegisterCrtkeyw3FieldCrtkeyw3Mask  = 0xffffffff
)

func (r *RegisterCrtkeyw3Type) SetCrtkeyw3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCrtkeyw3FieldCrtkeyw3Mask)|(uint32(value)<<RegisterCrtkeyw3FieldCrtkeyw3Shift))
}

// RegisterCriticalType Quickly check values of critical flags read during boot up
type RegisterCriticalType uint32

func (r *RegisterCriticalType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCriticalType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCriticalType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCriticalType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCriticalType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCriticalFieldSecurebootenableShift = 0
	RegisterCriticalFieldSecurebootenableMask  = 0x1
)

func (r *RegisterCriticalType) GetSecurebootenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCriticalFieldSecurebootenableMask) != 0
}

const (
	RegisterCriticalFieldSecuredebugdisableShift = 1
	RegisterCriticalFieldSecuredebugdisableMask  = 0x2
)

func (r *RegisterCriticalType) GetSecuredebugdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCriticalFieldSecuredebugdisableMask) != 0
}

const (
	RegisterCriticalFieldDebugdisableShift = 2
	RegisterCriticalFieldDebugdisableMask  = 0x4
)

func (r *RegisterCriticalType) GetDebugdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCriticalFieldDebugdisableMask) != 0
}

const (
	RegisterCriticalFieldDefaultarchselShift = 3
	RegisterCriticalFieldDefaultarchselMask  = 0x8
)

func (r *RegisterCriticalType) GetDefaultarchsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCriticalFieldDefaultarchselMask) != 0
}

const (
	RegisterCriticalFieldGlitchdetectorenableShift = 4
	RegisterCriticalFieldGlitchdetectorenableMask  = 0x10
)

func (r *RegisterCriticalType) GetGlitchdetectorenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCriticalFieldGlitchdetectorenableMask) != 0
}

const (
	RegisterCriticalFieldGlitchdetectorsensShift = 5
	RegisterCriticalFieldGlitchdetectorsensMask  = 0x60
)

func (r *RegisterCriticalType) GetGlitchdetectorsens() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCriticalFieldGlitchdetectorsensMask) >> RegisterCriticalFieldGlitchdetectorsensShift)
}

const (
	RegisterCriticalFieldArmdisableShift = 16
	RegisterCriticalFieldArmdisableMask  = 0x10000
)

func (r *RegisterCriticalType) GetArmdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCriticalFieldArmdisableMask) != 0
}

const (
	RegisterCriticalFieldRiscvdisableShift = 17
	RegisterCriticalFieldRiscvdisableMask  = 0x20000
)

func (r *RegisterCriticalType) GetRiscvdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCriticalFieldRiscvdisableMask) != 0
}

// RegisterKeyvalidType Which keys were valid (enrolled) at boot time
type RegisterKeyvalidType uint32

func (r *RegisterKeyvalidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKeyvalidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKeyvalidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKeyvalidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKeyvalidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKeyvalidFieldKeyvalidShift = 0
	RegisterKeyvalidFieldKeyvalidMask  = 0xff
)

func (r *RegisterKeyvalidType) GetKeyvalid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKeyvalidFieldKeyvalidMask) >> RegisterKeyvalidFieldKeyvalidShift)
}

// RegisterDebugenType Enable a debug feature that has been disabled. Debug features are disabled if one of the relevant critical boot flags is set in OTP (DEBUG_DISABLE or SECURE_DEBUG_DISABLE), OR if a debug key is marked valid in OTP, and the matching key value has not been supplied over SWD. Specifically: - The DEBUG_DISABLE flag disables all debug features. This can be fully overridden by setting all bits of this register. - The SECURE_DEBUG_DISABLE flag disables secure processor debug. This can be fully overridden by setting the PROC0_SECURE and PROC1_SECURE bits of this register. - If a single debug key has been registered, and no matching key value has been supplied over SWD, then all debug features are disabled. This can be fully overridden by setting all bits of this register. - If both debug keys have been registered, and the Non-secure key's value (key 6) has been supplied over SWD, secure processor debug is disabled. This can be fully overridden by setting the PROC0_SECURE and PROC1_SECURE bits of this register. - If both debug keys have been registered, and the Secure key's value (key 5) has been supplied over SWD, then no debug features are disabled by the key mechanism. However, note that in this case debug features may still be disabled by the critical boot flags.
type RegisterDebugenType uint32

func (r *RegisterDebugenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDebugenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDebugenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDebugenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDebugenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDebugenFieldProc0Shift = 0
	RegisterDebugenFieldProc0Mask  = 0x1
)

// GetProc0 Enable core 0's Mem-AP if it is currently disabled. The Mem-AP is disabled by default if either of the debug disable critical flags is set, or if at least one debug key has been enrolled and the least secure of these enrolled key values has not been provided over SWD. Note also that core Mem-APs are unconditionally disabled when a core is switched to RISC-V mode (by setting the ARCHSEL bit and performing a warm reset of the core).
func (r *RegisterDebugenType) GetProc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugenFieldProc0Mask) != 0
}

// SetProc0 Enable core 0's Mem-AP if it is currently disabled. The Mem-AP is disabled by default if either of the debug disable critical flags is set, or if at least one debug key has been enrolled and the least secure of these enrolled key values has not been provided over SWD. Note also that core Mem-APs are unconditionally disabled when a core is switched to RISC-V mode (by setting the ARCHSEL bit and performing a warm reset of the core).
func (r *RegisterDebugenType) SetProc0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugenFieldProc0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugenFieldProc0Mask)
	}
}

const (
	RegisterDebugenFieldProc0secureShift = 1
	RegisterDebugenFieldProc0secureMask  = 0x2
)

// GetProc0secure Permit core 0's Mem-AP to generate Secure accesses, assuming it is enabled at all. Also enable secure debug of core 0 (SPIDEN and SPNIDEN). Secure debug of core 0 is disabled by default if the secure debug disable critical flag is set, or if at least one debug key has been enrolled and the most secure of these enrolled key values not yet provided over SWD. Note also that core Mem-APs are unconditionally disabled when a core is switched to RISC-V mode (by setting the ARCHSEL bit and performing a warm reset of the core).
func (r *RegisterDebugenType) GetProc0secure() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugenFieldProc0secureMask) != 0
}

// SetProc0secure Permit core 0's Mem-AP to generate Secure accesses, assuming it is enabled at all. Also enable secure debug of core 0 (SPIDEN and SPNIDEN). Secure debug of core 0 is disabled by default if the secure debug disable critical flag is set, or if at least one debug key has been enrolled and the most secure of these enrolled key values not yet provided over SWD. Note also that core Mem-APs are unconditionally disabled when a core is switched to RISC-V mode (by setting the ARCHSEL bit and performing a warm reset of the core).
func (r *RegisterDebugenType) SetProc0secure(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugenFieldProc0secureMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugenFieldProc0secureMask)
	}
}

const (
	RegisterDebugenFieldProc1Shift = 2
	RegisterDebugenFieldProc1Mask  = 0x4
)

// GetProc1 Enable core 1's Mem-AP if it is currently disabled. The Mem-AP is disabled by default if either of the debug disable critical flags is set, or if at least one debug key has been enrolled and the least secure of these enrolled key values has not been provided over SWD.
func (r *RegisterDebugenType) GetProc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugenFieldProc1Mask) != 0
}

// SetProc1 Enable core 1's Mem-AP if it is currently disabled. The Mem-AP is disabled by default if either of the debug disable critical flags is set, or if at least one debug key has been enrolled and the least secure of these enrolled key values has not been provided over SWD.
func (r *RegisterDebugenType) SetProc1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugenFieldProc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugenFieldProc1Mask)
	}
}

const (
	RegisterDebugenFieldProc1secureShift = 3
	RegisterDebugenFieldProc1secureMask  = 0x8
)

// GetProc1secure Permit core 1's Mem-AP to generate Secure accesses, assuming it is enabled at all. Also enable secure debug of core 1 (SPIDEN and SPNIDEN). Secure debug of core 1 is disabled by default if the secure debug disable critical flag is set, or if at least one debug key has been enrolled and the most secure of these enrolled key values not yet provided over SWD.
func (r *RegisterDebugenType) GetProc1secure() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugenFieldProc1secureMask) != 0
}

// SetProc1secure Permit core 1's Mem-AP to generate Secure accesses, assuming it is enabled at all. Also enable secure debug of core 1 (SPIDEN and SPNIDEN). Secure debug of core 1 is disabled by default if the secure debug disable critical flag is set, or if at least one debug key has been enrolled and the most secure of these enrolled key values not yet provided over SWD.
func (r *RegisterDebugenType) SetProc1secure(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugenFieldProc1secureMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugenFieldProc1secureMask)
	}
}

const (
	RegisterDebugenFieldMiscShift = 8
	RegisterDebugenFieldMiscMask  = 0x100
)

// GetMisc Enable other debug components. Specifically, the CTI, and the APB-AP used to access the RISC-V Debug Module. These components are disabled by default if either of the debug disable critical flags is set, or if at least one debug key has been enrolled and the least secure of these enrolled key values has not been provided over SWD.
func (r *RegisterDebugenType) GetMisc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugenFieldMiscMask) != 0
}

// SetMisc Enable other debug components. Specifically, the CTI, and the APB-AP used to access the RISC-V Debug Module. These components are disabled by default if either of the debug disable critical flags is set, or if at least one debug key has been enrolled and the least secure of these enrolled key values has not been provided over SWD.
func (r *RegisterDebugenType) SetMisc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugenFieldMiscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugenFieldMiscMask)
	}
}

// RegisterDebugenlockType Write 1s to lock corresponding bits in DEBUGEN. This register is reset by the processor cold reset.
type RegisterDebugenlockType uint32

func (r *RegisterDebugenlockType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDebugenlockType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDebugenlockType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDebugenlockType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDebugenlockType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDebugenlockFieldProc0Shift = 0
	RegisterDebugenlockFieldProc0Mask  = 0x1
)

// GetProc0 Write 1 to lock the PROC0 bit of DEBUGEN. Can't be cleared once set.
func (r *RegisterDebugenlockType) GetProc0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugenlockFieldProc0Mask) != 0
}

// SetProc0 Write 1 to lock the PROC0 bit of DEBUGEN. Can't be cleared once set.
func (r *RegisterDebugenlockType) SetProc0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugenlockFieldProc0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugenlockFieldProc0Mask)
	}
}

const (
	RegisterDebugenlockFieldProc0secureShift = 1
	RegisterDebugenlockFieldProc0secureMask  = 0x2
)

// GetProc0secure Write 1 to lock the PROC0_SECURE bit of DEBUGEN. Can't be cleared once set.
func (r *RegisterDebugenlockType) GetProc0secure() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugenlockFieldProc0secureMask) != 0
}

// SetProc0secure Write 1 to lock the PROC0_SECURE bit of DEBUGEN. Can't be cleared once set.
func (r *RegisterDebugenlockType) SetProc0secure(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugenlockFieldProc0secureMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugenlockFieldProc0secureMask)
	}
}

const (
	RegisterDebugenlockFieldProc1Shift = 2
	RegisterDebugenlockFieldProc1Mask  = 0x4
)

// GetProc1 Write 1 to lock the PROC1 bit of DEBUGEN. Can't be cleared once set.
func (r *RegisterDebugenlockType) GetProc1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugenlockFieldProc1Mask) != 0
}

// SetProc1 Write 1 to lock the PROC1 bit of DEBUGEN. Can't be cleared once set.
func (r *RegisterDebugenlockType) SetProc1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugenlockFieldProc1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugenlockFieldProc1Mask)
	}
}

const (
	RegisterDebugenlockFieldProc1secureShift = 3
	RegisterDebugenlockFieldProc1secureMask  = 0x8
)

// GetProc1secure Write 1 to lock the PROC1_SECURE bit of DEBUGEN. Can't be cleared once set.
func (r *RegisterDebugenlockType) GetProc1secure() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugenlockFieldProc1secureMask) != 0
}

// SetProc1secure Write 1 to lock the PROC1_SECURE bit of DEBUGEN. Can't be cleared once set.
func (r *RegisterDebugenlockType) SetProc1secure(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugenlockFieldProc1secureMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugenlockFieldProc1secureMask)
	}
}

const (
	RegisterDebugenlockFieldMiscShift = 8
	RegisterDebugenlockFieldMiscMask  = 0x100
)

// GetMisc Write 1 to lock the MISC bit of DEBUGEN. Can't be cleared once set.
func (r *RegisterDebugenlockType) GetMisc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDebugenlockFieldMiscMask) != 0
}

// SetMisc Write 1 to lock the MISC bit of DEBUGEN. Can't be cleared once set.
func (r *RegisterDebugenlockType) SetMisc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDebugenlockFieldMiscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDebugenlockFieldMiscMask)
	}
}

// RegisterArchselType Architecture select (Arm/RISC-V). The default and allowable values of this register are constrained by the critical boot flags. This register is reset by the earliest reset in the switched core power domain (before a processor cold reset). Cores sample their architecture select signal on a warm reset. The source of the warm reset could be the system power-up state machine, the watchdog timer, Arm SYSRESETREQ or from RISC-V hartresetreq. Note that when an Arm core is deselected, its cold reset domain is also held in reset, since in particular the SYSRESETREQ bit becomes inaccessible once the core is deselected. Note also the RISC-V cores do not have a cold reset domain, since their corresponding controls are located in the Debug Module.
type RegisterArchselType uint32

func (r *RegisterArchselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterArchselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterArchselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterArchselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterArchselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterArchselFieldCore0EnumType bool

const (
	// RegisterArchselFieldCore0EnumArm Switch core 0 to Arm (Cortex-M33)
	RegisterArchselFieldCore0EnumArm RegisterArchselFieldCore0EnumType = false

	// RegisterArchselFieldCore0EnumRiscv Switch core 0 to RISC-V (Hazard3)
	RegisterArchselFieldCore0EnumRiscv RegisterArchselFieldCore0EnumType = true

	RegisterArchselFieldCore0Shift = 0
	RegisterArchselFieldCore0Mask  = 0x1
)

// GetCore0 Select architecture for core 0.
func (r *RegisterArchselType) GetCore0() RegisterArchselFieldCore0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterArchselFieldCore0Mask) != 0
}

// SetCore0 Select architecture for core 0.
func (r *RegisterArchselType) SetCore0(value RegisterArchselFieldCore0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterArchselFieldCore0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterArchselFieldCore0Mask)
	}
}

type RegisterArchselFieldCore1EnumType bool

const (
	// RegisterArchselFieldCore1EnumArm Switch core 1 to Arm (Cortex-M33)
	RegisterArchselFieldCore1EnumArm RegisterArchselFieldCore1EnumType = false

	// RegisterArchselFieldCore1EnumRiscv Switch core 1 to RISC-V (Hazard3)
	RegisterArchselFieldCore1EnumRiscv RegisterArchselFieldCore1EnumType = true

	RegisterArchselFieldCore1Shift = 1
	RegisterArchselFieldCore1Mask  = 0x2
)

// GetCore1 Select architecture for core 1.
func (r *RegisterArchselType) GetCore1() RegisterArchselFieldCore1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterArchselFieldCore1Mask) != 0
}

// SetCore1 Select architecture for core 1.
func (r *RegisterArchselType) SetCore1(value RegisterArchselFieldCore1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterArchselFieldCore1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterArchselFieldCore1Mask)
	}
}

// RegisterArchselstatusType Get the current architecture select state of each core. Cores sample the current value of the ARCHSEL register when their warm reset is released, at which point the corresponding bit in this register will also update.
type RegisterArchselstatusType uint32

func (r *RegisterArchselstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterArchselstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterArchselstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterArchselstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterArchselstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterArchselstatusFieldCore0EnumType bool

const (
	// RegisterArchselstatusFieldCore0EnumArm Core 0 is currently Arm (Cortex-M33)
	RegisterArchselstatusFieldCore0EnumArm RegisterArchselstatusFieldCore0EnumType = false

	// RegisterArchselstatusFieldCore0EnumRiscv Core 0 is currently RISC-V (Hazard3)
	RegisterArchselstatusFieldCore0EnumRiscv RegisterArchselstatusFieldCore0EnumType = true

	RegisterArchselstatusFieldCore0Shift = 0
	RegisterArchselstatusFieldCore0Mask  = 0x1
)

// GetCore0 Current architecture for core 0. Updated on processor warm reset.
func (r *RegisterArchselstatusType) GetCore0() RegisterArchselstatusFieldCore0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterArchselstatusFieldCore0Mask) != 0
}

type RegisterArchselstatusFieldCore1EnumType bool

const (
	// RegisterArchselstatusFieldCore1EnumArm Core 1 is currently Arm (Cortex-M33)
	RegisterArchselstatusFieldCore1EnumArm RegisterArchselstatusFieldCore1EnumType = false

	// RegisterArchselstatusFieldCore1EnumRiscv Core 1 is currently RISC-V (Hazard3)
	RegisterArchselstatusFieldCore1EnumRiscv RegisterArchselstatusFieldCore1EnumType = true

	RegisterArchselstatusFieldCore1Shift = 1
	RegisterArchselstatusFieldCore1Mask  = 0x2
)

// GetCore1 Current architecture for core 0. Updated on processor warm reset.
func (r *RegisterArchselstatusType) GetCore1() RegisterArchselstatusFieldCore1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterArchselstatusFieldCore1Mask) != 0
}

// RegisterBootdisType Tell the bootrom to ignore scratch register boot vectors (both power manager and watchdog) on the next power up. If an early boot stage has soft-locked some OTP pages in order to protect their contents from later stages, there is a risk that Secure code running at a later stage can unlock the pages by performing a watchdog reset that resets the OTP. This register can be used to ensure that the bootloader runs as normal on the next power up, preventing Secure code at a later stage from accessing OTP in its unlocked state. Should be used in conjunction with the power manager BOOTDIS register.
type RegisterBootdisType uint32

func (r *RegisterBootdisType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootdisType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterBootdisType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterBootdisType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2)&^mask)
}

func (r *RegisterBootdisType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootdisFieldNowShift = 0
	RegisterBootdisFieldNowMask  = 0x1
)

// GetNow When the core is powered down, the current value of BOOTDIS_NEXT is OR'd into BOOTDIS_NOW, and BOOTDIS_NEXT is cleared. The bootrom checks this flag before reading the boot scratch registers. If it is set, the bootrom clears it, and ignores the BOOT registers. This prevents Secure software from diverting the boot path before a bootloader has had the chance to soft lock OTP pages containing sensitive data.
func (r *RegisterBootdisType) GetNow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootdisFieldNowMask) != 0
}

// ClearNow When the core is powered down, the current value of BOOTDIS_NEXT is OR'd into BOOTDIS_NOW, and BOOTDIS_NEXT is cleared. The bootrom checks this flag before reading the boot scratch registers. If it is set, the bootrom clears it, and ignores the BOOT registers. This prevents Secure software from diverting the boot path before a bootloader has had the chance to soft lock OTP pages containing sensitive data.
//
// ClearNow clears the field, leaving the other action fields of the register as they are.
func (r *RegisterBootdisType) ClearNow() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x2)|RegisterBootdisFieldNowMask)
}

const (
	RegisterBootdisFieldNextShift = 1
	RegisterBootdisFieldNextMask  = 0x2
)

// GetNext This flag always ORs writes into its current contents. It can be set but not cleared by software. The BOOTDIS_NEXT bit is OR'd into the BOOTDIS_NOW bit when the core is powered down. Simultaneously, the BOOTDIS_NEXT bit is cleared. Setting this bit means that the boot scratch registers will be ignored following the next core power down. This flag should be set by an early boot stage that has soft-locked OTP pages, to prevent later stages from unlocking it via watchdog reset.
func (r *RegisterBootdisType) GetNext() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootdisFieldNextMask) != 0
}

// SetNext This flag always ORs writes into its current contents. It can be set but not cleared by software. The BOOTDIS_NEXT bit is OR'd into the BOOTDIS_NOW bit when the core is powered down. Simultaneously, the BOOTDIS_NEXT bit is cleared. Setting this bit means that the boot scratch registers will be ignored following the next core power down. This flag should be set by an early boot stage that has soft-locked OTP pages, to prevent later stages from unlocking it via watchdog reset.
func (r *RegisterBootdisType) SetNext(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterBootdisFieldNextMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

// RegisterIntrType Raw Interrupts
type RegisterIntrType uint32

func (r *RegisterIntrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrFieldSbpiflagnShift = 0
	RegisterIntrFieldSbpiflagnMask  = 0x1
)

func (r *RegisterIntrType) GetSbpiflagn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSbpiflagnMask) != 0
}

const (
	RegisterIntrFieldSbpiwrfailShift = 1
	RegisterIntrFieldSbpiwrfailMask  = 0x2
)

func (r *RegisterIntrType) GetSbpiwrfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldSbpiwrfailMask) != 0
}

// ClearSbpiwrfail clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearSbpiwrfail() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldSbpiwrfailMask)
}

const (
	RegisterIntrFieldApbdctrlfailShift = 2
	RegisterIntrFieldApbdctrlfailMask  = 0x4
)

func (r *RegisterIntrType) GetApbdctrlfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldApbdctrlfailMask) != 0
}

// ClearApbdctrlfail clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearApbdctrlfail() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldApbdctrlfailMask)
}

const (
	RegisterIntrFieldApbrdsecfailShift = 3
	RegisterIntrFieldApbrdsecfailMask  = 0x8
)

func (r *RegisterIntrType) GetApbrdsecfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldApbrdsecfailMask) != 0
}

// ClearApbrdsecfail clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearApbrdsecfail() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldApbrdsecfailMask)
}

const (
	RegisterIntrFieldApbrdnsecfailShift = 4
	RegisterIntrFieldApbrdnsecfailMask  = 0x10
)

func (r *RegisterIntrType) GetApbrdnsecfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldApbrdnsecfailMask) != 0
}

// ClearApbrdnsecfail clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearApbrdnsecfail() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldApbrdnsecfailMask)
}

// RegisterInteType Interrupt Enable
type RegisterInteType uint32

func (r *RegisterInteType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInteType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInteType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInteType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInteType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInteFieldSbpiflagnShift = 0
	RegisterInteFieldSbpiflagnMask  = 0x1
)

func (r *RegisterInteType) GetSbpiflagn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldSbpiflagnMask) != 0
}

func (r *RegisterInteType) SetSbpiflagn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldSbpiflagnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldSbpiflagnMask)
	}
}

const (
	RegisterInteFieldSbpiwrfailShift = 1
	RegisterInteFieldSbpiwrfailMask  = 0x2
)

func (r *RegisterInteType) GetSbpiwrfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldSbpiwrfailMask) != 0
}

func (r *RegisterInteType) SetSbpiwrfail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldSbpiwrfailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldSbpiwrfailMask)
	}
}

const (
	RegisterInteFieldApbdctrlfailShift = 2
	RegisterInteFieldApbdctrlfailMask  = 0x4
)

func (r *RegisterInteType) GetApbdctrlfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldApbdctrlfailMask) != 0
}

func (r *RegisterInteType) SetApbdctrlfail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldApbdctrlfailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldApbdctrlfailMask)
	}
}

const (
	RegisterInteFieldApbrdsecfailShift = 3
	RegisterInteFieldApbrdsecfailMask  = 0x8
)

func (r *RegisterInteType) GetApbrdsecfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldApbrdsecfailMask) != 0
}

func (r *RegisterInteType) SetApbrdsecfail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldApbrdsecfailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldApbrdsecfailMask)
	}
}

const (
	RegisterInteFieldApbrdnsecfailShift = 4
	RegisterInteFieldApbrdnsecfailMask  = 0x10
)

func (r *RegisterInteType) GetApbrdnsecfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterInteFieldApbrdnsecfailMask) != 0
}

func (r *RegisterInteType) SetApbrdnsecfail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterInteFieldApbrdnsecfailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterInteFieldApbrdnsecfailMask)
	}
}

// RegisterIntfType Interrupt Force
type RegisterIntfType uint32

func (r *RegisterIntfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntfFieldSbpiflagnShift = 0
	RegisterIntfFieldSbpiflagnMask  = 0x1
)

func (r *RegisterIntfType) GetSbpiflagn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldSbpiflagnMask) != 0
}

func (r *RegisterIntfType) SetSbpiflagn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldSbpiflagnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldSbpiflagnMask)
	}
}

const (
	RegisterIntfFieldSbpiwrfailShift = 1
	RegisterIntfFieldSbpiwrfailMask  = 0x2
)

func (r *RegisterIntfType) GetSbpiwrfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldSbpiwrfailMask) != 0
}

func (r *RegisterIntfType) SetSbpiwrfail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldSbpiwrfailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldSbpiwrfailMask)
	}
}

const (
	RegisterIntfFieldApbdctrlfailShift = 2
	RegisterIntfFieldApbdctrlfailMask  = 0x4
)

func (r *RegisterIntfType) GetApbdctrlfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldApbdctrlfailMask) != 0
}

func (r *RegisterIntfType) SetApbdctrlfail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldApbdctrlfailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldApbdctrlfailMask)
	}
}

const (
	RegisterIntfFieldApbrdsecfailShift = 3
	RegisterIntfFieldApbrdsecfailMask  = 0x8
)

func (r *RegisterIntfType) GetApbrdsecfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldApbrdsecfailMask) != 0
}

func (r *RegisterIntfType) SetApbrdsecfail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldApbrdsecfailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldApbrdsecfailMask)
	}
}

const (
	RegisterIntfFieldApbrdnsecfailShift = 4
	RegisterIntfFieldApbrdnsecfailMask  = 0x10
)

func (r *RegisterIntfType) GetApbrdnsecfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntfFieldApbrdnsecfailMask) != 0
}

func (r *RegisterIntfType) SetApbrdnsecfail(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntfFieldApbrdnsecfailMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntfFieldApbrdnsecfailMask)
	}
}

// RegisterIntsType Interrupt status after masking & forcing
type RegisterIntsType uint32

func (r *RegisterIntsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntsFieldSbpiflagnShift = 0
	RegisterIntsFieldSbpiflagnMask  = 0x1
)

func (r *RegisterIntsType) GetSbpiflagn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldSbpiflagnMask) != 0
}

const (
	RegisterIntsFieldSbpiwrfailShift = 1
	RegisterIntsFieldSbpiwrfailMask  = 0x2
)

func (r *RegisterIntsType) GetSbpiwrfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldSbpiwrfailMask) != 0
}

const (
	RegisterIntsFieldApbdctrlfailShift = 2
	RegisterIntsFieldApbdctrlfailMask  = 0x4
)

func (r *RegisterIntsType) GetApbdctrlfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldApbdctrlfailMask) != 0
}

const (
	RegisterIntsFieldApbrdsecfailShift = 3
	RegisterIntsFieldApbrdsecfailMask  = 0x8
)

func (r *RegisterIntsType) GetApbrdsecfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldApbrdsecfailMask) != 0
}

const (
	RegisterIntsFieldApbrdnsecfailShift = 4
	RegisterIntsFieldApbrdnsecfailMask  = 0x10
)

func (r *RegisterIntsType) GetApbrdnsecfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntsFieldApbrdnsecfailMask) != 0
}
