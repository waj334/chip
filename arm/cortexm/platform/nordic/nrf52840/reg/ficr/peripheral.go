//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && nrf52840

package ficr

import (
	"unsafe"
	"volatile"
)

var (
	Ficr = (*_ficr)(unsafe.Pointer(uintptr(0x10000000)))
)

type _ficr struct {
	_              [16]byte
	Codepagesize   RegisterCodepagesizeType
	Codesize       RegisterCodesizeType
	_              [72]byte
	Deviceid       [2]RegisterDeviceidType
	_              [24]byte
	Er             [4]RegisterErType
	Ir             [4]RegisterIrType
	Deviceaddrtype RegisterDeviceaddrtypeType
	Deviceaddr     [2]RegisterDeviceaddrType
	_              [84]byte
	Info           _subInfo
	_              [572]byte
	Prodtest       [3]RegisterProdtestType
	_              [168]byte
	Temp           _subTemp
	_              [8]byte
	Nfc            _subNfc
	_              [1952]byte
	Trng90b        _subTrng90b
}

type _subInfo struct {
	Part    RegisterPartType
	Variant RegisterVariantType
	Package RegisterPackageType
	Ram     RegisterRamType
	Flash   RegisterFlashType
}

type _subTemp struct {
	A0 RegisterA0Type
	A1 RegisterA1Type
	A2 RegisterA2Type
	A3 RegisterA3Type
	A4 RegisterA4Type
	A5 RegisterA5Type
	B0 RegisterB0Type
	B1 RegisterB1Type
	B2 RegisterB2Type
	B3 RegisterB3Type
	B4 RegisterB4Type
	B5 RegisterB5Type
	T0 RegisterT0Type
	T1 RegisterT1Type
	T2 RegisterT2Type
	T3 RegisterT3Type
	T4 RegisterT4Type
}

type _subNfc struct {
	Tagheader0 RegisterTagheader0Type
	Tagheader1 RegisterTagheader1Type
	Tagheader2 RegisterTagheader2Type
	Tagheader3 RegisterTagheader3Type
}

type _subTrng90b struct {
	Bytes    RegisterBytesType
	Rccutoff RegisterRccutoffType
	Apcutoff RegisterApcutoffType
	Startup  RegisterStartupType
	Rosc1    RegisterRosc1Type
	Rosc2    RegisterRosc2Type
	Rosc3    RegisterRosc3Type
	Rosc4    RegisterRosc4Type
}

// RegisterCodepagesizeType Code memory page size
type RegisterCodepagesizeType uint32

func (r *RegisterCodepagesizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCodepagesizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCodepagesizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCodepagesizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCodepagesizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCodepagesizeFieldCodepagesizeShift = 0
	RegisterCodepagesizeFieldCodepagesizeMask  = 0xffffffff
)

// GetCodepagesize Code memory page size
func (r *RegisterCodepagesizeType) GetCodepagesize() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCodepagesizeFieldCodepagesizeMask) >> RegisterCodepagesizeFieldCodepagesizeShift)
}

// RegisterCodesizeType Code memory size
type RegisterCodesizeType uint32

func (r *RegisterCodesizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCodesizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCodesizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCodesizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCodesizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCodesizeFieldCodesizeShift = 0
	RegisterCodesizeFieldCodesizeMask  = 0xffffffff
)

// GetCodesize Code memory size in number of pages
func (r *RegisterCodesizeType) GetCodesize() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCodesizeFieldCodesizeMask) >> RegisterCodesizeFieldCodesizeShift)
}

// RegisterDeviceidType Description collection: Device identifier
type RegisterDeviceidType uint32

func (r *RegisterDeviceidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDeviceidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDeviceidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDeviceidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDeviceidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDeviceidFieldDeviceidShift = 0
	RegisterDeviceidFieldDeviceidMask  = 0xffffffff
)

// GetDeviceid 64 bit unique device identifier
func (r *RegisterDeviceidType) GetDeviceid() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDeviceidFieldDeviceidMask) >> RegisterDeviceidFieldDeviceidShift)
}

// RegisterErType Description collection: Encryption root, word n
type RegisterErType uint32

