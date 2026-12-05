//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package otp_data

import (
	"unsafe"
	"volatile"
)

var (
	OtpData = (*_otpData)(unsafe.Pointer(uintptr(0x40130000)))
)

type _otpData struct {
	Chipid0                RegisterChipid0Type
	Chipid1                RegisterChipid1Type
	Chipid2                RegisterChipid2Type
	Chipid3                RegisterChipid3Type
	Randid0                RegisterRandid0Type
	Randid1                RegisterRandid1Type
	Randid2                RegisterRandid2Type
	Randid3                RegisterRandid3Type
	Randid4                RegisterRandid4Type
	Randid5                RegisterRandid5Type
	Randid6                RegisterRandid6Type
	Randid7                RegisterRandid7Type
	_                      [8]byte
	Rosccalib              RegisterRosccalibType
	Lposccalib             RegisterLposccalibType
	_                      [12]byte
	Numgpios               RegisterNumgpiosType
	_                      [58]byte
	Infocrc0               RegisterInfocrc0Type
	Infocrc1               RegisterInfocrc1Type
	_                      [56]byte
	Flashdevinfo           RegisterFlashdevinfoType
	Flashpartitionslotsize RegisterFlashpartitionslotsizeType
	Bootselledcfg          RegisterBootselledcfgType
	Bootselpllcfg          RegisterBootselpllcfgType
	Bootselxosccfg         RegisterBootselxosccfgType
	_                      [6]byte
	Usbwhitelabeladdr      RegisterUsbwhitelabeladdrType
	_                      [2]byte
	Otpbootsrc             RegisterOtpbootsrcType
	Otpbootlen             RegisterOtpbootlenType
	Otpbootdst0            RegisterOtpbootdst0Type
	Otpbootdst1            RegisterOtpbootdst1Type
	Mac0                   RegisterMac0Type
	Mac1                   RegisterMac1Type
	Mac2                   RegisterMac2Type
	_                      [54]byte
	Bootkey00              RegisterBootkey00Type
	Bootkey01              RegisterBootkey01Type
	Bootkey02              RegisterBootkey02Type
	Bootkey03              RegisterBootkey03Type
	Bootkey04              RegisterBootkey04Type
	Bootkey05              RegisterBootkey05Type
	Bootkey06              RegisterBootkey06Type
	Bootkey07              RegisterBootkey07Type
	Bootkey08              RegisterBootkey08Type
	Bootkey09              RegisterBootkey09Type
	Bootkey010             RegisterBootkey010Type
	Bootkey011             RegisterBootkey011Type
	Bootkey012             RegisterBootkey012Type
	Bootkey013             RegisterBootkey013Type
	Bootkey014             RegisterBootkey014Type
	Bootkey015             RegisterBootkey015Type
	Bootkey10              RegisterBootkey10Type
	Bootkey11              RegisterBootkey11Type
	Bootkey12              RegisterBootkey12Type
	Bootkey13              RegisterBootkey13Type
	Bootkey14              RegisterBootkey14Type
	Bootkey15              RegisterBootkey15Type
	Bootkey16              RegisterBootkey16Type
	Bootkey17              RegisterBootkey17Type
	Bootkey18              RegisterBootkey18Type
	Bootkey19              RegisterBootkey19Type
	Bootkey110             RegisterBootkey110Type
	Bootkey111             RegisterBootkey111Type
	Bootkey112             RegisterBootkey112Type
	Bootkey113             RegisterBootkey113Type
	Bootkey114             RegisterBootkey114Type
	Bootkey115             RegisterBootkey115Type
	Bootkey20              RegisterBootkey20Type
	Bootkey21              RegisterBootkey21Type
	Bootkey22              RegisterBootkey22Type
	Bootkey23              RegisterBootkey23Type
	Bootkey24              RegisterBootkey24Type
	Bootkey25              RegisterBootkey25Type
	Bootkey26              RegisterBootkey26Type
	Bootkey27              RegisterBootkey27Type
	Bootkey28              RegisterBootkey28Type
	Bootkey29              RegisterBootkey29Type
	Bootkey210             RegisterBootkey210Type
	Bootkey211             RegisterBootkey211Type
	Bootkey212             RegisterBootkey212Type
	Bootkey213             RegisterBootkey213Type
	Bootkey214             RegisterBootkey214Type
	Bootkey215             RegisterBootkey215Type
	Bootkey30              RegisterBootkey30Type
	Bootkey31              RegisterBootkey31Type
	Bootkey32              RegisterBootkey32Type
	Bootkey33              RegisterBootkey33Type
	Bootkey34              RegisterBootkey34Type
	Bootkey35              RegisterBootkey35Type
	Bootkey36              RegisterBootkey36Type
	Bootkey37              RegisterBootkey37Type
	Bootkey38              RegisterBootkey38Type
	Bootkey39              RegisterBootkey39Type
	Bootkey310             RegisterBootkey310Type
	Bootkey311             RegisterBootkey311Type
	Bootkey312             RegisterBootkey312Type
	Bootkey313             RegisterBootkey313Type
	Bootkey314             RegisterBootkey314Type
	Bootkey315             RegisterBootkey315Type
	_                      [7440]byte
	Key10                  RegisterKey10Type
	Key11                  RegisterKey11Type
	Key12                  RegisterKey12Type
	Key13                  RegisterKey13Type
	Key14                  RegisterKey14Type
	Key15                  RegisterKey15Type
	Key16                  RegisterKey16Type
	Key17                  RegisterKey17Type
	Key20                  RegisterKey20Type
	Key21                  RegisterKey21Type
	Key22                  RegisterKey22Type
	Key23                  RegisterKey23Type
	Key24                  RegisterKey24Type
	Key25                  RegisterKey25Type
	Key26                  RegisterKey26Type
	Key27                  RegisterKey27Type
	Key30                  RegisterKey30Type
	Key31                  RegisterKey31Type
	Key32                  RegisterKey32Type
	Key33                  RegisterKey33Type
	Key34                  RegisterKey34Type
	Key35                  RegisterKey35Type
	Key36                  RegisterKey36Type
	Key37                  RegisterKey37Type
	Key40                  RegisterKey40Type
	Key41                  RegisterKey41Type
	Key42                  RegisterKey42Type
	Key43                  RegisterKey43Type
	Key44                  RegisterKey44Type
	Key45                  RegisterKey45Type
	Key46                  RegisterKey46Type
	Key47                  RegisterKey47Type
	Key50                  RegisterKey50Type
	Key51                  RegisterKey51Type
	Key52                  RegisterKey52Type
	Key53                  RegisterKey53Type
	Key54                  RegisterKey54Type
	Key55                  RegisterKey55Type
	Key56                  RegisterKey56Type
	Key57                  RegisterKey57Type
	Key60                  RegisterKey60Type
	Key61                  RegisterKey61Type
	Key62                  RegisterKey62Type
	Key63                  RegisterKey63Type
	Key64                  RegisterKey64Type
	Key65                  RegisterKey65Type
	Key66                  RegisterKey66Type
	Key67                  RegisterKey67Type
}

// RegisterChipid0Type Bits 15:0 of public device ID. (ECC) The CHIPID0..3 rows contain a 64-bit random identifier for this chip, which can be read from the USB bootloader PICOBOOT interface or from the get_sys_info ROM API. The number of random bits makes the occurrence of twins exceedingly unlikely: for example, a fleet of a hundred million devices has a 99.97% probability of no twinned IDs. This is estimated to be lower than the occurrence of process errors in the assignment of sequential random IDs, and for practical purposes CHIPID may be treated as unique.
type RegisterChipid0Type uint16

func (r *RegisterChipid0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterChipid0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterChipid0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterChipid0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterChipid0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterChipid0FieldChipid0Shift = 0
	RegisterChipid0FieldChipid0Mask  = 0xffff
)

func (r *RegisterChipid0Type) GetChipid0() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterChipid0FieldChipid0Mask) >> RegisterChipid0FieldChipid0Shift)
}

// RegisterChipid1Type Bits 31:16 of public device ID (ECC)
type RegisterChipid1Type uint16

func (r *RegisterChipid1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterChipid1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterChipid1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterChipid1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterChipid1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterChipid1FieldChipid1Shift = 0
	RegisterChipid1FieldChipid1Mask  = 0xffff
)

func (r *RegisterChipid1Type) GetChipid1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterChipid1FieldChipid1Mask) >> RegisterChipid1FieldChipid1Shift)
}

// RegisterChipid2Type Bits 47:32 of public device ID (ECC)
type RegisterChipid2Type uint16

func (r *RegisterChipid2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterChipid2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterChipid2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterChipid2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterChipid2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterChipid2FieldChipid2Shift = 0
	RegisterChipid2FieldChipid2Mask  = 0xffff
)

func (r *RegisterChipid2Type) GetChipid2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterChipid2FieldChipid2Mask) >> RegisterChipid2FieldChipid2Shift)
}

// RegisterChipid3Type Bits 63:48 of public device ID (ECC)
type RegisterChipid3Type uint16

func (r *RegisterChipid3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterChipid3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterChipid3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterChipid3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterChipid3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterChipid3FieldChipid3Shift = 0
	RegisterChipid3FieldChipid3Mask  = 0xffff
)

func (r *RegisterChipid3Type) GetChipid3() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterChipid3FieldChipid3Mask) >> RegisterChipid3FieldChipid3Shift)
}

// RegisterRandid0Type Bits 15:0 of private per-device random number (ECC) The RANDID0..7 rows form a 128-bit random number generated during device test. This ID is not exposed through the USB PICOBOOT GET_INFO command or the ROM `get_sys_info()` API. However note that the USB PICOBOOT OTP access point can read the entirety of page 0, so this value is not meaningfully private unless the USB PICOBOOT interface is disabled via the DISABLE_BOOTSEL_USB_PICOBOOT_IFC flag in BOOT_FLAGS0.
type RegisterRandid0Type uint16

func (r *RegisterRandid0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterRandid0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterRandid0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterRandid0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterRandid0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterRandid0FieldRandid0Shift = 0
	RegisterRandid0FieldRandid0Mask  = 0xffff
)

func (r *RegisterRandid0Type) GetRandid0() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterRandid0FieldRandid0Mask) >> RegisterRandid0FieldRandid0Shift)
}

// RegisterRandid1Type Bits 31:16 of private per-device random number (ECC)
type RegisterRandid1Type uint16

func (r *RegisterRandid1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterRandid1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterRandid1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterRandid1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterRandid1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterRandid1FieldRandid1Shift = 0
	RegisterRandid1FieldRandid1Mask  = 0xffff
)

func (r *RegisterRandid1Type) GetRandid1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterRandid1FieldRandid1Mask) >> RegisterRandid1FieldRandid1Shift)
}

// RegisterRandid2Type Bits 47:32 of private per-device random number (ECC)
type RegisterRandid2Type uint16

func (r *RegisterRandid2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterRandid2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterRandid2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterRandid2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterRandid2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterRandid2FieldRandid2Shift = 0
	RegisterRandid2FieldRandid2Mask  = 0xffff
)

func (r *RegisterRandid2Type) GetRandid2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterRandid2FieldRandid2Mask) >> RegisterRandid2FieldRandid2Shift)
}