func (r *RegisterErType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterErType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterErType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterErType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterErType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterErFieldErShift = 0
	RegisterErFieldErMask  = 0xffffffff
)

// GetEr Encryption root, word n
func (r *RegisterErType) GetEr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterErFieldErMask) >> RegisterErFieldErShift)
}

// RegisterIrType Description collection: Identity Root, word n
type RegisterIrType uint32

func (r *RegisterIrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIrFieldIrShift = 0
	RegisterIrFieldIrMask  = 0xffffffff
)

// GetIr Identity Root, word n
func (r *RegisterIrType) GetIr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIrFieldIrMask) >> RegisterIrFieldIrShift)
}

// RegisterDeviceaddrtypeType Device address type
type RegisterDeviceaddrtypeType uint32

func (r *RegisterDeviceaddrtypeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDeviceaddrtypeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDeviceaddrtypeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDeviceaddrtypeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDeviceaddrtypeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDeviceaddrtypeFieldDeviceaddrtypeEnumType bool

const (
	// RegisterDeviceaddrtypeFieldDeviceaddrtypeEnumPublic Public address
	RegisterDeviceaddrtypeFieldDeviceaddrtypeEnumPublic RegisterDeviceaddrtypeFieldDeviceaddrtypeEnumType = false

	// RegisterDeviceaddrtypeFieldDeviceaddrtypeEnumRandom Random address
	RegisterDeviceaddrtypeFieldDeviceaddrtypeEnumRandom RegisterDeviceaddrtypeFieldDeviceaddrtypeEnumType = true

	RegisterDeviceaddrtypeFieldDeviceaddrtypeShift = 0
	RegisterDeviceaddrtypeFieldDeviceaddrtypeMask  = 0x1
)

// GetDeviceaddrtype Device address type
func (r *RegisterDeviceaddrtypeType) GetDeviceaddrtype() RegisterDeviceaddrtypeFieldDeviceaddrtypeEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDeviceaddrtypeFieldDeviceaddrtypeMask) != 0
}

// RegisterDeviceaddrType Description collection: Device address n
type RegisterDeviceaddrType uint32

func (r *RegisterDeviceaddrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDeviceaddrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDeviceaddrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDeviceaddrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDeviceaddrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDeviceaddrFieldDeviceaddrShift = 0
	RegisterDeviceaddrFieldDeviceaddrMask  = 0xffffffff
)

// GetDeviceaddr 48 bit device address
func (r *RegisterDeviceaddrType) GetDeviceaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDeviceaddrFieldDeviceaddrMask) >> RegisterDeviceaddrFieldDeviceaddrShift)
}

// RegisterProdtestType Description collection: Production test signature n
type RegisterProdtestType uint32

func (r *RegisterProdtestType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdtestType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdtestType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdtestType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdtestType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterProdtestFieldProdtestEnumType uint32

const (
	// RegisterProdtestFieldProdtestEnumDone Production tests done
	RegisterProdtestFieldProdtestEnumDone RegisterProdtestFieldProdtestEnumType = 0xbb42319f

	// RegisterProdtestFieldProdtestEnumNotdone Production tests not done
	RegisterProdtestFieldProdtestEnumNotdone RegisterProdtestFieldProdtestEnumType = 0xffffffff

	RegisterProdtestFieldProdtestShift = 0
	RegisterProdtestFieldProdtestMask  = 0xffffffff
)

// GetProdtest Production test signature n
func (r *RegisterProdtestType) GetProdtest() RegisterProdtestFieldProdtestEnumType {
	return RegisterProdtestFieldProdtestEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterProdtestFieldProdtestMask) >> RegisterProdtestFieldProdtestShift)
}

// RegisterPartType Part code
type RegisterPartType uint32

func (r *RegisterPartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPartFieldPartEnumType uint32

const (
	// RegisterPartFieldPartEnumN52820 nRF52820
	RegisterPartFieldPartEnumN52820 RegisterPartFieldPartEnumType = 0x52820

	// RegisterPartFieldPartEnumN52833 nRF52833
	RegisterPartFieldPartEnumN52833 RegisterPartFieldPartEnumType = 0x52833

	// RegisterPartFieldPartEnumN52840 nRF52840
	RegisterPartFieldPartEnumN52840 RegisterPartFieldPartEnumType = 0x52840

	// RegisterPartFieldPartEnumUnspecified Unspecified
	RegisterPartFieldPartEnumUnspecified RegisterPartFieldPartEnumType = 0xffffffff

	RegisterPartFieldPartShift = 0
	RegisterPartFieldPartMask  = 0xffffffff
)

// GetPart Part code
func (r *RegisterPartType) GetPart() RegisterPartFieldPartEnumType {
	return RegisterPartFieldPartEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPartFieldPartMask) >> RegisterPartFieldPartShift)
}

// RegisterVariantType Build code (hardware version and production configuration)
type RegisterVariantType uint32

func (r *RegisterVariantType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVariantType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVariantType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVariantType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVariantType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterVariantFieldVariantEnumType uint32

const (
	// RegisterVariantFieldVariantEnumAaaa AAAA
	RegisterVariantFieldVariantEnumAaaa RegisterVariantFieldVariantEnumType = 0x41414141

	// RegisterVariantFieldVariantEnumBaaa BAAA
	RegisterVariantFieldVariantEnumBaaa RegisterVariantFieldVariantEnumType = 0x42414141

	// RegisterVariantFieldVariantEnumCaaa CAAA
	RegisterVariantFieldVariantEnumCaaa RegisterVariantFieldVariantEnumType = 0x43414141

	// RegisterVariantFieldVariantEnumAaba AABA
	RegisterVariantFieldVariantEnumAaba RegisterVariantFieldVariantEnumType = 0x41414241

	// RegisterVariantFieldVariantEnumAabb AABB
	RegisterVariantFieldVariantEnumAabb RegisterVariantFieldVariantEnumType = 0x41414242

	// RegisterVariantFieldVariantEnumAaca AACA
	RegisterVariantFieldVariantEnumAaca RegisterVariantFieldVariantEnumType = 0x41414341

	// RegisterVariantFieldVariantEnumAaab AAAB
	RegisterVariantFieldVariantEnumAaab RegisterVariantFieldVariantEnumType = 0x41414142

	// RegisterVariantFieldVariantEnumAac0 AAC0
	RegisterVariantFieldVariantEnumAac0 RegisterVariantFieldVariantEnumType = 0x41414330

	// RegisterVariantFieldVariantEnumAada AADA
	RegisterVariantFieldVariantEnumAada RegisterVariantFieldVariantEnumType = 0x41414441

	// RegisterVariantFieldVariantEnumAad0 AAD0
	RegisterVariantFieldVariantEnumAad0 RegisterVariantFieldVariantEnumType = 0x41414430

	// RegisterVariantFieldVariantEnumAad1 AAD1
	RegisterVariantFieldVariantEnumAad1 RegisterVariantFieldVariantEnumType = 0x41414431

	// RegisterVariantFieldVariantEnumAaea AAEA
	RegisterVariantFieldVariantEnumAaea RegisterVariantFieldVariantEnumType = 0x41414541

	// RegisterVariantFieldVariantEnumUnspecified Unspecified
	RegisterVariantFieldVariantEnumUnspecified RegisterVariantFieldVariantEnumType = 0xffffffff

	RegisterVariantFieldVariantShift = 0
	RegisterVariantFieldVariantMask  = 0xffffffff
)

// GetVariant Build code (hardware version and production configuration). Encoded as ASCII.
func (r *RegisterVariantType) GetVariant() RegisterVariantFieldVariantEnumType {
	return RegisterVariantFieldVariantEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterVariantFieldVariantMask) >> RegisterVariantFieldVariantShift)
}

// RegisterPackageType Package option
type RegisterPackageType uint32