// RegisterRandid3Type Bits 63:48 of private per-device random number (ECC)
type RegisterRandid3Type uint16

func (r *RegisterRandid3Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterRandid3Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterRandid3Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterRandid3Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterRandid3Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterRandid3FieldRandid3Shift = 0
	RegisterRandid3FieldRandid3Mask  = 0xffff
)

func (r *RegisterRandid3Type) GetRandid3() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterRandid3FieldRandid3Mask) >> RegisterRandid3FieldRandid3Shift)
}

// RegisterRandid4Type Bits 79:64 of private per-device random number (ECC)
type RegisterRandid4Type uint16

func (r *RegisterRandid4Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterRandid4Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterRandid4Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterRandid4Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterRandid4Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterRandid4FieldRandid4Shift = 0
	RegisterRandid4FieldRandid4Mask  = 0xffff
)

func (r *RegisterRandid4Type) GetRandid4() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterRandid4FieldRandid4Mask) >> RegisterRandid4FieldRandid4Shift)
}

// RegisterRandid5Type Bits 95:80 of private per-device random number (ECC)
type RegisterRandid5Type uint16

func (r *RegisterRandid5Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterRandid5Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterRandid5Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterRandid5Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterRandid5Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterRandid5FieldRandid5Shift = 0
	RegisterRandid5FieldRandid5Mask  = 0xffff
)

func (r *RegisterRandid5Type) GetRandid5() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterRandid5FieldRandid5Mask) >> RegisterRandid5FieldRandid5Shift)
}

// RegisterRandid6Type Bits 111:96 of private per-device random number (ECC)
type RegisterRandid6Type uint16

func (r *RegisterRandid6Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterRandid6Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterRandid6Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterRandid6Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterRandid6Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterRandid6FieldRandid6Shift = 0
	RegisterRandid6FieldRandid6Mask  = 0xffff
)

func (r *RegisterRandid6Type) GetRandid6() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterRandid6FieldRandid6Mask) >> RegisterRandid6FieldRandid6Shift)
}

// RegisterRandid7Type Bits 127:112 of private per-device random number (ECC)
type RegisterRandid7Type uint16

func (r *RegisterRandid7Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterRandid7Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterRandid7Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterRandid7Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterRandid7Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterRandid7FieldRandid7Shift = 0
	RegisterRandid7FieldRandid7Mask  = 0xffff
)

func (r *RegisterRandid7Type) GetRandid7() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterRandid7FieldRandid7Mask) >> RegisterRandid7FieldRandid7Shift)
}

// RegisterRosccalibType Ring oscillator frequency in kHz, measured during manufacturing (ECC) This is measured at 1.1 V, at room temperature, with the ROSC configuration registers in their reset state.
type RegisterRosccalibType uint16

func (r *RegisterRosccalibType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterRosccalibType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterRosccalibType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterRosccalibType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterRosccalibType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterRosccalibFieldRosccalibShift = 0
	RegisterRosccalibFieldRosccalibMask  = 0xffff
)

func (r *RegisterRosccalibType) GetRosccalib() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterRosccalibFieldRosccalibMask) >> RegisterRosccalibFieldRosccalibShift)
}

// RegisterLposccalibType Low-power oscillator frequency in Hz, measured during manufacturing (ECC) This is measured at 1.1V, at room temperature, with the LPOSC trim register in its reset state.
type RegisterLposccalibType uint16

func (r *RegisterLposccalibType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterLposccalibType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterLposccalibType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterLposccalibType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterLposccalibType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterLposccalibFieldLposccalibShift = 0
	RegisterLposccalibFieldLposccalibMask  = 0xffff
)

func (r *RegisterLposccalibType) GetLposccalib() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterLposccalibFieldLposccalibMask) >> RegisterLposccalibFieldLposccalibShift)
}

// RegisterNumgpiosType The number of main user GPIOs (bank 0). Should read 48 in the QFN80 package, and 30 in the QFN60 package. (ECC)
type RegisterNumgpiosType uint16

func (r *RegisterNumgpiosType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterNumgpiosType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterNumgpiosType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterNumgpiosType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterNumgpiosType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterNumgpiosFieldNumgpiosShift = 0
	RegisterNumgpiosFieldNumgpiosMask  = 0xff
)

func (r *RegisterNumgpiosType) GetNumgpios() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterNumgpiosFieldNumgpiosMask) >> RegisterNumgpiosFieldNumgpiosShift)
}

// RegisterInfocrc0Type Lower 16 bits of CRC32 of OTP addresses 0x00 through 0x6b (polynomial 0x4c11db7, input reflected, output reflected, seed all-ones, final XOR all-ones) (ECC)
type RegisterInfocrc0Type uint16

func (r *RegisterInfocrc0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterInfocrc0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterInfocrc0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterInfocrc0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterInfocrc0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterInfocrc0FieldInfocrc0Shift = 0
	RegisterInfocrc0FieldInfocrc0Mask  = 0xffff
)

func (r *RegisterInfocrc0Type) GetInfocrc0() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterInfocrc0FieldInfocrc0Mask) >> RegisterInfocrc0FieldInfocrc0Shift)
}

// RegisterInfocrc1Type Upper 16 bits of CRC32 of OTP addresses 0x00 through 0x6b (ECC)
type RegisterInfocrc1Type uint16

func (r *RegisterInfocrc1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterInfocrc1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterInfocrc1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterInfocrc1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterInfocrc1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterInfocrc1FieldInfocrc1Shift = 0
	RegisterInfocrc1FieldInfocrc1Mask  = 0xffff
)

func (r *RegisterInfocrc1Type) GetInfocrc1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterInfocrc1FieldInfocrc1Mask) >> RegisterInfocrc1FieldInfocrc1Shift)
}

// RegisterFlashdevinfoType Stores information about external flash device(s). (ECC) Assumed to be valid if BOOT_FLAGS0_FLASH_DEVINFO_ENABLE is set.
type RegisterFlashdevinfoType uint16

func (r *RegisterFlashdevinfoType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterFlashdevinfoType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterFlashdevinfoType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterFlashdevinfoType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterFlashdevinfoType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterFlashdevinfoFieldCs1gpioShift = 0
	RegisterFlashdevinfoFieldCs1gpioMask  = 0x3f
)

// GetCs1gpio Indicate a GPIO number to be used for the secondary flash chip select (CS1), which selects the external QSPI device mapped at system addresses 0x11000000 through 0x11ffffff. There is no such configuration for CS0, as the primary chip select has a dedicated pin. On RP2350 the permissible GPIO numbers are 0, 8, 19 and 47. Ignored if CS1_size is zero. If CS1_SIZE is nonzero, the bootrom will automatically configure this GPIO as a second chip select upon entering the flash boot path, or entering any other path that may use the QSPI flash interface, such as BOOTSEL mode (nsboot).
func (r *RegisterFlashdevinfoType) GetCs1gpio() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterFlashdevinfoFieldCs1gpioMask) >> RegisterFlashdevinfoFieldCs1gpioShift)
}

const (
	RegisterFlashdevinfoFieldD8herasesupportedShift = 7
	RegisterFlashdevinfoFieldD8herasesupportedMask  = 0x80
)

// GetD8herasesupported If true, all attached devices are assumed to support (or ignore, in the case of PSRAM) a block erase command with a command prefix of D8h, an erase size of 64 kiB, and a 24-bit address. Almost all 25-series flash devices support this command. If set, the bootrom will use the D8h erase command where it is able, to accelerate bulk erase operations. This makes flash programming faster. When BOOT_FLAGS0_FLASH_DEVINFO_ENABLE is not set, this field defaults to false.
func (r *RegisterFlashdevinfoType) GetD8herasesupported() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterFlashdevinfoFieldD8herasesupportedMask) != 0
}

type RegisterFlashdevinfoFieldCs0_sizeEnumType uint8

const (
	RegisterFlashdevinfoFieldCs0sizeEnumNone RegisterFlashdevinfoFieldCs0_sizeEnumType = 0x0
	RegisterFlashdevinfoFieldCs0sizeEnum8k   RegisterFlashdevinfoFieldCs0_sizeEnumType = 0x1
	RegisterFlashdevinfoFieldCs0sizeEnum16k  RegisterFlashdevinfoFieldCs0_sizeEnumType = 0x2
	RegisterFlashdevinfoFieldCs0sizeEnum32k  RegisterFlashdevinfoFieldCs0_sizeEnumType = 0x3
	RegisterFlashdevinfoFieldCs0sizeEnum64k  RegisterFlashdevinfoFieldCs0_sizeEnumType = 0x4
	RegisterFlashdevinfoFieldCs0sizeEnum128k RegisterFlashdevinfoFieldCs0_sizeEnumType = 0x5
	RegisterFlashdevinfoFieldCs0sizeEnum256k RegisterFlashdevinfoFieldCs0_sizeEnumType = 0x6
	RegisterFlashdevinfoFieldCs0sizeEnum512k RegisterFlashdevinfoFieldCs0_sizeEnumType = 0x7
	RegisterFlashdevinfoFieldCs0sizeEnum1m   RegisterFlashdevinfoFieldCs0_sizeEnumType = 0x8
	RegisterFlashdevinfoFieldCs0sizeEnum2m   RegisterFlashdevinfoFieldCs0_sizeEnumType = 0x9
	RegisterFlashdevinfoFieldCs0sizeEnum4m   RegisterFlashdevinfoFieldCs0_sizeEnumType = 0xa
	RegisterFlashdevinfoFieldCs0sizeEnum8m   RegisterFlashdevinfoFieldCs0_sizeEnumType = 0xb
	RegisterFlashdevinfoFieldCs0sizeEnum16m  RegisterFlashdevinfoFieldCs0_sizeEnumType = 0xc

	RegisterFlashdevinfoFieldCs0sizeShift = 8
	RegisterFlashdevinfoFieldCs0sizeMask  = 0xf00
)

// GetCs0size The size of the flash/PSRAM device on chip select 0 (addressable at 0x10000000 through 0x10ffffff). A value of zero is decoded as a size of zero (no device). Nonzero values are decoded as 4kiB << CS0_SIZE. For example, four megabytes is encoded with a CS0_SIZE value of 10, and 16 megabytes is encoded with a CS0_SIZE value of 12. When BOOT_FLAGS0_FLASH_DEVINFO_ENABLE is not set, a default of 12 (16 MiB) is used.
func (r *RegisterFlashdevinfoType) GetCs0size() RegisterFlashdevinfoFieldCs0_sizeEnumType {
	return RegisterFlashdevinfoFieldCs0_sizeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterFlashdevinfoFieldCs0sizeMask) >> RegisterFlashdevinfoFieldCs0sizeShift)
}

type RegisterFlashdevinfoFieldCs1_sizeEnumType uint8