func (r *RegisterPackageType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPackageType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPackageType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPackageType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPackageType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPackageFieldPackageEnumType uint32

const (
	// RegisterPackageFieldPackageEnumQi QIxx - 7x7 73-pin aQFN
	RegisterPackageFieldPackageEnumQi RegisterPackageFieldPackageEnumType = 0x2004

	// RegisterPackageFieldPackageEnumCk CKxx - 3.544 x 3.607 WLCSP
	RegisterPackageFieldPackageEnumCk RegisterPackageFieldPackageEnumType = 0x2005

	// RegisterPackageFieldPackageEnumUnspecified Unspecified
	RegisterPackageFieldPackageEnumUnspecified RegisterPackageFieldPackageEnumType = 0xffffffff

	RegisterPackageFieldPackageShift = 0
	RegisterPackageFieldPackageMask  = 0xffffffff
)

// GetPackage Package option
func (r *RegisterPackageType) GetPackage() RegisterPackageFieldPackageEnumType {
	return RegisterPackageFieldPackageEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPackageFieldPackageMask) >> RegisterPackageFieldPackageShift)
}

// RegisterRamType RAM variant
type RegisterRamType uint32

func (r *RegisterRamType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRamType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRamType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRamType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRamType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterRamFieldRamEnumType uint32

const (
	// RegisterRamFieldRamEnumK16 16 kByte RAM
	RegisterRamFieldRamEnumK16 RegisterRamFieldRamEnumType = 0x10

	// RegisterRamFieldRamEnumK32 32 kByte RAM
	RegisterRamFieldRamEnumK32 RegisterRamFieldRamEnumType = 0x20

	// RegisterRamFieldRamEnumK64 64 kByte RAM
	RegisterRamFieldRamEnumK64 RegisterRamFieldRamEnumType = 0x40

	// RegisterRamFieldRamEnumK128 128 kByte RAM
	RegisterRamFieldRamEnumK128 RegisterRamFieldRamEnumType = 0x80

	// RegisterRamFieldRamEnumK256 256 kByte RAM
	RegisterRamFieldRamEnumK256 RegisterRamFieldRamEnumType = 0x100

	// RegisterRamFieldRamEnumUnspecified Unspecified
	RegisterRamFieldRamEnumUnspecified RegisterRamFieldRamEnumType = 0xffffffff

	RegisterRamFieldRamShift = 0
	RegisterRamFieldRamMask  = 0xffffffff
)

// GetRam RAM variant
func (r *RegisterRamType) GetRam() RegisterRamFieldRamEnumType {
	return RegisterRamFieldRamEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterRamFieldRamMask) >> RegisterRamFieldRamShift)
}

// RegisterFlashType Flash variant
type RegisterFlashType uint32

func (r *RegisterFlashType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterFlashFieldFlashEnumType uint32

const (
	// RegisterFlashFieldFlashEnumK128 128 kByte FLASH
	RegisterFlashFieldFlashEnumK128 RegisterFlashFieldFlashEnumType = 0x80

	// RegisterFlashFieldFlashEnumK256 256 kByte FLASH
	RegisterFlashFieldFlashEnumK256 RegisterFlashFieldFlashEnumType = 0x100

	// RegisterFlashFieldFlashEnumK512 512 kByte FLASH
	RegisterFlashFieldFlashEnumK512 RegisterFlashFieldFlashEnumType = 0x200

	// RegisterFlashFieldFlashEnumK1024 1 MByte FLASH
	RegisterFlashFieldFlashEnumK1024 RegisterFlashFieldFlashEnumType = 0x400

	// RegisterFlashFieldFlashEnumK2048 2 MByte FLASH
	RegisterFlashFieldFlashEnumK2048 RegisterFlashFieldFlashEnumType = 0x800

	// RegisterFlashFieldFlashEnumUnspecified Unspecified
	RegisterFlashFieldFlashEnumUnspecified RegisterFlashFieldFlashEnumType = 0xffffffff

	RegisterFlashFieldFlashShift = 0
	RegisterFlashFieldFlashMask  = 0xffffffff
)

// GetFlash Flash variant
func (r *RegisterFlashType) GetFlash() RegisterFlashFieldFlashEnumType {
	return RegisterFlashFieldFlashEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFlashFieldFlashMask) >> RegisterFlashFieldFlashShift)
}

// RegisterA0Type Slope definition A0
type RegisterA0Type uint32

func (r *RegisterA0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterA0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterA0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterA0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterA0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterA0FieldAShift = 0
	RegisterA0FieldAMask  = 0xfff
)

// GetA A (slope definition) register.
func (r *RegisterA0Type) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterA0FieldAMask) >> RegisterA0FieldAShift)
}

// RegisterA1Type Slope definition A1
type RegisterA1Type uint32

func (r *RegisterA1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterA1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterA1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterA1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterA1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterA1FieldAShift = 0
	RegisterA1FieldAMask  = 0xfff
)

// GetA A (slope definition) register.
func (r *RegisterA1Type) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterA1FieldAMask) >> RegisterA1FieldAShift)
}

// RegisterA2Type Slope definition A2
type RegisterA2Type uint32

func (r *RegisterA2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterA2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterA2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterA2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterA2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterA2FieldAShift = 0
	RegisterA2FieldAMask  = 0xfff
)

// GetA A (slope definition) register.
func (r *RegisterA2Type) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterA2FieldAMask) >> RegisterA2FieldAShift)
}

// RegisterA3Type Slope definition A3
type RegisterA3Type uint32

func (r *RegisterA3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterA3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterA3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterA3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterA3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterA3FieldAShift = 0
	RegisterA3FieldAMask  = 0xfff
)

// GetA A (slope definition) register.
func (r *RegisterA3Type) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterA3FieldAMask) >> RegisterA3FieldAShift)
}

// RegisterA4Type Slope definition A4
type RegisterA4Type uint32

func (r *RegisterA4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterA4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterA4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterA4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterA4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterA4FieldAShift = 0
	RegisterA4FieldAMask  = 0xfff
)

// GetA A (slope definition) register.
func (r *RegisterA4Type) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterA4FieldAMask) >> RegisterA4FieldAShift)
}

// RegisterA5Type Slope definition A5
type RegisterA5Type uint32

func (r *RegisterA5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterA5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterA5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterA5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterA5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterA5FieldAShift = 0
	RegisterA5FieldAMask  = 0xfff
)

// GetA A (slope definition) register.
func (r *RegisterA5Type) GetA() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterA5FieldAMask) >> RegisterA5FieldAShift)
}

// RegisterB0Type Y-intercept B0
type RegisterB0Type uint32

func (r *RegisterB0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterB0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterB0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterB0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterB0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterB0FieldBShift = 0
	RegisterB0FieldBMask  = 0x3fff
)

// GetB B (y-intercept)
func (r *RegisterB0Type) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterB0FieldBMask) >> RegisterB0FieldBShift)
}

// RegisterB1Type Y-intercept B1
type RegisterB1Type uint32

func (r *RegisterB1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterB1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterB1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterB1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterB1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterB1FieldBShift = 0
	RegisterB1FieldBMask  = 0x3fff
)

// GetB B (y-intercept)
func (r *RegisterB1Type) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterB1FieldBMask) >> RegisterB1FieldBShift)
}

// RegisterB2Type Y-intercept B2
type RegisterB2Type uint32

func (r *RegisterB2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterB2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterB2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterB2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterB2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterB2FieldBShift = 0
	RegisterB2FieldBMask  = 0x3fff
)

// GetB B (y-intercept)
func (r *RegisterB2Type) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterB2FieldBMask) >> RegisterB2FieldBShift)
}

// RegisterB3Type Y-intercept B3
type RegisterB3Type uint32

func (r *RegisterB3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterB3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterB3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterB3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterB3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterB3FieldBShift = 0
	RegisterB3FieldBMask  = 0x3fff
)

// GetB B (y-intercept)
func (r *RegisterB3Type) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterB3FieldBMask) >> RegisterB3FieldBShift)
}

// RegisterB4Type Y-intercept B4
type RegisterB4Type uint32

func (r *RegisterB4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterB4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterB4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterB4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterB4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterB4FieldBShift = 0
	RegisterB4FieldBMask  = 0x3fff
)

// GetB B (y-intercept)
func (r *RegisterB4Type) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterB4FieldBMask) >> RegisterB4FieldBShift)
}

// RegisterB5Type Y-intercept B5
type RegisterB5Type uint32

func (r *RegisterB5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterB5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterB5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterB5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterB5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterB5FieldBShift = 0
	RegisterB5FieldBMask  = 0x3fff
)

// GetB B (y-intercept)
func (r *RegisterB5Type) GetB() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterB5FieldBMask) >> RegisterB5FieldBShift)
}

// RegisterT0Type Segment end T0
type RegisterT0Type uint32