const (
	RegisterFlashdevinfoFieldCs1sizeEnumNone RegisterFlashdevinfoFieldCs1_sizeEnumType = 0x0
	RegisterFlashdevinfoFieldCs1sizeEnum8k   RegisterFlashdevinfoFieldCs1_sizeEnumType = 0x1
	RegisterFlashdevinfoFieldCs1sizeEnum16k  RegisterFlashdevinfoFieldCs1_sizeEnumType = 0x2
	RegisterFlashdevinfoFieldCs1sizeEnum32k  RegisterFlashdevinfoFieldCs1_sizeEnumType = 0x3
	RegisterFlashdevinfoFieldCs1sizeEnum64k  RegisterFlashdevinfoFieldCs1_sizeEnumType = 0x4
	RegisterFlashdevinfoFieldCs1sizeEnum128k RegisterFlashdevinfoFieldCs1_sizeEnumType = 0x5
	RegisterFlashdevinfoFieldCs1sizeEnum256k RegisterFlashdevinfoFieldCs1_sizeEnumType = 0x6
	RegisterFlashdevinfoFieldCs1sizeEnum512k RegisterFlashdevinfoFieldCs1_sizeEnumType = 0x7
	RegisterFlashdevinfoFieldCs1sizeEnum1m   RegisterFlashdevinfoFieldCs1_sizeEnumType = 0x8
	RegisterFlashdevinfoFieldCs1sizeEnum2m   RegisterFlashdevinfoFieldCs1_sizeEnumType = 0x9
	RegisterFlashdevinfoFieldCs1sizeEnum4m   RegisterFlashdevinfoFieldCs1_sizeEnumType = 0xa
	RegisterFlashdevinfoFieldCs1sizeEnum8m   RegisterFlashdevinfoFieldCs1_sizeEnumType = 0xb
	RegisterFlashdevinfoFieldCs1sizeEnum16m  RegisterFlashdevinfoFieldCs1_sizeEnumType = 0xc

	RegisterFlashdevinfoFieldCs1sizeShift = 12
	RegisterFlashdevinfoFieldCs1sizeMask  = 0xf000
)

// GetCs1size The size of the flash/PSRAM device on chip select 1 (addressable at 0x11000000 through 0x11ffffff). A value of zero is decoded as a size of zero (no device). Nonzero values are decoded as 4kiB << CS1_SIZE. For example, four megabytes is encoded with a CS1_SIZE value of 10, and 16 megabytes is encoded with a CS1_SIZE value of 12. When BOOT_FLAGS0_FLASH_DEVINFO_ENABLE is not set, a default of zero is used.
func (r *RegisterFlashdevinfoType) GetCs1size() RegisterFlashdevinfoFieldCs1_sizeEnumType {
	return RegisterFlashdevinfoFieldCs1_sizeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterFlashdevinfoFieldCs1sizeMask) >> RegisterFlashdevinfoFieldCs1sizeShift)
}

// RegisterFlashpartitionslotsizeType Gap between partition table slot 0 and slot 1 at the start of flash (the default size is 4096 bytes) (ECC) Enabled by the OVERRIDE_FLASH_PARTITION_SLOT_SIZE bit in BOOT_FLAGS, the size is 4096 * (value + 1)
type RegisterFlashpartitionslotsizeType uint16

func (r *RegisterFlashpartitionslotsizeType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterFlashpartitionslotsizeType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterFlashpartitionslotsizeType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterFlashpartitionslotsizeType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterFlashpartitionslotsizeType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterFlashpartitionslotsizeFieldFlashpartitionslotsizeShift = 0
	RegisterFlashpartitionslotsizeFieldFlashpartitionslotsizeMask  = 0xffff
)

func (r *RegisterFlashpartitionslotsizeType) GetFlashpartitionslotsize() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterFlashpartitionslotsizeFieldFlashpartitionslotsizeMask) >> RegisterFlashpartitionslotsizeFieldFlashpartitionslotsizeShift)
}

// RegisterBootselledcfgType Pin configuration for LED status, used by USB bootloader. (ECC) Must be valid if BOOT_FLAGS0_ENABLE_BOOTSEL_LED is set.
type RegisterBootselledcfgType uint16

func (r *RegisterBootselledcfgType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootselledcfgType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootselledcfgType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootselledcfgType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootselledcfgType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootselledcfgFieldPinShift = 0
	RegisterBootselledcfgFieldPinMask  = 0x3f
)

// GetPin GPIO index to use for bootloader activity LED.
func (r *RegisterBootselledcfgType) GetPin() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterBootselledcfgFieldPinMask) >> RegisterBootselledcfgFieldPinShift)
}

const (
	RegisterBootselledcfgFieldActivelowShift = 8
	RegisterBootselledcfgFieldActivelowMask  = 0x100
)

// GetActivelow LED is active-low. (Default: active-high.)
func (r *RegisterBootselledcfgType) GetActivelow() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterBootselledcfgFieldActivelowMask) != 0
}

// RegisterBootselpllcfgType Optional PLL configuration for BOOTSEL mode. (ECC) This should be configured to produce an exact 48 MHz based on the crystal oscillator frequency. User mode software may also use this value to calculate the expected crystal frequency based on an assumed 48 MHz PLL output. If no configuration is given, the crystal is assumed to be 12 MHz. The PLL frequency can be calculated as: PLL out = (XOSC frequency / (REFDIV+1)) x FBDIV / (POSTDIV1 x POSTDIV2) Conversely the crystal frequency can be calculated as: XOSC frequency = 48 MHz x (REFDIV+1) x (POSTDIV1 x POSTDIV2) / FBDIV (Note the +1 on REFDIV is because the value stored in this OTP location is the actual divisor value minus one.) Used if and only if ENABLE_BOOTSEL_NON_DEFAULT_PLL_XOSC_CFG is set in BOOT_FLAGS0. That bit should be set only after this row and BOOTSEL_XOSC_CFG are both correctly programmed.
type RegisterBootselpllcfgType uint16

func (r *RegisterBootselpllcfgType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootselpllcfgType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootselpllcfgType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootselpllcfgType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootselpllcfgType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootselpllcfgFieldFbdivShift = 0
	RegisterBootselpllcfgFieldFbdivMask  = 0x1ff
)

// GetFbdiv PLL feedback divisor, in the range 16..320 inclusive.
func (r *RegisterBootselpllcfgType) GetFbdiv() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootselpllcfgFieldFbdivMask) >> RegisterBootselpllcfgFieldFbdivShift)
}

const (
	RegisterBootselpllcfgFieldPostdiv1Shift = 9
	RegisterBootselpllcfgFieldPostdiv1Mask  = 0xe00
)

// GetPostdiv1 PLL post-divide 1 divisor, in the range 1..7 inclusive.
func (r *RegisterBootselpllcfgType) GetPostdiv1() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterBootselpllcfgFieldPostdiv1Mask) >> RegisterBootselpllcfgFieldPostdiv1Shift)
}

const (
	RegisterBootselpllcfgFieldPostdiv2Shift = 12
	RegisterBootselpllcfgFieldPostdiv2Mask  = 0x7000
)

// GetPostdiv2 PLL post-divide 2 divisor, in the range 1..7 inclusive.
func (r *RegisterBootselpllcfgType) GetPostdiv2() uint8 {
	return uint8((volatile.LoadUint16((*uint16)(r)) & RegisterBootselpllcfgFieldPostdiv2Mask) >> RegisterBootselpllcfgFieldPostdiv2Shift)
}

const (
	RegisterBootselpllcfgFieldRefdivShift = 15
	RegisterBootselpllcfgFieldRefdivMask  = 0x8000
)

// GetRefdiv PLL reference divisor, minus one. Programming a value of 0 means a reference divisor of 1. Programming a value of 1 means a reference divisor of 2 (for exceptionally fast XIN inputs)
func (r *RegisterBootselpllcfgType) GetRefdiv() bool {
	return (volatile.LoadUint16((*uint16)(r)) & RegisterBootselpllcfgFieldRefdivMask) != 0
}

// RegisterBootselxosccfgType Non-default crystal oscillator configuration for the USB bootloader. (ECC) These values may also be used by user code configuring the crystal oscillator. Used if and only if ENABLE_BOOTSEL_NON_DEFAULT_PLL_XOSC_CFG is set in BOOT_FLAGS0. That bit should be set only after this row and BOOTSEL_PLL_CFG are both correctly programmed.
type RegisterBootselxosccfgType uint16

func (r *RegisterBootselxosccfgType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootselxosccfgType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootselxosccfgType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootselxosccfgType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootselxosccfgType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootselxosccfgFieldStartupShift = 0
	RegisterBootselxosccfgFieldStartupMask  = 0x3fff
)

// GetStartup Value of the XOSC_STARTUP register
func (r *RegisterBootselxosccfgType) GetStartup() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootselxosccfgFieldStartupMask) >> RegisterBootselxosccfgFieldStartupShift)
}

type RegisterBootselxosccfgFieldRangeEnumType uint8

const (
	RegisterBootselxosccfgFieldRangeEnum1_15mhz   RegisterBootselxosccfgFieldRangeEnumType = 0x0
	RegisterBootselxosccfgFieldRangeEnum10_30mhz  RegisterBootselxosccfgFieldRangeEnumType = 0x1
	RegisterBootselxosccfgFieldRangeEnum25_60mhz  RegisterBootselxosccfgFieldRangeEnumType = 0x2
	RegisterBootselxosccfgFieldRangeEnum40_100mhz RegisterBootselxosccfgFieldRangeEnumType = 0x3

	RegisterBootselxosccfgFieldRangeShift = 14
	RegisterBootselxosccfgFieldRangeMask  = 0xc000
)

// GetRange Value of the XOSC_CTRL_FREQ_RANGE register.
func (r *RegisterBootselxosccfgType) GetRange() RegisterBootselxosccfgFieldRangeEnumType {
	return RegisterBootselxosccfgFieldRangeEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterBootselxosccfgFieldRangeMask) >> RegisterBootselxosccfgFieldRangeShift)
}

// RegisterUsbwhitelabeladdrType Row index of the USB_WHITE_LABEL structure within OTP (ECC) The table has 16 rows, each of which are also ECC and marked valid by the corresponding valid bit in USB_BOOT_FLAGS (ECC). The entries are either _VALUEs where the 16 bit value is used as is, or _STRDEFs which acts as a pointers to a string value. The value stored in a _STRDEF is two separate bytes: The low seven bits of the first (LSB) byte indicates the number of characters in the string, and the top bit of the first (LSB) byte if set to indicate that each character in the string is two bytes (Unicode) versus one byte if unset. The second (MSB) byte represents the location of the string data, and is encoded as the number of rows from this USB_WHITE_LABEL_ADDR; i.e. the row of the start of the string is USB_WHITE_LABEL_ADDR value + msb_byte. In each case, the corresponding valid bit enables replacing the default value for the corresponding item provided by the boot rom. Note that Unicode _STRDEFs are only supported for USB_DEVICE_PRODUCT_STRDEF, USB_DEVICE_SERIAL_NUMBER_STRDEF and USB_DEVICE_MANUFACTURER_STRDEF. Unicode values will be ignored if specified for other fields, and non-unicode values for these three items will be converted to Unicode characters by setting the upper 8 bits to zero. Note that if the USB_WHITE_LABEL structure or the corresponding strings are not readable by BOOTSEL mode based on OTP permissions, or if alignment requirements are not met, then the corresponding default values are used. The index values indicate where each field is located (row USB_WHITE_LABEL_ADDR value + index):
type RegisterUsbwhitelabeladdrType uint16