func (r *RegisterT0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT0FieldTShift = 0
	RegisterT0FieldTMask  = 0xff
)

// GetT T (segment end) register
func (r *RegisterT0Type) GetT() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterT0FieldTMask) >> RegisterT0FieldTShift)
}

// RegisterT1Type Segment end T1
type RegisterT1Type uint32

func (r *RegisterT1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT1FieldTShift = 0
	RegisterT1FieldTMask  = 0xff
)

// GetT T (segment end) register
func (r *RegisterT1Type) GetT() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterT1FieldTMask) >> RegisterT1FieldTShift)
}

// RegisterT2Type Segment end T2
type RegisterT2Type uint32

func (r *RegisterT2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT2FieldTShift = 0
	RegisterT2FieldTMask  = 0xff
)

// GetT T (segment end) register
func (r *RegisterT2Type) GetT() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterT2FieldTMask) >> RegisterT2FieldTShift)
}

// RegisterT3Type Segment end T3
type RegisterT3Type uint32

func (r *RegisterT3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT3FieldTShift = 0
	RegisterT3FieldTMask  = 0xff
)

// GetT T (segment end) register
func (r *RegisterT3Type) GetT() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterT3FieldTMask) >> RegisterT3FieldTShift)
}

// RegisterT4Type Segment end T4
type RegisterT4Type uint32

func (r *RegisterT4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterT4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterT4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterT4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterT4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterT4FieldTShift = 0
	RegisterT4FieldTMask  = 0xff
)

// GetT T (segment end) register
func (r *RegisterT4Type) GetT() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterT4FieldTMask) >> RegisterT4FieldTShift)
}

// RegisterTagheader0Type Default header for NFC tag. Software can read these values to populate NFCID1_3RD_LAST, NFCID1_2ND_LAST, and NFCID1_LAST.
type RegisterTagheader0Type uint32

func (r *RegisterTagheader0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTagheader0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTagheader0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTagheader0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTagheader0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTagheader0FieldMfgidShift = 0
	RegisterTagheader0FieldMfgidMask  = 0xff
)

// GetMfgid Default Manufacturer ID: Nordic Semiconductor ASA has ICM 0x5F
func (r *RegisterTagheader0Type) GetMfgid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTagheader0FieldMfgidMask) >> RegisterTagheader0FieldMfgidShift)
}

const (
	RegisterTagheader0FieldUd1Shift = 8
	RegisterTagheader0FieldUd1Mask  = 0xff00
)

// GetUd1 Unique identifier byte 1
func (r *RegisterTagheader0Type) GetUd1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTagheader0FieldUd1Mask) >> RegisterTagheader0FieldUd1Shift)
}

const (
	RegisterTagheader0FieldUd2Shift = 16
	RegisterTagheader0FieldUd2Mask  = 0xff0000
)

// GetUd2 Unique identifier byte 2
func (r *RegisterTagheader0Type) GetUd2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTagheader0FieldUd2Mask) >> RegisterTagheader0FieldUd2Shift)
}

const (
	RegisterTagheader0FieldUd3Shift = 24
	RegisterTagheader0FieldUd3Mask  = 0xff000000
)

// GetUd3 Unique identifier byte 3
func (r *RegisterTagheader0Type) GetUd3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTagheader0FieldUd3Mask) >> RegisterTagheader0FieldUd3Shift)
}

// RegisterTagheader1Type Default header for NFC tag. Software can read these values to populate NFCID1_3RD_LAST, NFCID1_2ND_LAST, and NFCID1_LAST.
type RegisterTagheader1Type uint32

func (r *RegisterTagheader1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTagheader1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTagheader1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTagheader1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTagheader1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTagheader1FieldUd4Shift = 0
	RegisterTagheader1FieldUd4Mask  = 0xff
)

// GetUd4 Unique identifier byte 4
func (r *RegisterTagheader1Type) GetUd4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTagheader1FieldUd4Mask) >> RegisterTagheader1FieldUd4Shift)
}

const (
	RegisterTagheader1FieldUd5Shift = 8
	RegisterTagheader1FieldUd5Mask  = 0xff00
)