func (r *RegisterUsbwhitelabeladdrType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterUsbwhitelabeladdrType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterUsbwhitelabeladdrType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterUsbwhitelabeladdrType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterUsbwhitelabeladdrType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

type RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType uint16

const (
	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrEnumIndex_usb_device_vid_value                   RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType = 0x0
	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrEnumIndex_usb_device_pid_value                   RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType = 0x1
	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrEnumIndex_usb_device_bcd_device_value            RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType = 0x2
	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrEnumIndex_usb_device_lang_id_value               RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType = 0x3
	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrEnumIndex_usb_device_manufacturer_strdef         RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType = 0x4
	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrEnumIndex_usb_device_product_strdef              RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType = 0x5
	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrEnumIndex_usb_device_serial_number_strdef        RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType = 0x6
	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrEnumIndex_usb_config_attributes_max_power_values RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType = 0x7
	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrEnumIndex_volume_label_strdef                    RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType = 0x8
	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrEnumIndex_scsi_inquiry_vendor_strdef             RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType = 0x9
	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrEnumIndex_scsi_inquiry_product_strdef            RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType = 0xa
	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrEnumIndex_scsi_inquiry_version_strdef            RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType = 0xb
	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrEnumIndex_index_htm_redirect_url_strdef          RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType = 0xc
	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrEnumIndex_index_htm_redirect_name_strdef         RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType = 0xd
	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrEnumIndex_info_uf2_txt_model_strdef              RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType = 0xe
	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrEnumIndex_info_uf2_txt_board_id_strdef           RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType = 0xf

	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrShift = 0
	RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrMask  = 0xffff
)

func (r *RegisterUsbwhitelabeladdrType) GetUsbwhitelabeladdr() RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType {
	return RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType((volatile.LoadUint16((*uint16)(r)) & RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrMask) >> RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrShift)
}

// RegisterOtpbootsrcType OTP start row for the OTP boot image. (ECC) If OTP boot is enabled, the bootrom will load from this location into SRAM and then directly enter the loaded image. Note that the image must be signed if SECURE_BOOT_ENABLE is set. The image itself is assumed to be ECC-protected. This must be an even number. Equivalently, the OTP boot image must start at a word-aligned location in the ECC read data address window.
type RegisterOtpbootsrcType uint16

func (r *RegisterOtpbootsrcType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterOtpbootsrcType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterOtpbootsrcType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterOtpbootsrcType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterOtpbootsrcType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterOtpbootsrcFieldOtpbootsrcShift = 0
	RegisterOtpbootsrcFieldOtpbootsrcMask  = 0xffff
)

func (r *RegisterOtpbootsrcType) GetOtpbootsrc() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterOtpbootsrcFieldOtpbootsrcMask) >> RegisterOtpbootsrcFieldOtpbootsrcShift)
}

// RegisterOtpbootlenType Length in rows of the OTP boot image. (ECC) OTPBOOT_LEN must be even. The total image size must be a multiple of 4 bytes (32 bits).
type RegisterOtpbootlenType uint16

func (r *RegisterOtpbootlenType) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterOtpbootlenType) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterOtpbootlenType) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterOtpbootlenType) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterOtpbootlenType) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterOtpbootlenFieldOtpbootlenShift = 0
	RegisterOtpbootlenFieldOtpbootlenMask  = 0xffff
)

func (r *RegisterOtpbootlenType) GetOtpbootlen() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterOtpbootlenFieldOtpbootlenMask) >> RegisterOtpbootlenFieldOtpbootlenShift)
}

// RegisterOtpbootdst0Type Bits 15:0 of the OTP boot image load destination (and entry point). (ECC) This must be a location in main SRAM (main SRAM is addresses 0x20000000 through 0x20082000) and must be word-aligned.
type RegisterOtpbootdst0Type uint16

func (r *RegisterOtpbootdst0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterOtpbootdst0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterOtpbootdst0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterOtpbootdst0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterOtpbootdst0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterOtpbootdst0FieldOtpbootdst0Shift = 0
	RegisterOtpbootdst0FieldOtpbootdst0Mask  = 0xffff
)

func (r *RegisterOtpbootdst0Type) GetOtpbootdst0() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterOtpbootdst0FieldOtpbootdst0Mask) >> RegisterOtpbootdst0FieldOtpbootdst0Shift)
}

// RegisterOtpbootdst1Type Bits 31:16 of the OTP boot image load destination (and entry point). (ECC) This must be a location in main SRAM (main SRAM is addresses 0x20000000 through 0x20082000) and must be word-aligned.
type RegisterOtpbootdst1Type uint16

func (r *RegisterOtpbootdst1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterOtpbootdst1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterOtpbootdst1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterOtpbootdst1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterOtpbootdst1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterOtpbootdst1FieldOtpbootdst1Shift = 0
	RegisterOtpbootdst1FieldOtpbootdst1Mask  = 0xffff
)

func (r *RegisterOtpbootdst1Type) GetOtpbootdst1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterOtpbootdst1FieldOtpbootdst1Mask) >> RegisterOtpbootdst1FieldOtpbootdst1Shift)
}

// RegisterMac0Type Bytes 0 and 1 of MAC address (ECC) The MAC is stored as bytes in network order, so bits 7:0 of this register are the aa in aa:bb:cc:dd:ee:ff, and bits 15:8 are the bb. Multiple interfaces are assigned consecutive addresses from the single MAC stored in OTP.
type RegisterMac0Type uint16

func (r *RegisterMac0Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterMac0Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterMac0Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterMac0Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterMac0Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterMac0FieldMac0Shift = 0
	RegisterMac0FieldMac0Mask  = 0xffff
)

func (r *RegisterMac0Type) GetMac0() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterMac0FieldMac0Mask) >> RegisterMac0FieldMac0Shift)
}

// RegisterMac1Type Bytes 2 and 3 of MAC address (ECC) The MAC is stored as bytes in network order, so bits 7:0 of this register are the cc in aa:bb:cc:dd:ee:ff, and bits 15:8 are the dd.
type RegisterMac1Type uint16

func (r *RegisterMac1Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterMac1Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterMac1Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterMac1Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterMac1Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterMac1FieldMac1Shift = 0
	RegisterMac1FieldMac1Mask  = 0xffff
)

func (r *RegisterMac1Type) GetMac1() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterMac1FieldMac1Mask) >> RegisterMac1FieldMac1Shift)
}

// RegisterMac2Type Bytes 4 and 5 of MAC address (ECC) The MAC is stored as bytes in network order, so bits 7:0 of this register are the ee in aa:bb:cc:dd:ee:ff, and bits 15:8 are the ff.
type RegisterMac2Type uint16

func (r *RegisterMac2Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterMac2Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterMac2Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterMac2Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterMac2Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterMac2FieldMac2Shift = 0
	RegisterMac2FieldMac2Mask  = 0xffff
)

func (r *RegisterMac2Type) GetMac2() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterMac2FieldMac2Mask) >> RegisterMac2FieldMac2Shift)
}

// RegisterBootkey00Type Bits 15:0 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey00Type uint16

func (r *RegisterBootkey00Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey00Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey00Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey00Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey00Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey00FieldBootkey00Shift = 0
	RegisterBootkey00FieldBootkey00Mask  = 0xffff
)

func (r *RegisterBootkey00Type) GetBootkey00() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey00FieldBootkey00Mask) >> RegisterBootkey00FieldBootkey00Shift)
}

// RegisterBootkey01Type Bits 31:16 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey01Type uint16

func (r *RegisterBootkey01Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey01Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey01Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey01Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey01Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey01FieldBootkey01Shift = 0
	RegisterBootkey01FieldBootkey01Mask  = 0xffff
)

func (r *RegisterBootkey01Type) GetBootkey01() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey01FieldBootkey01Mask) >> RegisterBootkey01FieldBootkey01Shift)
}

// RegisterBootkey02Type Bits 47:32 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey02Type uint16

func (r *RegisterBootkey02Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey02Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey02Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey02Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey02Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey02FieldBootkey02Shift = 0
	RegisterBootkey02FieldBootkey02Mask  = 0xffff
)

func (r *RegisterBootkey02Type) GetBootkey02() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey02FieldBootkey02Mask) >> RegisterBootkey02FieldBootkey02Shift)
}

// RegisterBootkey03Type Bits 63:48 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey03Type uint16

func (r *RegisterBootkey03Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey03Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey03Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey03Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey03Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey03FieldBootkey03Shift = 0
	RegisterBootkey03FieldBootkey03Mask  = 0xffff
)

func (r *RegisterBootkey03Type) GetBootkey03() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey03FieldBootkey03Mask) >> RegisterBootkey03FieldBootkey03Shift)
}

// RegisterBootkey04Type Bits 79:64 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey04Type uint16

func (r *RegisterBootkey04Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey04Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey04Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey04Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey04Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey04FieldBootkey04Shift = 0
	RegisterBootkey04FieldBootkey04Mask  = 0xffff
)

func (r *RegisterBootkey04Type) GetBootkey04() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey04FieldBootkey04Mask) >> RegisterBootkey04FieldBootkey04Shift)
}

// RegisterBootkey05Type Bits 95:80 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey05Type uint16

func (r *RegisterBootkey05Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey05Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey05Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey05Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey05Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey05FieldBootkey05Shift = 0
	RegisterBootkey05FieldBootkey05Mask  = 0xffff
)

func (r *RegisterBootkey05Type) GetBootkey05() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey05FieldBootkey05Mask) >> RegisterBootkey05FieldBootkey05Shift)
}

// RegisterBootkey06Type Bits 111:96 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey06Type uint16

func (r *RegisterBootkey06Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey06Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey06Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey06Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey06Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey06FieldBootkey06Shift = 0
	RegisterBootkey06FieldBootkey06Mask  = 0xffff
)

func (r *RegisterBootkey06Type) GetBootkey06() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey06FieldBootkey06Mask) >> RegisterBootkey06FieldBootkey06Shift)
}

// RegisterBootkey07Type Bits 127:112 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey07Type uint16

func (r *RegisterBootkey07Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey07Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey07Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey07Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey07Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey07FieldBootkey07Shift = 0
	RegisterBootkey07FieldBootkey07Mask  = 0xffff
)

func (r *RegisterBootkey07Type) GetBootkey07() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey07FieldBootkey07Mask) >> RegisterBootkey07FieldBootkey07Shift)
}

// RegisterBootkey08Type Bits 143:128 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey08Type uint16

func (r *RegisterBootkey08Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey08Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey08Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey08Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey08Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey08FieldBootkey08Shift = 0
	RegisterBootkey08FieldBootkey08Mask  = 0xffff
)

func (r *RegisterBootkey08Type) GetBootkey08() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey08FieldBootkey08Mask) >> RegisterBootkey08FieldBootkey08Shift)
}

// RegisterBootkey09Type Bits 159:144 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey09Type uint16

func (r *RegisterBootkey09Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey09Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey09Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey09Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey09Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey09FieldBootkey09Shift = 0
	RegisterBootkey09FieldBootkey09Mask  = 0xffff
)

func (r *RegisterBootkey09Type) GetBootkey09() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey09FieldBootkey09Mask) >> RegisterBootkey09FieldBootkey09Shift)
}

// RegisterBootkey010Type Bits 175:160 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey010Type uint16

func (r *RegisterBootkey010Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey010Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey010Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey010Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey010Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey010FieldBootkey010Shift = 0
	RegisterBootkey010FieldBootkey010Mask  = 0xffff
)

func (r *RegisterBootkey010Type) GetBootkey010() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey010FieldBootkey010Mask) >> RegisterBootkey010FieldBootkey010Shift)
}

// RegisterBootkey011Type Bits 191:176 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey011Type uint16

func (r *RegisterBootkey011Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey011Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey011Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey011Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey011Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey011FieldBootkey011Shift = 0
	RegisterBootkey011FieldBootkey011Mask  = 0xffff
)

func (r *RegisterBootkey011Type) GetBootkey011() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey011FieldBootkey011Mask) >> RegisterBootkey011FieldBootkey011Shift)
}

// RegisterBootkey012Type Bits 207:192 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey012Type uint16

func (r *RegisterBootkey012Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey012Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey012Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey012Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey012Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey012FieldBootkey012Shift = 0
	RegisterBootkey012FieldBootkey012Mask  = 0xffff
)

func (r *RegisterBootkey012Type) GetBootkey012() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey012FieldBootkey012Mask) >> RegisterBootkey012FieldBootkey012Shift)
}

// RegisterBootkey013Type Bits 223:208 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey013Type uint16

func (r *RegisterBootkey013Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey013Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey013Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey013Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey013Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey013FieldBootkey013Shift = 0
	RegisterBootkey013FieldBootkey013Mask  = 0xffff
)

func (r *RegisterBootkey013Type) GetBootkey013() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey013FieldBootkey013Mask) >> RegisterBootkey013FieldBootkey013Shift)
}

// RegisterBootkey014Type Bits 239:224 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey014Type uint16

func (r *RegisterBootkey014Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey014Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey014Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey014Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey014Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey014FieldBootkey014Shift = 0
	RegisterBootkey014FieldBootkey014Mask  = 0xffff
)

func (r *RegisterBootkey014Type) GetBootkey014() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey014FieldBootkey014Mask) >> RegisterBootkey014FieldBootkey014Shift)
}

// RegisterBootkey015Type Bits 255:240 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey015Type uint16

func (r *RegisterBootkey015Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey015Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey015Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey015Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey015Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey015FieldBootkey015Shift = 0
	RegisterBootkey015FieldBootkey015Mask  = 0xffff
)

func (r *RegisterBootkey015Type) GetBootkey015() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey015FieldBootkey015Mask) >> RegisterBootkey015FieldBootkey015Shift)
}

// RegisterBootkey10Type Bits 15:0 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey10Type uint16

func (r *RegisterBootkey10Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey10Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey10Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey10Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey10Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey10FieldBootkey10Shift = 0
	RegisterBootkey10FieldBootkey10Mask  = 0xffff
)

func (r *RegisterBootkey10Type) GetBootkey10() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey10FieldBootkey10Mask) >> RegisterBootkey10FieldBootkey10Shift)
}

// RegisterBootkey11Type Bits 31:16 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey11Type uint16

func (r *RegisterBootkey11Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey11Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey11Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey11Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey11Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey11FieldBootkey11Shift = 0
	RegisterBootkey11FieldBootkey11Mask  = 0xffff
)

func (r *RegisterBootkey11Type) GetBootkey11() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey11FieldBootkey11Mask) >> RegisterBootkey11FieldBootkey11Shift)
}

// RegisterBootkey12Type Bits 47:32 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey12Type uint16

func (r *RegisterBootkey12Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey12Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey12Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey12Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey12Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey12FieldBootkey12Shift = 0
	RegisterBootkey12FieldBootkey12Mask  = 0xffff
)

func (r *RegisterBootkey12Type) GetBootkey12() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey12FieldBootkey12Mask) >> RegisterBootkey12FieldBootkey12Shift)
}

// RegisterBootkey13Type Bits 63:48 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey13Type uint16

func (r *RegisterBootkey13Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey13Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey13Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey13Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey13Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey13FieldBootkey13Shift = 0
	RegisterBootkey13FieldBootkey13Mask  = 0xffff
)

func (r *RegisterBootkey13Type) GetBootkey13() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey13FieldBootkey13Mask) >> RegisterBootkey13FieldBootkey13Shift)
}

// RegisterBootkey14Type Bits 79:64 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey14Type uint16

func (r *RegisterBootkey14Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey14Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey14Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey14Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey14Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey14FieldBootkey14Shift = 0
	RegisterBootkey14FieldBootkey14Mask  = 0xffff
)

func (r *RegisterBootkey14Type) GetBootkey14() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey14FieldBootkey14Mask) >> RegisterBootkey14FieldBootkey14Shift)
}

// RegisterBootkey15Type Bits 95:80 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey15Type uint16

func (r *RegisterBootkey15Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey15Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey15Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey15Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey15Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey15FieldBootkey15Shift = 0
	RegisterBootkey15FieldBootkey15Mask  = 0xffff
)

func (r *RegisterBootkey15Type) GetBootkey15() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey15FieldBootkey15Mask) >> RegisterBootkey15FieldBootkey15Shift)
}

// RegisterBootkey16Type Bits 111:96 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey16Type uint16

func (r *RegisterBootkey16Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey16Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey16Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey16Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey16Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey16FieldBootkey16Shift = 0
	RegisterBootkey16FieldBootkey16Mask  = 0xffff
)

func (r *RegisterBootkey16Type) GetBootkey16() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey16FieldBootkey16Mask) >> RegisterBootkey16FieldBootkey16Shift)
}

// RegisterBootkey17Type Bits 127:112 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey17Type uint16

func (r *RegisterBootkey17Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey17Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey17Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey17Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey17Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey17FieldBootkey17Shift = 0
	RegisterBootkey17FieldBootkey17Mask  = 0xffff
)

func (r *RegisterBootkey17Type) GetBootkey17() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey17FieldBootkey17Mask) >> RegisterBootkey17FieldBootkey17Shift)
}

// RegisterBootkey18Type Bits 143:128 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey18Type uint16

func (r *RegisterBootkey18Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey18Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey18Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey18Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey18Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey18FieldBootkey18Shift = 0
	RegisterBootkey18FieldBootkey18Mask  = 0xffff
)

func (r *RegisterBootkey18Type) GetBootkey18() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey18FieldBootkey18Mask) >> RegisterBootkey18FieldBootkey18Shift)
}

// RegisterBootkey19Type Bits 159:144 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey19Type uint16

func (r *RegisterBootkey19Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey19Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey19Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey19Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey19Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey19FieldBootkey19Shift = 0
	RegisterBootkey19FieldBootkey19Mask  = 0xffff
)

func (r *RegisterBootkey19Type) GetBootkey19() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey19FieldBootkey19Mask) >> RegisterBootkey19FieldBootkey19Shift)
}

// RegisterBootkey110Type Bits 175:160 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey110Type uint16

func (r *RegisterBootkey110Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey110Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey110Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey110Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey110Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey110FieldBootkey110Shift = 0
	RegisterBootkey110FieldBootkey110Mask  = 0xffff
)

func (r *RegisterBootkey110Type) GetBootkey110() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey110FieldBootkey110Mask) >> RegisterBootkey110FieldBootkey110Shift)
}

// RegisterBootkey111Type Bits 191:176 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey111Type uint16

func (r *RegisterBootkey111Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey111Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey111Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey111Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey111Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey111FieldBootkey111Shift = 0
	RegisterBootkey111FieldBootkey111Mask  = 0xffff
)

func (r *RegisterBootkey111Type) GetBootkey111() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey111FieldBootkey111Mask) >> RegisterBootkey111FieldBootkey111Shift)
}

// RegisterBootkey112Type Bits 207:192 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey112Type uint16

func (r *RegisterBootkey112Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey112Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey112Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey112Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey112Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey112FieldBootkey112Shift = 0
	RegisterBootkey112FieldBootkey112Mask  = 0xffff
)

func (r *RegisterBootkey112Type) GetBootkey112() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey112FieldBootkey112Mask) >> RegisterBootkey112FieldBootkey112Shift)
}

// RegisterBootkey113Type Bits 223:208 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey113Type uint16

func (r *RegisterBootkey113Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey113Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey113Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey113Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey113Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey113FieldBootkey113Shift = 0
	RegisterBootkey113FieldBootkey113Mask  = 0xffff
)

func (r *RegisterBootkey113Type) GetBootkey113() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey113FieldBootkey113Mask) >> RegisterBootkey113FieldBootkey113Shift)
}

// RegisterBootkey114Type Bits 239:224 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey114Type uint16

func (r *RegisterBootkey114Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey114Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey114Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey114Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey114Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey114FieldBootkey114Shift = 0
	RegisterBootkey114FieldBootkey114Mask  = 0xffff
)

func (r *RegisterBootkey114Type) GetBootkey114() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey114FieldBootkey114Mask) >> RegisterBootkey114FieldBootkey114Shift)
}

// RegisterBootkey115Type Bits 255:240 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey115Type uint16

func (r *RegisterBootkey115Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey115Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey115Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey115Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey115Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey115FieldBootkey115Shift = 0
	RegisterBootkey115FieldBootkey115Mask  = 0xffff
)

func (r *RegisterBootkey115Type) GetBootkey115() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey115FieldBootkey115Mask) >> RegisterBootkey115FieldBootkey115Shift)
}

// RegisterBootkey20Type Bits 15:0 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey20Type uint16

func (r *RegisterBootkey20Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey20Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey20Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey20Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey20Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey20FieldBootkey20Shift = 0
	RegisterBootkey20FieldBootkey20Mask  = 0xffff
)

func (r *RegisterBootkey20Type) GetBootkey20() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey20FieldBootkey20Mask) >> RegisterBootkey20FieldBootkey20Shift)
}

// RegisterBootkey21Type Bits 31:16 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey21Type uint16

func (r *RegisterBootkey21Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey21Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey21Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey21Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey21Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey21FieldBootkey21Shift = 0
	RegisterBootkey21FieldBootkey21Mask  = 0xffff
)

func (r *RegisterBootkey21Type) GetBootkey21() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey21FieldBootkey21Mask) >> RegisterBootkey21FieldBootkey21Shift)
}

// RegisterBootkey22Type Bits 47:32 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey22Type uint16

func (r *RegisterBootkey22Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey22Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey22Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey22Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey22Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey22FieldBootkey22Shift = 0
	RegisterBootkey22FieldBootkey22Mask  = 0xffff
)

func (r *RegisterBootkey22Type) GetBootkey22() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey22FieldBootkey22Mask) >> RegisterBootkey22FieldBootkey22Shift)
}

// RegisterBootkey23Type Bits 63:48 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey23Type uint16

func (r *RegisterBootkey23Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey23Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey23Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey23Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey23Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey23FieldBootkey23Shift = 0
	RegisterBootkey23FieldBootkey23Mask  = 0xffff
)

func (r *RegisterBootkey23Type) GetBootkey23() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey23FieldBootkey23Mask) >> RegisterBootkey23FieldBootkey23Shift)
}