// GetUd5 Unique identifier byte 5
func (r *RegisterTagheader1Type) GetUd5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTagheader1FieldUd5Mask) >> RegisterTagheader1FieldUd5Shift)
}

const (
	RegisterTagheader1FieldUd6Shift = 16
	RegisterTagheader1FieldUd6Mask  = 0xff0000
)

// GetUd6 Unique identifier byte 6
func (r *RegisterTagheader1Type) GetUd6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTagheader1FieldUd6Mask) >> RegisterTagheader1FieldUd6Shift)
}

const (
	RegisterTagheader1FieldUd7Shift = 24
	RegisterTagheader1FieldUd7Mask  = 0xff000000
)

// GetUd7 Unique identifier byte 7
func (r *RegisterTagheader1Type) GetUd7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTagheader1FieldUd7Mask) >> RegisterTagheader1FieldUd7Shift)
}

// RegisterTagheader2Type Default header for NFC tag. Software can read these values to populate NFCID1_3RD_LAST, NFCID1_2ND_LAST, and NFCID1_LAST.
type RegisterTagheader2Type uint32

func (r *RegisterTagheader2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTagheader2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTagheader2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTagheader2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTagheader2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTagheader2FieldUd8Shift = 0
	RegisterTagheader2FieldUd8Mask  = 0xff
)

// GetUd8 Unique identifier byte 8
func (r *RegisterTagheader2Type) GetUd8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTagheader2FieldUd8Mask) >> RegisterTagheader2FieldUd8Shift)
}

const (
	RegisterTagheader2FieldUd9Shift = 8
	RegisterTagheader2FieldUd9Mask  = 0xff00
)

// GetUd9 Unique identifier byte 9
func (r *RegisterTagheader2Type) GetUd9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTagheader2FieldUd9Mask) >> RegisterTagheader2FieldUd9Shift)
}

const (
	RegisterTagheader2FieldUd10Shift = 16
	RegisterTagheader2FieldUd10Mask  = 0xff0000
)

// GetUd10 Unique identifier byte 10
func (r *RegisterTagheader2Type) GetUd10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTagheader2FieldUd10Mask) >> RegisterTagheader2FieldUd10Shift)
}

const (
	RegisterTagheader2FieldUd11Shift = 24
	RegisterTagheader2FieldUd11Mask  = 0xff000000
)

// GetUd11 Unique identifier byte 11
func (r *RegisterTagheader2Type) GetUd11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTagheader2FieldUd11Mask) >> RegisterTagheader2FieldUd11Shift)
}

// RegisterTagheader3Type Default header for NFC tag. Software can read these values to populate NFCID1_3RD_LAST, NFCID1_2ND_LAST, and NFCID1_LAST.
type RegisterTagheader3Type uint32

func (r *RegisterTagheader3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTagheader3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTagheader3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTagheader3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTagheader3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTagheader3FieldUd12Shift = 0
	RegisterTagheader3FieldUd12Mask  = 0xff
)

// GetUd12 Unique identifier byte 12
func (r *RegisterTagheader3Type) GetUd12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTagheader3FieldUd12Mask) >> RegisterTagheader3FieldUd12Shift)
}

const (
	RegisterTagheader3FieldUd13Shift = 8
	RegisterTagheader3FieldUd13Mask  = 0xff00
)

// GetUd13 Unique identifier byte 13
func (r *RegisterTagheader3Type) GetUd13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTagheader3FieldUd13Mask) >> RegisterTagheader3FieldUd13Shift)
}

const (
	RegisterTagheader3FieldUd14Shift = 16
	RegisterTagheader3FieldUd14Mask  = 0xff0000
)

// GetUd14 Unique identifier byte 14
func (r *RegisterTagheader3Type) GetUd14() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTagheader3FieldUd14Mask) >> RegisterTagheader3FieldUd14Shift)
}

const (
	RegisterTagheader3FieldUd15Shift = 24
	RegisterTagheader3FieldUd15Mask  = 0xff000000
)

// GetUd15 Unique identifier byte 15
func (r *RegisterTagheader3Type) GetUd15() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTagheader3FieldUd15Mask) >> RegisterTagheader3FieldUd15Shift)
}