// RegisterBootkey24Type Bits 79:64 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey24Type uint16

func (r *RegisterBootkey24Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey24Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey24Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey24Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey24Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey24FieldBootkey24Shift = 0
	RegisterBootkey24FieldBootkey24Mask  = 0xffff
)

func (r *RegisterBootkey24Type) GetBootkey24() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey24FieldBootkey24Mask) >> RegisterBootkey24FieldBootkey24Shift)
}

// RegisterBootkey25Type Bits 95:80 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey25Type uint16

func (r *RegisterBootkey25Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey25Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey25Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey25Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey25Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey25FieldBootkey25Shift = 0
	RegisterBootkey25FieldBootkey25Mask  = 0xffff
)

func (r *RegisterBootkey25Type) GetBootkey25() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey25FieldBootkey25Mask) >> RegisterBootkey25FieldBootkey25Shift)
}

// RegisterBootkey26Type Bits 111:96 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey26Type uint16

func (r *RegisterBootkey26Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey26Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey26Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey26Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey26Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey26FieldBootkey26Shift = 0
	RegisterBootkey26FieldBootkey26Mask  = 0xffff
)

func (r *RegisterBootkey26Type) GetBootkey26() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey26FieldBootkey26Mask) >> RegisterBootkey26FieldBootkey26Shift)
}

// RegisterBootkey27Type Bits 127:112 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey27Type uint16

func (r *RegisterBootkey27Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey27Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey27Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey27Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey27Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey27FieldBootkey27Shift = 0
	RegisterBootkey27FieldBootkey27Mask  = 0xffff
)

func (r *RegisterBootkey27Type) GetBootkey27() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey27FieldBootkey27Mask) >> RegisterBootkey27FieldBootkey27Shift)
}

// RegisterBootkey28Type Bits 143:128 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey28Type uint16

func (r *RegisterBootkey28Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey28Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey28Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey28Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey28Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey28FieldBootkey28Shift = 0
	RegisterBootkey28FieldBootkey28Mask  = 0xffff
)

func (r *RegisterBootkey28Type) GetBootkey28() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey28FieldBootkey28Mask) >> RegisterBootkey28FieldBootkey28Shift)
}

// RegisterBootkey29Type Bits 159:144 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey29Type uint16

func (r *RegisterBootkey29Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey29Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey29Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey29Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey29Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey29FieldBootkey29Shift = 0
	RegisterBootkey29FieldBootkey29Mask  = 0xffff
)

func (r *RegisterBootkey29Type) GetBootkey29() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey29FieldBootkey29Mask) >> RegisterBootkey29FieldBootkey29Shift)
}

// RegisterBootkey210Type Bits 175:160 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey210Type uint16

func (r *RegisterBootkey210Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey210Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey210Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey210Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey210Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey210FieldBootkey210Shift = 0
	RegisterBootkey210FieldBootkey210Mask  = 0xffff
)

func (r *RegisterBootkey210Type) GetBootkey210() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey210FieldBootkey210Mask) >> RegisterBootkey210FieldBootkey210Shift)
}

// RegisterBootkey211Type Bits 191:176 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey211Type uint16

func (r *RegisterBootkey211Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey211Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey211Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey211Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey211Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey211FieldBootkey211Shift = 0
	RegisterBootkey211FieldBootkey211Mask  = 0xffff
)

func (r *RegisterBootkey211Type) GetBootkey211() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey211FieldBootkey211Mask) >> RegisterBootkey211FieldBootkey211Shift)
}

// RegisterBootkey212Type Bits 207:192 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey212Type uint16

func (r *RegisterBootkey212Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey212Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey212Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey212Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey212Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey212FieldBootkey212Shift = 0
	RegisterBootkey212FieldBootkey212Mask  = 0xffff
)

func (r *RegisterBootkey212Type) GetBootkey212() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey212FieldBootkey212Mask) >> RegisterBootkey212FieldBootkey212Shift)
}

// RegisterBootkey213Type Bits 223:208 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey213Type uint16

func (r *RegisterBootkey213Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey213Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey213Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey213Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey213Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey213FieldBootkey213Shift = 0
	RegisterBootkey213FieldBootkey213Mask  = 0xffff
)

func (r *RegisterBootkey213Type) GetBootkey213() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey213FieldBootkey213Mask) >> RegisterBootkey213FieldBootkey213Shift)
}

// RegisterBootkey214Type Bits 239:224 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey214Type uint16

func (r *RegisterBootkey214Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey214Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey214Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey214Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey214Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey214FieldBootkey214Shift = 0
	RegisterBootkey214FieldBootkey214Mask  = 0xffff
)

func (r *RegisterBootkey214Type) GetBootkey214() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey214FieldBootkey214Mask) >> RegisterBootkey214FieldBootkey214Shift)
}

// RegisterBootkey215Type Bits 255:240 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey215Type uint16

func (r *RegisterBootkey215Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey215Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey215Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey215Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey215Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey215FieldBootkey215Shift = 0
	RegisterBootkey215FieldBootkey215Mask  = 0xffff
)

func (r *RegisterBootkey215Type) GetBootkey215() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey215FieldBootkey215Mask) >> RegisterBootkey215FieldBootkey215Shift)
}

// RegisterBootkey30Type Bits 15:0 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey30Type uint16

func (r *RegisterBootkey30Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey30Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey30Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey30Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey30Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey30FieldBootkey30Shift = 0
	RegisterBootkey30FieldBootkey30Mask  = 0xffff
)

func (r *RegisterBootkey30Type) GetBootkey30() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey30FieldBootkey30Mask) >> RegisterBootkey30FieldBootkey30Shift)
}

// RegisterBootkey31Type Bits 31:16 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey31Type uint16

func (r *RegisterBootkey31Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey31Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey31Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey31Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey31Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey31FieldBootkey31Shift = 0
	RegisterBootkey31FieldBootkey31Mask  = 0xffff
)

func (r *RegisterBootkey31Type) GetBootkey31() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey31FieldBootkey31Mask) >> RegisterBootkey31FieldBootkey31Shift)
}

// RegisterBootkey32Type Bits 47:32 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey32Type uint16

func (r *RegisterBootkey32Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey32Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey32Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey32Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey32Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey32FieldBootkey32Shift = 0
	RegisterBootkey32FieldBootkey32Mask  = 0xffff
)

func (r *RegisterBootkey32Type) GetBootkey32() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey32FieldBootkey32Mask) >> RegisterBootkey32FieldBootkey32Shift)
}

// RegisterBootkey33Type Bits 63:48 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey33Type uint16

func (r *RegisterBootkey33Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey33Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey33Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey33Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey33Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey33FieldBootkey33Shift = 0
	RegisterBootkey33FieldBootkey33Mask  = 0xffff
)

func (r *RegisterBootkey33Type) GetBootkey33() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey33FieldBootkey33Mask) >> RegisterBootkey33FieldBootkey33Shift)
}

// RegisterBootkey34Type Bits 79:64 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey34Type uint16

func (r *RegisterBootkey34Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey34Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey34Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey34Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey34Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey34FieldBootkey34Shift = 0
	RegisterBootkey34FieldBootkey34Mask  = 0xffff
)

func (r *RegisterBootkey34Type) GetBootkey34() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey34FieldBootkey34Mask) >> RegisterBootkey34FieldBootkey34Shift)
}

// RegisterBootkey35Type Bits 95:80 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey35Type uint16

func (r *RegisterBootkey35Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey35Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey35Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey35Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey35Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey35FieldBootkey35Shift = 0
	RegisterBootkey35FieldBootkey35Mask  = 0xffff
)

func (r *RegisterBootkey35Type) GetBootkey35() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey35FieldBootkey35Mask) >> RegisterBootkey35FieldBootkey35Shift)
}

// RegisterBootkey36Type Bits 111:96 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey36Type uint16

func (r *RegisterBootkey36Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey36Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey36Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey36Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey36Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey36FieldBootkey36Shift = 0
	RegisterBootkey36FieldBootkey36Mask  = 0xffff
)

func (r *RegisterBootkey36Type) GetBootkey36() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey36FieldBootkey36Mask) >> RegisterBootkey36FieldBootkey36Shift)
}

// RegisterBootkey37Type Bits 127:112 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey37Type uint16

func (r *RegisterBootkey37Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey37Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey37Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey37Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey37Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey37FieldBootkey37Shift = 0
	RegisterBootkey37FieldBootkey37Mask  = 0xffff
)

func (r *RegisterBootkey37Type) GetBootkey37() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey37FieldBootkey37Mask) >> RegisterBootkey37FieldBootkey37Shift)
}

// RegisterBootkey38Type Bits 143:128 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey38Type uint16

func (r *RegisterBootkey38Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey38Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey38Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey38Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey38Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey38FieldBootkey38Shift = 0
	RegisterBootkey38FieldBootkey38Mask  = 0xffff
)

func (r *RegisterBootkey38Type) GetBootkey38() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey38FieldBootkey38Mask) >> RegisterBootkey38FieldBootkey38Shift)
}

// RegisterBootkey39Type Bits 159:144 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey39Type uint16

func (r *RegisterBootkey39Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey39Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey39Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey39Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey39Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey39FieldBootkey39Shift = 0
	RegisterBootkey39FieldBootkey39Mask  = 0xffff
)

func (r *RegisterBootkey39Type) GetBootkey39() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey39FieldBootkey39Mask) >> RegisterBootkey39FieldBootkey39Shift)
}

// RegisterBootkey310Type Bits 175:160 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey310Type uint16

func (r *RegisterBootkey310Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey310Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey310Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey310Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey310Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey310FieldBootkey310Shift = 0
	RegisterBootkey310FieldBootkey310Mask  = 0xffff
)

func (r *RegisterBootkey310Type) GetBootkey310() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey310FieldBootkey310Mask) >> RegisterBootkey310FieldBootkey310Shift)
}

// RegisterBootkey311Type Bits 191:176 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey311Type uint16

func (r *RegisterBootkey311Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey311Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey311Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey311Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey311Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey311FieldBootkey311Shift = 0
	RegisterBootkey311FieldBootkey311Mask  = 0xffff
)

func (r *RegisterBootkey311Type) GetBootkey311() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey311FieldBootkey311Mask) >> RegisterBootkey311FieldBootkey311Shift)
}

// RegisterBootkey312Type Bits 207:192 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey312Type uint16

func (r *RegisterBootkey312Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey312Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey312Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey312Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey312Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey312FieldBootkey312Shift = 0
	RegisterBootkey312FieldBootkey312Mask  = 0xffff
)

func (r *RegisterBootkey312Type) GetBootkey312() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey312FieldBootkey312Mask) >> RegisterBootkey312FieldBootkey312Shift)
}

// RegisterBootkey313Type Bits 223:208 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey313Type uint16

func (r *RegisterBootkey313Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey313Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey313Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey313Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey313Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey313FieldBootkey313Shift = 0
	RegisterBootkey313FieldBootkey313Mask  = 0xffff
)