// RegisterBytesType Amount of bytes for the required entropy bits
type RegisterBytesType uint32

func (r *RegisterBytesType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBytesType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBytesType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBytesType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBytesType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBytesFieldBytesShift = 0
	RegisterBytesFieldBytesMask  = 0xffffffff
)

// GetBytes Amount of bytes for the required entropy bits
func (r *RegisterBytesType) GetBytes() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBytesFieldBytesMask) >> RegisterBytesFieldBytesShift)
}

// RegisterRccutoffType Repetition counter cutoff
type RegisterRccutoffType uint32

func (r *RegisterRccutoffType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRccutoffType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRccutoffType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRccutoffType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRccutoffType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRccutoffFieldRccutoffShift = 0
	RegisterRccutoffFieldRccutoffMask  = 0xffffffff
)

// GetRccutoff Repetition counter cutoff
func (r *RegisterRccutoffType) GetRccutoff() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRccutoffFieldRccutoffMask) >> RegisterRccutoffFieldRccutoffShift)
}

// RegisterApcutoffType Adaptive proportion cutoff
type RegisterApcutoffType uint32

func (r *RegisterApcutoffType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApcutoffType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApcutoffType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApcutoffType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApcutoffType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApcutoffFieldApcutoffShift = 0
	RegisterApcutoffFieldApcutoffMask  = 0xffffffff
)

// GetApcutoff Adaptive proportion cutoff
func (r *RegisterApcutoffType) GetApcutoff() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterApcutoffFieldApcutoffMask) >> RegisterApcutoffFieldApcutoffShift)
}

// RegisterStartupType Amount of bytes for the startup tests
type RegisterStartupType uint32

func (r *RegisterStartupType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStartupType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStartupType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStartupType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStartupType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStartupFieldStartupShift = 0
	RegisterStartupFieldStartupMask  = 0xffffffff
)

// GetStartup Amount of bytes for the startup tests
func (r *RegisterStartupType) GetStartup() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterStartupFieldStartupMask) >> RegisterStartupFieldStartupShift)
}

// RegisterRosc1Type Sample count for ring oscillator 1
type RegisterRosc1Type uint32

func (r *RegisterRosc1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRosc1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRosc1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRosc1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRosc1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRosc1FieldRosc1Shift = 0
	RegisterRosc1FieldRosc1Mask  = 0xffffffff
)

// GetRosc1 Sample count for ring oscillator 1
func (r *RegisterRosc1Type) GetRosc1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRosc1FieldRosc1Mask) >> RegisterRosc1FieldRosc1Shift)
}

// RegisterRosc2Type Sample count for ring oscillator 2
type RegisterRosc2Type uint32

func (r *RegisterRosc2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRosc2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRosc2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRosc2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRosc2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRosc2FieldRosc2Shift = 0
	RegisterRosc2FieldRosc2Mask  = 0xffffffff
)

// GetRosc2 Sample count for ring oscillator 2
func (r *RegisterRosc2Type) GetRosc2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRosc2FieldRosc2Mask) >> RegisterRosc2FieldRosc2Shift)
}

// RegisterRosc3Type Sample count for ring oscillator 3
type RegisterRosc3Type uint32

func (r *RegisterRosc3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRosc3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRosc3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRosc3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRosc3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRosc3FieldRosc3Shift = 0
	RegisterRosc3FieldRosc3Mask  = 0xffffffff
)

// GetRosc3 Sample count for ring oscillator 3
func (r *RegisterRosc3Type) GetRosc3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRosc3FieldRosc3Mask) >> RegisterRosc3FieldRosc3Shift)
}

// RegisterRosc4Type Sample count for ring oscillator 4
type RegisterRosc4Type uint32

func (r *RegisterRosc4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRosc4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRosc4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRosc4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRosc4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRosc4FieldRosc4Shift = 0
	RegisterRosc4FieldRosc4Mask  = 0xffffffff
)

// GetRosc4 Sample count for ring oscillator 4
func (r *RegisterRosc4Type) GetRosc4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRosc4FieldRosc4Mask) >> RegisterRosc4FieldRosc4Shift)
}