func (r *RegisterBootkey313Type) GetBootkey313() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey313FieldBootkey313Mask) >> RegisterBootkey313FieldBootkey313Shift)
}

// RegisterBootkey314Type Bits 239:224 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey314Type uint16

func (r *RegisterBootkey314Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey314Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey314Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey314Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey314Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey314FieldBootkey314Shift = 0
	RegisterBootkey314FieldBootkey314Mask  = 0xffff
)

func (r *RegisterBootkey314Type) GetBootkey314() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey314FieldBootkey314Mask) >> RegisterBootkey314FieldBootkey314Shift)
}

// RegisterBootkey315Type Bits 255:240 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey315Type uint16

func (r *RegisterBootkey315Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterBootkey315Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterBootkey315Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterBootkey315Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterBootkey315Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterBootkey315FieldBootkey315Shift = 0
	RegisterBootkey315FieldBootkey315Mask  = 0xffff
)

func (r *RegisterBootkey315Type) GetBootkey315() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterBootkey315FieldBootkey315Mask) >> RegisterBootkey315FieldBootkey315Shift)
}

// RegisterKey10Type Bits 15:0 of OTP access key 1 (ECC)
type RegisterKey10Type uint16

func (r *RegisterKey10Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey10Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey10Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey10Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey10Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey10FieldKey10Shift = 0
	RegisterKey10FieldKey10Mask  = 0xffff
)

func (r *RegisterKey10Type) GetKey10() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey10FieldKey10Mask) >> RegisterKey10FieldKey10Shift)
}

// RegisterKey11Type Bits 31:16 of OTP access key 1 (ECC)
type RegisterKey11Type uint16

func (r *RegisterKey11Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey11Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey11Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey11Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey11Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey11FieldKey11Shift = 0
	RegisterKey11FieldKey11Mask  = 0xffff
)

func (r *RegisterKey11Type) GetKey11() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey11FieldKey11Mask) >> RegisterKey11FieldKey11Shift)
}

// RegisterKey12Type Bits 47:32 of OTP access key 1 (ECC)
type RegisterKey12Type uint16

func (r *RegisterKey12Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey12Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey12Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey12Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey12Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey12FieldKey12Shift = 0
	RegisterKey12FieldKey12Mask  = 0xffff
)

func (r *RegisterKey12Type) GetKey12() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey12FieldKey12Mask) >> RegisterKey12FieldKey12Shift)
}

// RegisterKey13Type Bits 63:48 of OTP access key 1 (ECC)
type RegisterKey13Type uint16

func (r *RegisterKey13Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey13Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey13Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey13Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey13Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey13FieldKey13Shift = 0
	RegisterKey13FieldKey13Mask  = 0xffff
)

func (r *RegisterKey13Type) GetKey13() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey13FieldKey13Mask) >> RegisterKey13FieldKey13Shift)
}

// RegisterKey14Type Bits 79:64 of OTP access key 1 (ECC)
type RegisterKey14Type uint16

func (r *RegisterKey14Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey14Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey14Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey14Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey14Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey14FieldKey14Shift = 0
	RegisterKey14FieldKey14Mask  = 0xffff
)

func (r *RegisterKey14Type) GetKey14() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey14FieldKey14Mask) >> RegisterKey14FieldKey14Shift)
}

// RegisterKey15Type Bits 95:80 of OTP access key 1 (ECC)
type RegisterKey15Type uint16

func (r *RegisterKey15Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey15Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey15Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey15Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey15Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey15FieldKey15Shift = 0
	RegisterKey15FieldKey15Mask  = 0xffff
)

func (r *RegisterKey15Type) GetKey15() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey15FieldKey15Mask) >> RegisterKey15FieldKey15Shift)
}

// RegisterKey16Type Bits 111:96 of OTP access key 1 (ECC)
type RegisterKey16Type uint16

func (r *RegisterKey16Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey16Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey16Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey16Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey16Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey16FieldKey16Shift = 0
	RegisterKey16FieldKey16Mask  = 0xffff
)

func (r *RegisterKey16Type) GetKey16() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey16FieldKey16Mask) >> RegisterKey16FieldKey16Shift)
}

// RegisterKey17Type Bits 127:112 of OTP access key 1 (ECC)
type RegisterKey17Type uint16

func (r *RegisterKey17Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey17Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey17Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey17Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey17Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey17FieldKey17Shift = 0
	RegisterKey17FieldKey17Mask  = 0xffff
)

func (r *RegisterKey17Type) GetKey17() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey17FieldKey17Mask) >> RegisterKey17FieldKey17Shift)
}

// RegisterKey20Type Bits 15:0 of OTP access key 2 (ECC)
type RegisterKey20Type uint16

func (r *RegisterKey20Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey20Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey20Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey20Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey20Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey20FieldKey20Shift = 0
	RegisterKey20FieldKey20Mask  = 0xffff
)

func (r *RegisterKey20Type) GetKey20() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey20FieldKey20Mask) >> RegisterKey20FieldKey20Shift)
}

// RegisterKey21Type Bits 31:16 of OTP access key 2 (ECC)
type RegisterKey21Type uint16

func (r *RegisterKey21Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey21Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey21Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey21Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey21Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey21FieldKey21Shift = 0
	RegisterKey21FieldKey21Mask  = 0xffff
)

func (r *RegisterKey21Type) GetKey21() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey21FieldKey21Mask) >> RegisterKey21FieldKey21Shift)
}

// RegisterKey22Type Bits 47:32 of OTP access key 2 (ECC)
type RegisterKey22Type uint16

func (r *RegisterKey22Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey22Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey22Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey22Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey22Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey22FieldKey22Shift = 0
	RegisterKey22FieldKey22Mask  = 0xffff
)

func (r *RegisterKey22Type) GetKey22() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey22FieldKey22Mask) >> RegisterKey22FieldKey22Shift)
}

// RegisterKey23Type Bits 63:48 of OTP access key 2 (ECC)
type RegisterKey23Type uint16

func (r *RegisterKey23Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey23Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey23Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey23Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey23Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey23FieldKey23Shift = 0
	RegisterKey23FieldKey23Mask  = 0xffff
)

func (r *RegisterKey23Type) GetKey23() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey23FieldKey23Mask) >> RegisterKey23FieldKey23Shift)
}

// RegisterKey24Type Bits 79:64 of OTP access key 2 (ECC)
type RegisterKey24Type uint16

func (r *RegisterKey24Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey24Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey24Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey24Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey24Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey24FieldKey24Shift = 0
	RegisterKey24FieldKey24Mask  = 0xffff
)

func (r *RegisterKey24Type) GetKey24() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey24FieldKey24Mask) >> RegisterKey24FieldKey24Shift)
}

// RegisterKey25Type Bits 95:80 of OTP access key 2 (ECC)
type RegisterKey25Type uint16

func (r *RegisterKey25Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey25Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey25Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey25Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey25Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey25FieldKey25Shift = 0
	RegisterKey25FieldKey25Mask  = 0xffff
)

func (r *RegisterKey25Type) GetKey25() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey25FieldKey25Mask) >> RegisterKey25FieldKey25Shift)
}

// RegisterKey26Type Bits 111:96 of OTP access key 2 (ECC)
type RegisterKey26Type uint16

func (r *RegisterKey26Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey26Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey26Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey26Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey26Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey26FieldKey26Shift = 0
	RegisterKey26FieldKey26Mask  = 0xffff
)

func (r *RegisterKey26Type) GetKey26() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey26FieldKey26Mask) >> RegisterKey26FieldKey26Shift)
}

// RegisterKey27Type Bits 127:112 of OTP access key 2 (ECC)
type RegisterKey27Type uint16

func (r *RegisterKey27Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey27Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey27Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey27Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey27Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey27FieldKey27Shift = 0
	RegisterKey27FieldKey27Mask  = 0xffff
)

func (r *RegisterKey27Type) GetKey27() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey27FieldKey27Mask) >> RegisterKey27FieldKey27Shift)
}

// RegisterKey30Type Bits 15:0 of OTP access key 3 (ECC)
type RegisterKey30Type uint16

func (r *RegisterKey30Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey30Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey30Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey30Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey30Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey30FieldKey30Shift = 0
	RegisterKey30FieldKey30Mask  = 0xffff
)

func (r *RegisterKey30Type) GetKey30() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey30FieldKey30Mask) >> RegisterKey30FieldKey30Shift)
}

// RegisterKey31Type Bits 31:16 of OTP access key 3 (ECC)
type RegisterKey31Type uint16

func (r *RegisterKey31Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey31Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey31Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey31Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey31Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey31FieldKey31Shift = 0
	RegisterKey31FieldKey31Mask  = 0xffff
)

func (r *RegisterKey31Type) GetKey31() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey31FieldKey31Mask) >> RegisterKey31FieldKey31Shift)
}

// RegisterKey32Type Bits 47:32 of OTP access key 3 (ECC)
type RegisterKey32Type uint16

func (r *RegisterKey32Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey32Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey32Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey32Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey32Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey32FieldKey32Shift = 0
	RegisterKey32FieldKey32Mask  = 0xffff
)

func (r *RegisterKey32Type) GetKey32() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey32FieldKey32Mask) >> RegisterKey32FieldKey32Shift)
}

// RegisterKey33Type Bits 63:48 of OTP access key 3 (ECC)
type RegisterKey33Type uint16

func (r *RegisterKey33Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey33Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey33Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey33Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey33Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey33FieldKey33Shift = 0
	RegisterKey33FieldKey33Mask  = 0xffff
)

func (r *RegisterKey33Type) GetKey33() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey33FieldKey33Mask) >> RegisterKey33FieldKey33Shift)
}

// RegisterKey34Type Bits 79:64 of OTP access key 3 (ECC)
type RegisterKey34Type uint16

func (r *RegisterKey34Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey34Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey34Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey34Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey34Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey34FieldKey34Shift = 0
	RegisterKey34FieldKey34Mask  = 0xffff
)

func (r *RegisterKey34Type) GetKey34() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey34FieldKey34Mask) >> RegisterKey34FieldKey34Shift)
}

// RegisterKey35Type Bits 95:80 of OTP access key 3 (ECC)
type RegisterKey35Type uint16

func (r *RegisterKey35Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey35Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey35Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey35Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey35Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey35FieldKey35Shift = 0
	RegisterKey35FieldKey35Mask  = 0xffff
)

func (r *RegisterKey35Type) GetKey35() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey35FieldKey35Mask) >> RegisterKey35FieldKey35Shift)
}

// RegisterKey36Type Bits 111:96 of OTP access key 3 (ECC)
type RegisterKey36Type uint16

func (r *RegisterKey36Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey36Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey36Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey36Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey36Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey36FieldKey36Shift = 0
	RegisterKey36FieldKey36Mask  = 0xffff
)

func (r *RegisterKey36Type) GetKey36() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey36FieldKey36Mask) >> RegisterKey36FieldKey36Shift)
}

// RegisterKey37Type Bits 127:112 of OTP access key 3 (ECC)
type RegisterKey37Type uint16

func (r *RegisterKey37Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey37Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey37Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey37Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey37Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey37FieldKey37Shift = 0
	RegisterKey37FieldKey37Mask  = 0xffff
)

func (r *RegisterKey37Type) GetKey37() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey37FieldKey37Mask) >> RegisterKey37FieldKey37Shift)
}

// RegisterKey40Type Bits 15:0 of OTP access key 4 (ECC)
type RegisterKey40Type uint16

func (r *RegisterKey40Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey40Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey40Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey40Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey40Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey40FieldKey40Shift = 0
	RegisterKey40FieldKey40Mask  = 0xffff
)

func (r *RegisterKey40Type) GetKey40() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey40FieldKey40Mask) >> RegisterKey40FieldKey40Shift)
}

// RegisterKey41Type Bits 31:16 of OTP access key 4 (ECC)
type RegisterKey41Type uint16

func (r *RegisterKey41Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey41Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey41Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey41Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey41Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey41FieldKey41Shift = 0
	RegisterKey41FieldKey41Mask  = 0xffff
)

func (r *RegisterKey41Type) GetKey41() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey41FieldKey41Mask) >> RegisterKey41FieldKey41Shift)
}

// RegisterKey42Type Bits 47:32 of OTP access key 4 (ECC)
type RegisterKey42Type uint16

func (r *RegisterKey42Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey42Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey42Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey42Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey42Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey42FieldKey42Shift = 0
	RegisterKey42FieldKey42Mask  = 0xffff
)

func (r *RegisterKey42Type) GetKey42() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey42FieldKey42Mask) >> RegisterKey42FieldKey42Shift)
}

// RegisterKey43Type Bits 63:48 of OTP access key 4 (ECC)
type RegisterKey43Type uint16

func (r *RegisterKey43Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey43Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey43Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey43Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey43Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey43FieldKey43Shift = 0
	RegisterKey43FieldKey43Mask  = 0xffff
)

func (r *RegisterKey43Type) GetKey43() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey43FieldKey43Mask) >> RegisterKey43FieldKey43Shift)
}

// RegisterKey44Type Bits 79:64 of OTP access key 4 (ECC)
type RegisterKey44Type uint16

func (r *RegisterKey44Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey44Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey44Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey44Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey44Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey44FieldKey44Shift = 0
	RegisterKey44FieldKey44Mask  = 0xffff
)

func (r *RegisterKey44Type) GetKey44() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey44FieldKey44Mask) >> RegisterKey44FieldKey44Shift)
}

// RegisterKey45Type Bits 95:80 of OTP access key 4 (ECC)
type RegisterKey45Type uint16

func (r *RegisterKey45Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey45Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey45Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey45Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey45Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey45FieldKey45Shift = 0
	RegisterKey45FieldKey45Mask  = 0xffff
)

func (r *RegisterKey45Type) GetKey45() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey45FieldKey45Mask) >> RegisterKey45FieldKey45Shift)
}

// RegisterKey46Type Bits 111:96 of OTP access key 4 (ECC)
type RegisterKey46Type uint16

func (r *RegisterKey46Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey46Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey46Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey46Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey46Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey46FieldKey46Shift = 0
	RegisterKey46FieldKey46Mask  = 0xffff
)

func (r *RegisterKey46Type) GetKey46() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey46FieldKey46Mask) >> RegisterKey46FieldKey46Shift)
}

// RegisterKey47Type Bits 127:112 of OTP access key 4 (ECC)
type RegisterKey47Type uint16

func (r *RegisterKey47Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey47Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey47Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey47Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey47Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey47FieldKey47Shift = 0
	RegisterKey47FieldKey47Mask  = 0xffff
)

func (r *RegisterKey47Type) GetKey47() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey47FieldKey47Mask) >> RegisterKey47FieldKey47Shift)
}

// RegisterKey50Type Bits 15:0 of OTP access key 5 (ECC)
type RegisterKey50Type uint16

func (r *RegisterKey50Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey50Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey50Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey50Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey50Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey50FieldKey50Shift = 0
	RegisterKey50FieldKey50Mask  = 0xffff
)

func (r *RegisterKey50Type) GetKey50() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey50FieldKey50Mask) >> RegisterKey50FieldKey50Shift)
}

// RegisterKey51Type Bits 31:16 of OTP access key 5 (ECC)
type RegisterKey51Type uint16

func (r *RegisterKey51Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey51Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey51Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey51Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey51Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey51FieldKey51Shift = 0
	RegisterKey51FieldKey51Mask  = 0xffff
)

func (r *RegisterKey51Type) GetKey51() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey51FieldKey51Mask) >> RegisterKey51FieldKey51Shift)
}

// RegisterKey52Type Bits 47:32 of OTP access key 5 (ECC)
type RegisterKey52Type uint16

func (r *RegisterKey52Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey52Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey52Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey52Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey52Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey52FieldKey52Shift = 0
	RegisterKey52FieldKey52Mask  = 0xffff
)

func (r *RegisterKey52Type) GetKey52() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey52FieldKey52Mask) >> RegisterKey52FieldKey52Shift)
}

// RegisterKey53Type Bits 63:48 of OTP access key 5 (ECC)
type RegisterKey53Type uint16

func (r *RegisterKey53Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey53Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey53Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey53Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey53Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey53FieldKey53Shift = 0
	RegisterKey53FieldKey53Mask  = 0xffff
)

func (r *RegisterKey53Type) GetKey53() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey53FieldKey53Mask) >> RegisterKey53FieldKey53Shift)
}

// RegisterKey54Type Bits 79:64 of OTP access key 5 (ECC)
type RegisterKey54Type uint16

func (r *RegisterKey54Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey54Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey54Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey54Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey54Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey54FieldKey54Shift = 0
	RegisterKey54FieldKey54Mask  = 0xffff
)

func (r *RegisterKey54Type) GetKey54() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey54FieldKey54Mask) >> RegisterKey54FieldKey54Shift)
}

// RegisterKey55Type Bits 95:80 of OTP access key 5 (ECC)
type RegisterKey55Type uint16

func (r *RegisterKey55Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey55Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey55Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey55Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey55Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey55FieldKey55Shift = 0
	RegisterKey55FieldKey55Mask  = 0xffff
)

func (r *RegisterKey55Type) GetKey55() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey55FieldKey55Mask) >> RegisterKey55FieldKey55Shift)
}

// RegisterKey56Type Bits 111:96 of OTP access key 5 (ECC)
type RegisterKey56Type uint16

func (r *RegisterKey56Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey56Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey56Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey56Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey56Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey56FieldKey56Shift = 0
	RegisterKey56FieldKey56Mask  = 0xffff
)

func (r *RegisterKey56Type) GetKey56() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey56FieldKey56Mask) >> RegisterKey56FieldKey56Shift)
}

// RegisterKey57Type Bits 127:112 of OTP access key 5 (ECC)
type RegisterKey57Type uint16

func (r *RegisterKey57Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey57Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey57Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey57Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey57Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey57FieldKey57Shift = 0
	RegisterKey57FieldKey57Mask  = 0xffff
)

func (r *RegisterKey57Type) GetKey57() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey57FieldKey57Mask) >> RegisterKey57FieldKey57Shift)
}

// RegisterKey60Type Bits 15:0 of OTP access key 6 (ECC)
type RegisterKey60Type uint16

func (r *RegisterKey60Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey60Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey60Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey60Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey60Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey60FieldKey60Shift = 0
	RegisterKey60FieldKey60Mask  = 0xffff
)

func (r *RegisterKey60Type) GetKey60() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey60FieldKey60Mask) >> RegisterKey60FieldKey60Shift)
}

// RegisterKey61Type Bits 31:16 of OTP access key 6 (ECC)
type RegisterKey61Type uint16

func (r *RegisterKey61Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey61Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey61Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey61Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey61Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey61FieldKey61Shift = 0
	RegisterKey61FieldKey61Mask  = 0xffff
)

func (r *RegisterKey61Type) GetKey61() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey61FieldKey61Mask) >> RegisterKey61FieldKey61Shift)
}

// RegisterKey62Type Bits 47:32 of OTP access key 6 (ECC)
type RegisterKey62Type uint16

func (r *RegisterKey62Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey62Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey62Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey62Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey62Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey62FieldKey62Shift = 0
	RegisterKey62FieldKey62Mask  = 0xffff
)

func (r *RegisterKey62Type) GetKey62() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey62FieldKey62Mask) >> RegisterKey62FieldKey62Shift)
}

// RegisterKey63Type Bits 63:48 of OTP access key 6 (ECC)
type RegisterKey63Type uint16

func (r *RegisterKey63Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey63Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey63Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey63Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey63Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey63FieldKey63Shift = 0
	RegisterKey63FieldKey63Mask  = 0xffff
)

func (r *RegisterKey63Type) GetKey63() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey63FieldKey63Mask) >> RegisterKey63FieldKey63Shift)
}

// RegisterKey64Type Bits 79:64 of OTP access key 6 (ECC)
type RegisterKey64Type uint16

func (r *RegisterKey64Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey64Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey64Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey64Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey64Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey64FieldKey64Shift = 0
	RegisterKey64FieldKey64Mask  = 0xffff
)

func (r *RegisterKey64Type) GetKey64() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey64FieldKey64Mask) >> RegisterKey64FieldKey64Shift)
}

// RegisterKey65Type Bits 95:80 of OTP access key 6 (ECC)
type RegisterKey65Type uint16

func (r *RegisterKey65Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey65Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey65Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey65Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey65Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey65FieldKey65Shift = 0
	RegisterKey65FieldKey65Mask  = 0xffff
)

func (r *RegisterKey65Type) GetKey65() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey65FieldKey65Mask) >> RegisterKey65FieldKey65Shift)
}

// RegisterKey66Type Bits 111:96 of OTP access key 6 (ECC)
type RegisterKey66Type uint16

func (r *RegisterKey66Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey66Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey66Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey66Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey66Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey66FieldKey66Shift = 0
	RegisterKey66FieldKey66Mask  = 0xffff
)

func (r *RegisterKey66Type) GetKey66() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey66FieldKey66Mask) >> RegisterKey66FieldKey66Shift)
}

// RegisterKey67Type Bits 127:112 of OTP access key 6 (ECC)
type RegisterKey67Type uint16

func (r *RegisterKey67Type) Load() uint16 {
	return volatile.LoadUint16((*uint16)(r))
}

func (r *RegisterKey67Type) Store(value uint16) {
	volatile.StoreUint16((*uint16)(r), value)
}

func (r *RegisterKey67Type) StoreBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value|mask)
}

func (r *RegisterKey67Type) ClearBits(mask uint16) {
	value := volatile.LoadUint16((*uint16)(r))
	volatile.StoreUint16((*uint16)(r), value&^mask)
}

func (r *RegisterKey67Type) HasBits(mask uint16) bool {
	value := volatile.LoadUint16((*uint16)(r))
	return value&mask != 0
}

const (
	RegisterKey67FieldKey67Shift = 0
	RegisterKey67FieldKey67Mask  = 0xffff
)

func (r *RegisterKey67Type) GetKey67() uint16 {
	return uint16((volatile.LoadUint16((*uint16)(r)) & RegisterKey67FieldKey67Mask) >> RegisterKey67FieldKey67Shift)
}
