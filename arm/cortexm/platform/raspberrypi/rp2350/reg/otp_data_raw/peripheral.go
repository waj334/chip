//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package otp_data_raw

import (
	"unsafe"
	"volatile"
)

var (
	OtpDataRaw = (*_otpDataRaw)(unsafe.Pointer(uintptr(0x40134000)))
)

type _otpDataRaw struct {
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
	_                      [16]byte
	Rosccalib              RegisterRosccalibType
	Lposccalib             RegisterLposccalibType
	_                      [24]byte
	Numgpios               RegisterNumgpiosType
	_                      [116]byte
	Infocrc0               RegisterInfocrc0Type
	Infocrc1               RegisterInfocrc1Type
	Crit0                  RegisterCrit0Type
	Crit0r1                RegisterCrit0r1Type
	Crit0r2                RegisterCrit0r2Type
	Crit0r3                RegisterCrit0r3Type
	Crit0r4                RegisterCrit0r4Type
	Crit0r5                RegisterCrit0r5Type
	Crit0r6                RegisterCrit0r6Type
	Crit0r7                RegisterCrit0r7Type
	Crit1                  RegisterCrit1Type
	Crit1r1                RegisterCrit1r1Type
	Crit1r2                RegisterCrit1r2Type
	Crit1r3                RegisterCrit1r3Type
	Crit1r4                RegisterCrit1r4Type
	Crit1r5                RegisterCrit1r5Type
	Crit1r6                RegisterCrit1r6Type
	Crit1r7                RegisterCrit1r7Type
	Bootflags0             RegisterBootflags0Type
	Bootflags0r1           RegisterBootflags0r1Type
	Bootflags0r2           RegisterBootflags0r2Type
	Bootflags1             RegisterBootflags1Type
	Bootflags1r1           RegisterBootflags1r1Type
	Bootflags1r2           RegisterBootflags1r2Type
	Defaultbootversion0    RegisterDefaultbootversion0Type
	Defaultbootversion0r1  RegisterDefaultbootversion0r1Type
	Defaultbootversion0r2  RegisterDefaultbootversion0r2Type
	Defaultbootversion1    RegisterDefaultbootversion1Type
	Defaultbootversion1r1  RegisterDefaultbootversion1r1Type
	Defaultbootversion1r2  RegisterDefaultbootversion1r2Type
	Flashdevinfo           RegisterFlashdevinfoType
	Flashpartitionslotsize RegisterFlashpartitionslotsizeType
	Bootselledcfg          RegisterBootselledcfgType
	Bootselpllcfg          RegisterBootselpllcfgType
	Bootselxosccfg         RegisterBootselxosccfgType
	Usbbootflags           RegisterUsbbootflagsType
	Usbbootflagsr1         RegisterUsbbootflagsr1Type
	Usbbootflagsr2         RegisterUsbbootflagsr2Type
	Usbwhitelabeladdr      RegisterUsbwhitelabeladdrType
	_                      [4]byte
	Otpbootsrc             RegisterOtpbootsrcType
	Otpbootlen             RegisterOtpbootlenType
	Otpbootdst0            RegisterOtpbootdst0Type
	Otpbootdst1            RegisterOtpbootdst1Type
	Mac0                   RegisterMac0Type
	Mac1                   RegisterMac1Type
	Mac2                   RegisterMac2Type
	_                      [108]byte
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
	_                      [14880]byte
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
	_                      [4]byte
	Key1valid              RegisterKey1validType
	Key2valid              RegisterKey2validType
	Key3valid              RegisterKey3validType
	Key4valid              RegisterKey4validType
	Key5valid              RegisterKey5validType
	Key6valid              RegisterKey6validType
	_                      [4]byte
	Page0lock0             RegisterPage0lock0Type
	Page0lock1             RegisterPage0lock1Type
	Page1lock0             RegisterPage1lock0Type
	Page1lock1             RegisterPage1lock1Type
	Page2lock0             RegisterPage2lock0Type
	Page2lock1             RegisterPage2lock1Type
	Page3lock0             RegisterPage3lock0Type
	Page3lock1             RegisterPage3lock1Type
	Page4lock0             RegisterPage4lock0Type
	Page4lock1             RegisterPage4lock1Type
	Page5lock0             RegisterPage5lock0Type
	Page5lock1             RegisterPage5lock1Type
	Page6lock0             RegisterPage6lock0Type
	Page6lock1             RegisterPage6lock1Type
	Page7lock0             RegisterPage7lock0Type
	Page7lock1             RegisterPage7lock1Type
	Page8lock0             RegisterPage8lock0Type
	Page8lock1             RegisterPage8lock1Type
	Page9lock0             RegisterPage9lock0Type
	Page9lock1             RegisterPage9lock1Type
	Page10lock0            RegisterPage10lock0Type
	Page10lock1            RegisterPage10lock1Type
	Page11lock0            RegisterPage11lock0Type
	Page11lock1            RegisterPage11lock1Type
	Page12lock0            RegisterPage12lock0Type
	Page12lock1            RegisterPage12lock1Type
	Page13lock0            RegisterPage13lock0Type
	Page13lock1            RegisterPage13lock1Type
	Page14lock0            RegisterPage14lock0Type
	Page14lock1            RegisterPage14lock1Type
	Page15lock0            RegisterPage15lock0Type
	Page15lock1            RegisterPage15lock1Type
	Page16lock0            RegisterPage16lock0Type
	Page16lock1            RegisterPage16lock1Type
	Page17lock0            RegisterPage17lock0Type
	Page17lock1            RegisterPage17lock1Type
	Page18lock0            RegisterPage18lock0Type
	Page18lock1            RegisterPage18lock1Type
	Page19lock0            RegisterPage19lock0Type
	Page19lock1            RegisterPage19lock1Type
	Page20lock0            RegisterPage20lock0Type
	Page20lock1            RegisterPage20lock1Type
	Page21lock0            RegisterPage21lock0Type
	Page21lock1            RegisterPage21lock1Type
	Page22lock0            RegisterPage22lock0Type
	Page22lock1            RegisterPage22lock1Type
	Page23lock0            RegisterPage23lock0Type
	Page23lock1            RegisterPage23lock1Type
	Page24lock0            RegisterPage24lock0Type
	Page24lock1            RegisterPage24lock1Type
	Page25lock0            RegisterPage25lock0Type
	Page25lock1            RegisterPage25lock1Type
	Page26lock0            RegisterPage26lock0Type
	Page26lock1            RegisterPage26lock1Type
	Page27lock0            RegisterPage27lock0Type
	Page27lock1            RegisterPage27lock1Type
	Page28lock0            RegisterPage28lock0Type
	Page28lock1            RegisterPage28lock1Type
	Page29lock0            RegisterPage29lock0Type
	Page29lock1            RegisterPage29lock1Type
	Page30lock0            RegisterPage30lock0Type
	Page30lock1            RegisterPage30lock1Type
	Page31lock0            RegisterPage31lock0Type
	Page31lock1            RegisterPage31lock1Type
	Page32lock0            RegisterPage32lock0Type
	Page32lock1            RegisterPage32lock1Type
	Page33lock0            RegisterPage33lock0Type
	Page33lock1            RegisterPage33lock1Type
	Page34lock0            RegisterPage34lock0Type
	Page34lock1            RegisterPage34lock1Type
	Page35lock0            RegisterPage35lock0Type
	Page35lock1            RegisterPage35lock1Type
	Page36lock0            RegisterPage36lock0Type
	Page36lock1            RegisterPage36lock1Type
	Page37lock0            RegisterPage37lock0Type
	Page37lock1            RegisterPage37lock1Type
	Page38lock0            RegisterPage38lock0Type
	Page38lock1            RegisterPage38lock1Type
	Page39lock0            RegisterPage39lock0Type
	Page39lock1            RegisterPage39lock1Type
	Page40lock0            RegisterPage40lock0Type
	Page40lock1            RegisterPage40lock1Type
	Page41lock0            RegisterPage41lock0Type
	Page41lock1            RegisterPage41lock1Type
	Page42lock0            RegisterPage42lock0Type
	Page42lock1            RegisterPage42lock1Type
	Page43lock0            RegisterPage43lock0Type
	Page43lock1            RegisterPage43lock1Type
	Page44lock0            RegisterPage44lock0Type
	Page44lock1            RegisterPage44lock1Type
	Page45lock0            RegisterPage45lock0Type
	Page45lock1            RegisterPage45lock1Type
	Page46lock0            RegisterPage46lock0Type
	Page46lock1            RegisterPage46lock1Type
	Page47lock0            RegisterPage47lock0Type
	Page47lock1            RegisterPage47lock1Type
	Page48lock0            RegisterPage48lock0Type
	Page48lock1            RegisterPage48lock1Type
	Page49lock0            RegisterPage49lock0Type
	Page49lock1            RegisterPage49lock1Type
	Page50lock0            RegisterPage50lock0Type
	Page50lock1            RegisterPage50lock1Type
	Page51lock0            RegisterPage51lock0Type
	Page51lock1            RegisterPage51lock1Type
	Page52lock0            RegisterPage52lock0Type
	Page52lock1            RegisterPage52lock1Type
	Page53lock0            RegisterPage53lock0Type
	Page53lock1            RegisterPage53lock1Type
	Page54lock0            RegisterPage54lock0Type
	Page54lock1            RegisterPage54lock1Type
	Page55lock0            RegisterPage55lock0Type
	Page55lock1            RegisterPage55lock1Type
	Page56lock0            RegisterPage56lock0Type
	Page56lock1            RegisterPage56lock1Type
	Page57lock0            RegisterPage57lock0Type
	Page57lock1            RegisterPage57lock1Type
	Page58lock0            RegisterPage58lock0Type
	Page58lock1            RegisterPage58lock1Type
	Page59lock0            RegisterPage59lock0Type
	Page59lock1            RegisterPage59lock1Type
	Page60lock0            RegisterPage60lock0Type
	Page60lock1            RegisterPage60lock1Type
	Page61lock0            RegisterPage61lock0Type
	Page61lock1            RegisterPage61lock1Type
	Page62lock0            RegisterPage62lock0Type
	Page62lock1            RegisterPage62lock1Type
	Page63lock0            RegisterPage63lock0Type
	Page63lock1            RegisterPage63lock1Type
}

// RegisterChipid0Type Bits 15:0 of public device ID. (ECC) The CHIPID0..3 rows contain a 64-bit random identifier for this chip, which can be read from the USB bootloader PICOBOOT interface or from the get_sys_info ROM API. The number of random bits makes the occurrence of twins exceedingly unlikely: for example, a fleet of a hundred million devices has a 99.97% probability of no twinned IDs. This is estimated to be lower than the occurrence of process errors in the assignment of sequential random IDs, and for practical purposes CHIPID may be treated as unique.
type RegisterChipid0Type uint32

func (r *RegisterChipid0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChipid0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChipid0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChipid0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChipid0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChipid0FieldChipid0Shift = 0
	RegisterChipid0FieldChipid0Mask  = 0xffff
)

func (r *RegisterChipid0Type) GetChipid0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChipid0FieldChipid0Mask) >> RegisterChipid0FieldChipid0Shift)
}

const (
	RegisterChipid0FieldEccShift = 16
	RegisterChipid0FieldEccMask  = 0xff0000
)

func (r *RegisterChipid0Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChipid0FieldEccMask) >> RegisterChipid0FieldEccShift)
}

// RegisterChipid1Type Bits 31:16 of public device ID (ECC)
type RegisterChipid1Type uint32

func (r *RegisterChipid1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChipid1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChipid1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChipid1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChipid1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChipid1FieldChipid1Shift = 0
	RegisterChipid1FieldChipid1Mask  = 0xffff
)

func (r *RegisterChipid1Type) GetChipid1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChipid1FieldChipid1Mask) >> RegisterChipid1FieldChipid1Shift)
}

const (
	RegisterChipid1FieldEccShift = 16
	RegisterChipid1FieldEccMask  = 0xff0000
)

func (r *RegisterChipid1Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChipid1FieldEccMask) >> RegisterChipid1FieldEccShift)
}

// RegisterChipid2Type Bits 47:32 of public device ID (ECC)
type RegisterChipid2Type uint32

func (r *RegisterChipid2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChipid2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChipid2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChipid2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChipid2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChipid2FieldChipid2Shift = 0
	RegisterChipid2FieldChipid2Mask  = 0xffff
)

func (r *RegisterChipid2Type) GetChipid2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChipid2FieldChipid2Mask) >> RegisterChipid2FieldChipid2Shift)
}

const (
	RegisterChipid2FieldEccShift = 16
	RegisterChipid2FieldEccMask  = 0xff0000
)

func (r *RegisterChipid2Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChipid2FieldEccMask) >> RegisterChipid2FieldEccShift)
}

// RegisterChipid3Type Bits 63:48 of public device ID (ECC)
type RegisterChipid3Type uint32

func (r *RegisterChipid3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChipid3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChipid3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChipid3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChipid3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChipid3FieldChipid3Shift = 0
	RegisterChipid3FieldChipid3Mask  = 0xffff
)

func (r *RegisterChipid3Type) GetChipid3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterChipid3FieldChipid3Mask) >> RegisterChipid3FieldChipid3Shift)
}

const (
	RegisterChipid3FieldEccShift = 16
	RegisterChipid3FieldEccMask  = 0xff0000
)

func (r *RegisterChipid3Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChipid3FieldEccMask) >> RegisterChipid3FieldEccShift)
}

// RegisterRandid0Type Bits 15:0 of private per-device random number (ECC) The RANDID0..7 rows form a 128-bit random number generated during device test. This ID is not exposed through the USB PICOBOOT GET_INFO command or the ROM `get_sys_info()` API. However note that the USB PICOBOOT OTP access point can read the entirety of page 0, so this value is not meaningfully private unless the USB PICOBOOT interface is disabled via the DISABLE_BOOTSEL_USB_PICOBOOT_IFC flag in BOOT_FLAGS0.
type RegisterRandid0Type uint32

func (r *RegisterRandid0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRandid0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRandid0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRandid0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRandid0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRandid0FieldRandid0Shift = 0
	RegisterRandid0FieldRandid0Mask  = 0xffff
)

func (r *RegisterRandid0Type) GetRandid0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRandid0FieldRandid0Mask) >> RegisterRandid0FieldRandid0Shift)
}

const (
	RegisterRandid0FieldEccShift = 16
	RegisterRandid0FieldEccMask  = 0xff0000
)

func (r *RegisterRandid0Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRandid0FieldEccMask) >> RegisterRandid0FieldEccShift)
}

// RegisterRandid1Type Bits 31:16 of private per-device random number (ECC)
type RegisterRandid1Type uint32

func (r *RegisterRandid1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRandid1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRandid1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRandid1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRandid1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRandid1FieldRandid1Shift = 0
	RegisterRandid1FieldRandid1Mask  = 0xffff
)

func (r *RegisterRandid1Type) GetRandid1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRandid1FieldRandid1Mask) >> RegisterRandid1FieldRandid1Shift)
}

const (
	RegisterRandid1FieldEccShift = 16
	RegisterRandid1FieldEccMask  = 0xff0000
)

func (r *RegisterRandid1Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRandid1FieldEccMask) >> RegisterRandid1FieldEccShift)
}

// RegisterRandid2Type Bits 47:32 of private per-device random number (ECC)
type RegisterRandid2Type uint32

func (r *RegisterRandid2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRandid2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRandid2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRandid2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRandid2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRandid2FieldRandid2Shift = 0
	RegisterRandid2FieldRandid2Mask  = 0xffff
)

func (r *RegisterRandid2Type) GetRandid2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRandid2FieldRandid2Mask) >> RegisterRandid2FieldRandid2Shift)
}

const (
	RegisterRandid2FieldEccShift = 16
	RegisterRandid2FieldEccMask  = 0xff0000
)

func (r *RegisterRandid2Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRandid2FieldEccMask) >> RegisterRandid2FieldEccShift)
}

// RegisterRandid3Type Bits 63:48 of private per-device random number (ECC)
type RegisterRandid3Type uint32

func (r *RegisterRandid3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRandid3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRandid3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRandid3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRandid3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRandid3FieldRandid3Shift = 0
	RegisterRandid3FieldRandid3Mask  = 0xffff
)

func (r *RegisterRandid3Type) GetRandid3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRandid3FieldRandid3Mask) >> RegisterRandid3FieldRandid3Shift)
}

const (
	RegisterRandid3FieldEccShift = 16
	RegisterRandid3FieldEccMask  = 0xff0000
)

func (r *RegisterRandid3Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRandid3FieldEccMask) >> RegisterRandid3FieldEccShift)
}

// RegisterRandid4Type Bits 79:64 of private per-device random number (ECC)
type RegisterRandid4Type uint32

func (r *RegisterRandid4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRandid4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRandid4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRandid4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRandid4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRandid4FieldRandid4Shift = 0
	RegisterRandid4FieldRandid4Mask  = 0xffff
)

func (r *RegisterRandid4Type) GetRandid4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRandid4FieldRandid4Mask) >> RegisterRandid4FieldRandid4Shift)
}

const (
	RegisterRandid4FieldEccShift = 16
	RegisterRandid4FieldEccMask  = 0xff0000
)

func (r *RegisterRandid4Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRandid4FieldEccMask) >> RegisterRandid4FieldEccShift)
}

// RegisterRandid5Type Bits 95:80 of private per-device random number (ECC)
type RegisterRandid5Type uint32

func (r *RegisterRandid5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRandid5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRandid5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRandid5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRandid5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRandid5FieldRandid5Shift = 0
	RegisterRandid5FieldRandid5Mask  = 0xffff
)

func (r *RegisterRandid5Type) GetRandid5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRandid5FieldRandid5Mask) >> RegisterRandid5FieldRandid5Shift)
}

const (
	RegisterRandid5FieldEccShift = 16
	RegisterRandid5FieldEccMask  = 0xff0000
)

func (r *RegisterRandid5Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRandid5FieldEccMask) >> RegisterRandid5FieldEccShift)
}

// RegisterRandid6Type Bits 111:96 of private per-device random number (ECC)
type RegisterRandid6Type uint32

func (r *RegisterRandid6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRandid6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRandid6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRandid6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRandid6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRandid6FieldRandid6Shift = 0
	RegisterRandid6FieldRandid6Mask  = 0xffff
)

func (r *RegisterRandid6Type) GetRandid6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRandid6FieldRandid6Mask) >> RegisterRandid6FieldRandid6Shift)
}

const (
	RegisterRandid6FieldEccShift = 16
	RegisterRandid6FieldEccMask  = 0xff0000
)

func (r *RegisterRandid6Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRandid6FieldEccMask) >> RegisterRandid6FieldEccShift)
}

// RegisterRandid7Type Bits 127:112 of private per-device random number (ECC)
type RegisterRandid7Type uint32

func (r *RegisterRandid7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRandid7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRandid7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRandid7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRandid7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRandid7FieldRandid7Shift = 0
	RegisterRandid7FieldRandid7Mask  = 0xffff
)

func (r *RegisterRandid7Type) GetRandid7() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRandid7FieldRandid7Mask) >> RegisterRandid7FieldRandid7Shift)
}

const (
	RegisterRandid7FieldEccShift = 16
	RegisterRandid7FieldEccMask  = 0xff0000
)

func (r *RegisterRandid7Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRandid7FieldEccMask) >> RegisterRandid7FieldEccShift)
}

// RegisterRosccalibType Ring oscillator frequency in kHz, measured during manufacturing (ECC) This is measured at 1.1 V, at room temperature, with the ROSC configuration registers in their reset state.
type RegisterRosccalibType uint32

func (r *RegisterRosccalibType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRosccalibType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRosccalibType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRosccalibType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRosccalibType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRosccalibFieldRosccalibShift = 0
	RegisterRosccalibFieldRosccalibMask  = 0xffff
)

func (r *RegisterRosccalibType) GetRosccalib() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRosccalibFieldRosccalibMask) >> RegisterRosccalibFieldRosccalibShift)
}

const (
	RegisterRosccalibFieldEccShift = 16
	RegisterRosccalibFieldEccMask  = 0xff0000
)

func (r *RegisterRosccalibType) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRosccalibFieldEccMask) >> RegisterRosccalibFieldEccShift)
}

// RegisterLposccalibType Low-power oscillator frequency in Hz, measured during manufacturing (ECC) This is measured at 1.1V, at room temperature, with the LPOSC trim register in its reset state.
type RegisterLposccalibType uint32

func (r *RegisterLposccalibType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLposccalibType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLposccalibType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLposccalibType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLposccalibType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLposccalibFieldLposccalibShift = 0
	RegisterLposccalibFieldLposccalibMask  = 0xffff
)

func (r *RegisterLposccalibType) GetLposccalib() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterLposccalibFieldLposccalibMask) >> RegisterLposccalibFieldLposccalibShift)
}

const (
	RegisterLposccalibFieldEccShift = 16
	RegisterLposccalibFieldEccMask  = 0xff0000
)

func (r *RegisterLposccalibType) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLposccalibFieldEccMask) >> RegisterLposccalibFieldEccShift)
}

// RegisterNumgpiosType The number of main user GPIOs (bank 0). Should read 48 in the QFN80 package, and 30 in the QFN60 package. (ECC)
type RegisterNumgpiosType uint32

func (r *RegisterNumgpiosType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNumgpiosType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNumgpiosType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNumgpiosType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNumgpiosType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNumgpiosFieldNumgpiosShift = 0
	RegisterNumgpiosFieldNumgpiosMask  = 0xff
)

func (r *RegisterNumgpiosType) GetNumgpios() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNumgpiosFieldNumgpiosMask) >> RegisterNumgpiosFieldNumgpiosShift)
}

const (
	RegisterNumgpiosFieldEccShift = 16
	RegisterNumgpiosFieldEccMask  = 0xff0000
)

func (r *RegisterNumgpiosType) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNumgpiosFieldEccMask) >> RegisterNumgpiosFieldEccShift)
}

// RegisterInfocrc0Type Lower 16 bits of CRC32 of OTP addresses 0x00 through 0x6b (polynomial 0x4c11db7, input reflected, output reflected, seed all-ones, final XOR all-ones) (ECC)
type RegisterInfocrc0Type uint32

func (r *RegisterInfocrc0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInfocrc0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInfocrc0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInfocrc0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInfocrc0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInfocrc0FieldInfocrc0Shift = 0
	RegisterInfocrc0FieldInfocrc0Mask  = 0xffff
)

func (r *RegisterInfocrc0Type) GetInfocrc0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterInfocrc0FieldInfocrc0Mask) >> RegisterInfocrc0FieldInfocrc0Shift)
}

const (
	RegisterInfocrc0FieldEccShift = 16
	RegisterInfocrc0FieldEccMask  = 0xff0000
)

func (r *RegisterInfocrc0Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInfocrc0FieldEccMask) >> RegisterInfocrc0FieldEccShift)
}

// RegisterInfocrc1Type Upper 16 bits of CRC32 of OTP addresses 0x00 through 0x6b (ECC)
type RegisterInfocrc1Type uint32

func (r *RegisterInfocrc1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterInfocrc1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterInfocrc1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterInfocrc1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterInfocrc1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterInfocrc1FieldInfocrc1Shift = 0
	RegisterInfocrc1FieldInfocrc1Mask  = 0xffff
)

func (r *RegisterInfocrc1Type) GetInfocrc1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterInfocrc1FieldInfocrc1Mask) >> RegisterInfocrc1FieldInfocrc1Shift)
}

const (
	RegisterInfocrc1FieldEccShift = 16
	RegisterInfocrc1FieldEccMask  = 0xff0000
)

func (r *RegisterInfocrc1Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterInfocrc1FieldEccMask) >> RegisterInfocrc1FieldEccShift)
}

// RegisterCrit0Type Page 0 critical boot flags (RBIT-8)
type RegisterCrit0Type uint32

func (r *RegisterCrit0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrit0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrit0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrit0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrit0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrit0FieldArmdisableShift = 0
	RegisterCrit0FieldArmdisableMask  = 0x1
)

// GetArmdisable Permanently disable ARM processors (Cortex-M33)
func (r *RegisterCrit0Type) GetArmdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrit0FieldArmdisableMask) != 0
}

const (
	RegisterCrit0FieldRiscvdisableShift = 1
	RegisterCrit0FieldRiscvdisableMask  = 0x2
)

// GetRiscvdisable Permanently disable RISC-V processors (Hazard3)
func (r *RegisterCrit0Type) GetRiscvdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrit0FieldRiscvdisableMask) != 0
}

// RegisterCrit0r1Type Redundant copy of CRIT0
type RegisterCrit0r1Type uint32

func (r *RegisterCrit0r1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrit0r1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrit0r1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrit0r1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrit0r1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrit0r1FieldCrit0r1Shift = 0
	RegisterCrit0r1FieldCrit0r1Mask  = 0xffffff
)

func (r *RegisterCrit0r1Type) GetCrit0r1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrit0r1FieldCrit0r1Mask) >> RegisterCrit0r1FieldCrit0r1Shift)
}

// RegisterCrit0r2Type Redundant copy of CRIT0
type RegisterCrit0r2Type uint32

func (r *RegisterCrit0r2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrit0r2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrit0r2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrit0r2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrit0r2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrit0r2FieldCrit0r2Shift = 0
	RegisterCrit0r2FieldCrit0r2Mask  = 0xffffff
)

func (r *RegisterCrit0r2Type) GetCrit0r2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrit0r2FieldCrit0r2Mask) >> RegisterCrit0r2FieldCrit0r2Shift)
}

// RegisterCrit0r3Type Redundant copy of CRIT0
type RegisterCrit0r3Type uint32

func (r *RegisterCrit0r3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrit0r3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrit0r3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrit0r3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrit0r3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrit0r3FieldCrit0r3Shift = 0
	RegisterCrit0r3FieldCrit0r3Mask  = 0xffffff
)

func (r *RegisterCrit0r3Type) GetCrit0r3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrit0r3FieldCrit0r3Mask) >> RegisterCrit0r3FieldCrit0r3Shift)
}

// RegisterCrit0r4Type Redundant copy of CRIT0
type RegisterCrit0r4Type uint32

func (r *RegisterCrit0r4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrit0r4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrit0r4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrit0r4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrit0r4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrit0r4FieldCrit0r4Shift = 0
	RegisterCrit0r4FieldCrit0r4Mask  = 0xffffff
)

func (r *RegisterCrit0r4Type) GetCrit0r4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrit0r4FieldCrit0r4Mask) >> RegisterCrit0r4FieldCrit0r4Shift)
}

// RegisterCrit0r5Type Redundant copy of CRIT0
type RegisterCrit0r5Type uint32

func (r *RegisterCrit0r5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrit0r5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrit0r5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrit0r5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrit0r5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrit0r5FieldCrit0r5Shift = 0
	RegisterCrit0r5FieldCrit0r5Mask  = 0xffffff
)

func (r *RegisterCrit0r5Type) GetCrit0r5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrit0r5FieldCrit0r5Mask) >> RegisterCrit0r5FieldCrit0r5Shift)
}

// RegisterCrit0r6Type Redundant copy of CRIT0
type RegisterCrit0r6Type uint32

func (r *RegisterCrit0r6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrit0r6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrit0r6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrit0r6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrit0r6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrit0r6FieldCrit0r6Shift = 0
	RegisterCrit0r6FieldCrit0r6Mask  = 0xffffff
)

func (r *RegisterCrit0r6Type) GetCrit0r6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrit0r6FieldCrit0r6Mask) >> RegisterCrit0r6FieldCrit0r6Shift)
}

// RegisterCrit0r7Type Redundant copy of CRIT0
type RegisterCrit0r7Type uint32

func (r *RegisterCrit0r7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrit0r7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrit0r7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrit0r7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrit0r7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrit0r7FieldCrit0r7Shift = 0
	RegisterCrit0r7FieldCrit0r7Mask  = 0xffffff
)

func (r *RegisterCrit0r7Type) GetCrit0r7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrit0r7FieldCrit0r7Mask) >> RegisterCrit0r7FieldCrit0r7Shift)
}

// RegisterCrit1Type Page 1 critical boot flags (RBIT-8)
type RegisterCrit1Type uint32

func (r *RegisterCrit1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrit1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrit1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrit1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrit1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrit1FieldSecurebootenableShift = 0
	RegisterCrit1FieldSecurebootenableMask  = 0x1
)

// GetSecurebootenable Enable boot signature enforcement, and permanently disable the RISC-V cores.
func (r *RegisterCrit1Type) GetSecurebootenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrit1FieldSecurebootenableMask) != 0
}

const (
	RegisterCrit1FieldSecuredebugdisableShift = 1
	RegisterCrit1FieldSecuredebugdisableMask  = 0x2
)

// GetSecuredebugdisable Disable Secure debug access
func (r *RegisterCrit1Type) GetSecuredebugdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrit1FieldSecuredebugdisableMask) != 0
}

const (
	RegisterCrit1FieldDebugdisableShift = 2
	RegisterCrit1FieldDebugdisableMask  = 0x4
)

// GetDebugdisable Disable all debug access
func (r *RegisterCrit1Type) GetDebugdisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrit1FieldDebugdisableMask) != 0
}

const (
	RegisterCrit1FieldBootarchShift = 3
	RegisterCrit1FieldBootarchMask  = 0x8
)

// GetBootarch Set the default boot architecture, 0=ARM 1=RISC-V. Ignored if ARM_DISABLE, RISCV_DISABLE or SECURE_BOOT_ENABLE is set.
func (r *RegisterCrit1Type) GetBootarch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrit1FieldBootarchMask) != 0
}

const (
	RegisterCrit1FieldGlitchdetectorenableShift = 4
	RegisterCrit1FieldGlitchdetectorenableMask  = 0x10
)

// GetGlitchdetectorenable Arm the glitch detectors to reset the system if an abnormal clock/power event is observed.
func (r *RegisterCrit1Type) GetGlitchdetectorenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCrit1FieldGlitchdetectorenableMask) != 0
}

const (
	RegisterCrit1FieldGlitchdetectorsensShift = 5
	RegisterCrit1FieldGlitchdetectorsensMask  = 0x60
)

// GetGlitchdetectorsens Increase the sensitivity of the glitch detectors from their default.
func (r *RegisterCrit1Type) GetGlitchdetectorsens() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCrit1FieldGlitchdetectorsensMask) >> RegisterCrit1FieldGlitchdetectorsensShift)
}

// RegisterCrit1r1Type Redundant copy of CRIT1
type RegisterCrit1r1Type uint32

func (r *RegisterCrit1r1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrit1r1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrit1r1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrit1r1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrit1r1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrit1r1FieldCrit1r1Shift = 0
	RegisterCrit1r1FieldCrit1r1Mask  = 0xffffff
)

func (r *RegisterCrit1r1Type) GetCrit1r1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrit1r1FieldCrit1r1Mask) >> RegisterCrit1r1FieldCrit1r1Shift)
}

// RegisterCrit1r2Type Redundant copy of CRIT1
type RegisterCrit1r2Type uint32

func (r *RegisterCrit1r2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrit1r2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrit1r2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrit1r2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrit1r2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrit1r2FieldCrit1r2Shift = 0
	RegisterCrit1r2FieldCrit1r2Mask  = 0xffffff
)

func (r *RegisterCrit1r2Type) GetCrit1r2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrit1r2FieldCrit1r2Mask) >> RegisterCrit1r2FieldCrit1r2Shift)
}

// RegisterCrit1r3Type Redundant copy of CRIT1
type RegisterCrit1r3Type uint32

func (r *RegisterCrit1r3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrit1r3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrit1r3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrit1r3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrit1r3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrit1r3FieldCrit1r3Shift = 0
	RegisterCrit1r3FieldCrit1r3Mask  = 0xffffff
)

func (r *RegisterCrit1r3Type) GetCrit1r3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrit1r3FieldCrit1r3Mask) >> RegisterCrit1r3FieldCrit1r3Shift)
}

// RegisterCrit1r4Type Redundant copy of CRIT1
type RegisterCrit1r4Type uint32

func (r *RegisterCrit1r4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrit1r4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrit1r4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrit1r4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrit1r4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrit1r4FieldCrit1r4Shift = 0
	RegisterCrit1r4FieldCrit1r4Mask  = 0xffffff
)

func (r *RegisterCrit1r4Type) GetCrit1r4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrit1r4FieldCrit1r4Mask) >> RegisterCrit1r4FieldCrit1r4Shift)
}

// RegisterCrit1r5Type Redundant copy of CRIT1
type RegisterCrit1r5Type uint32

func (r *RegisterCrit1r5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrit1r5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrit1r5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrit1r5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrit1r5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrit1r5FieldCrit1r5Shift = 0
	RegisterCrit1r5FieldCrit1r5Mask  = 0xffffff
)

func (r *RegisterCrit1r5Type) GetCrit1r5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrit1r5FieldCrit1r5Mask) >> RegisterCrit1r5FieldCrit1r5Shift)
}

// RegisterCrit1r6Type Redundant copy of CRIT1
type RegisterCrit1r6Type uint32

func (r *RegisterCrit1r6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrit1r6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrit1r6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrit1r6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrit1r6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrit1r6FieldCrit1r6Shift = 0
	RegisterCrit1r6FieldCrit1r6Mask  = 0xffffff
)

func (r *RegisterCrit1r6Type) GetCrit1r6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrit1r6FieldCrit1r6Mask) >> RegisterCrit1r6FieldCrit1r6Shift)
}

// RegisterCrit1r7Type Redundant copy of CRIT1
type RegisterCrit1r7Type uint32

func (r *RegisterCrit1r7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCrit1r7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCrit1r7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCrit1r7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCrit1r7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCrit1r7FieldCrit1r7Shift = 0
	RegisterCrit1r7FieldCrit1r7Mask  = 0xffffff
)

func (r *RegisterCrit1r7Type) GetCrit1r7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCrit1r7FieldCrit1r7Mask) >> RegisterCrit1r7FieldCrit1r7Shift)
}

// RegisterBootflags0Type Disable/Enable boot paths/features in the RP2350 mask ROM. Disables always supersede enables. Enables are provided where there are other configurations in OTP that must be valid. (RBIT-3)
type RegisterBootflags0Type uint32

func (r *RegisterBootflags0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootflags0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootflags0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootflags0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootflags0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootflags0FieldEnablebootselledShift = 1
	RegisterBootflags0FieldEnablebootselledMask  = 0x2
)

// GetEnablebootselled Enable bootloader activity LED. If set, bootsel_led_cfg is assumed to be valid
func (r *RegisterBootflags0Type) GetEnablebootselled() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldEnablebootselledMask) != 0
}

const (
	RegisterBootflags0FieldEnablebootselnondefaultpllxosccfgShift = 2
	RegisterBootflags0FieldEnablebootselnondefaultpllxosccfgMask  = 0x4
)

// GetEnablebootselnondefaultpllxosccfg Enable loading of the non-default XOSC and PLL configuration before entering BOOTSEL mode. Ensure that BOOTSEL_XOSC_CFG and BOOTSEL_PLL_CFG are correctly programmed before setting this bit. If this bit is set, user software may use the contents of BOOTSEL_PLL_CFG to calculated the expected XOSC frequency based on the fixed USB boot frequency of 48 MHz.
func (r *RegisterBootflags0Type) GetEnablebootselnondefaultpllxosccfg() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldEnablebootselnondefaultpllxosccfgMask) != 0
}

const (
	RegisterBootflags0FieldFlashiovoltage1v8Shift = 3
	RegisterBootflags0FieldFlashiovoltage1v8Mask  = 0x8
)

// GetFlashiovoltage1v8 If 1, configure the QSPI pads for 1.8 V operation when accessing flash for the first time from the bootrom, using the VOLTAGE_SELECT register for the QSPI pads bank. This slightly improves the input timing of the pads at low voltages, but does not affect their output characteristics. If 0, leave VOLTAGE_SELECT in its reset state (suitable for operation at and above 2.5 V)
func (r *RegisterBootflags0Type) GetFlashiovoltage1v8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldFlashiovoltage1v8Mask) != 0
}

const (
	RegisterBootflags0FieldFastsigcheckroscdivShift = 4
	RegisterBootflags0FieldFastsigcheckroscdivMask  = 0x10
)

// GetFastsigcheckroscdiv Enable quartering of ROSC divisor during signature check, to reduce secure boot time
func (r *RegisterBootflags0Type) GetFastsigcheckroscdiv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldFastsigcheckroscdivMask) != 0
}

const (
	RegisterBootflags0FieldFlashdevinfoenableShift = 5
	RegisterBootflags0FieldFlashdevinfoenableMask  = 0x20
)

// GetFlashdevinfoenable Mark FLASH_DEVINFO as containing valid, ECC'd data which describes external flash devices.
func (r *RegisterBootflags0Type) GetFlashdevinfoenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldFlashdevinfoenableMask) != 0
}

const (
	RegisterBootflags0FieldOverrideflashpartitionslotsizeShift = 6
	RegisterBootflags0FieldOverrideflashpartitionslotsizeMask  = 0x40
)

// GetOverrideflashpartitionslotsize Override the limit for default flash metadata scanning. The value is specified in FLASH_PARTITION_SLOT_SIZE. Make sure FLASH_PARTITION_SLOT_SIZE is valid before setting this bit
func (r *RegisterBootflags0Type) GetOverrideflashpartitionslotsize() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldOverrideflashpartitionslotsizeMask) != 0
}

const (
	RegisterBootflags0FieldSingleflashbinaryShift = 7
	RegisterBootflags0FieldSingleflashbinaryMask  = 0x80
)

// GetSingleflashbinary Restrict flash boot path to use of a single binary at the start of flash
func (r *RegisterBootflags0Type) GetSingleflashbinary() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldSingleflashbinaryMask) != 0
}

const (
	RegisterBootflags0FieldDisableautoswitcharchShift = 8
	RegisterBootflags0FieldDisableautoswitcharchMask  = 0x100
)

// GetDisableautoswitcharch Disable auto-switch of CPU architecture on boot when the (only) binary to be booted is for the other Arm/RISC-V architecture and both architectures are enabled
func (r *RegisterBootflags0Type) GetDisableautoswitcharch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldDisableautoswitcharchMask) != 0
}

const (
	RegisterBootflags0FieldSecurepartitiontableShift = 9
	RegisterBootflags0FieldSecurepartitiontableMask  = 0x200
)

// GetSecurepartitiontable Require a partition table to be signed
func (r *RegisterBootflags0Type) GetSecurepartitiontable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldSecurepartitiontableMask) != 0
}

const (
	RegisterBootflags0FieldHashedpartitiontableShift = 10
	RegisterBootflags0FieldHashedpartitiontableMask  = 0x400
)

// GetHashedpartitiontable Require a partition table to be hashed (if not signed)
func (r *RegisterBootflags0Type) GetHashedpartitiontable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldHashedpartitiontableMask) != 0
}

const (
	RegisterBootflags0FieldRollbackrequiredShift = 11
	RegisterBootflags0FieldRollbackrequiredMask  = 0x800
)

// GetRollbackrequired Require binaries to have a rollback version. Set automatically the first time a binary with a rollback version is booted.
func (r *RegisterBootflags0Type) GetRollbackrequired() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldRollbackrequiredMask) != 0
}

const (
	RegisterBootflags0FieldDisableflashbootShift = 12
	RegisterBootflags0FieldDisableflashbootMask  = 0x1000
)

func (r *RegisterBootflags0Type) GetDisableflashboot() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldDisableflashbootMask) != 0
}

const (
	RegisterBootflags0FieldDisableotpbootShift = 13
	RegisterBootflags0FieldDisableotpbootMask  = 0x2000
)

// GetDisableotpboot Takes precedence over ENABLE_OTP_BOOT.
func (r *RegisterBootflags0Type) GetDisableotpboot() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldDisableotpbootMask) != 0
}

const (
	RegisterBootflags0FieldEnableotpbootShift = 14
	RegisterBootflags0FieldEnableotpbootMask  = 0x4000
)

// GetEnableotpboot Enable OTP boot. A number of OTP rows specified by OTPBOOT_LEN will be loaded, starting from OTPBOOT_SRC, into the SRAM location specified by OTPBOOT_DST1 and OTPBOOT_DST0. The loaded program image is stored with ECC, 16 bits per row, and must contain a valid IMAGE_DEF. Do not set this bit without first programming an image into OTP and configuring OTPBOOT_LEN, OTPBOOT_SRC, OTPBOOT_DST0 and OTPBOOT_DST1. Note that OTPBOOT_LEN and OTPBOOT_SRC must be even numbers of OTP rows. Equivalently, the image must be a multiple of 32 bits in size, and must start at a 32-bit-aligned address in the ECC read data address window.
func (r *RegisterBootflags0Type) GetEnableotpboot() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldEnableotpbootMask) != 0
}

const (
	RegisterBootflags0FieldDisablepowerscratchShift = 15
	RegisterBootflags0FieldDisablepowerscratchMask  = 0x8000
)

func (r *RegisterBootflags0Type) GetDisablepowerscratch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldDisablepowerscratchMask) != 0
}

const (
	RegisterBootflags0FieldDisablewatchdogscratchShift = 16
	RegisterBootflags0FieldDisablewatchdogscratchMask  = 0x10000
)

func (r *RegisterBootflags0Type) GetDisablewatchdogscratch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldDisablewatchdogscratchMask) != 0
}

const (
	RegisterBootflags0FieldDisablebootselusbmsdifcShift = 17
	RegisterBootflags0FieldDisablebootselusbmsdifcMask  = 0x20000
)

func (r *RegisterBootflags0Type) GetDisablebootselusbmsdifc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldDisablebootselusbmsdifcMask) != 0
}

const (
	RegisterBootflags0FieldDisablebootselusbpicobootifcShift = 18
	RegisterBootflags0FieldDisablebootselusbpicobootifcMask  = 0x40000
)

func (r *RegisterBootflags0Type) GetDisablebootselusbpicobootifc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldDisablebootselusbpicobootifcMask) != 0
}

const (
	RegisterBootflags0FieldDisablebootseluartbootShift = 19
	RegisterBootflags0FieldDisablebootseluartbootMask  = 0x80000
)

func (r *RegisterBootflags0Type) GetDisablebootseluartboot() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldDisablebootseluartbootMask) != 0
}

const (
	RegisterBootflags0FieldDisablexipaccessonsramentryShift = 20
	RegisterBootflags0FieldDisablexipaccessonsramentryMask  = 0x100000
)

// GetDisablexipaccessonsramentry Disable all access to XIP after entering an SRAM binary. Note that this will cause bootrom APIs that access XIP to fail, including APIs that interact with the partition table.
func (r *RegisterBootflags0Type) GetDisablexipaccessonsramentry() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldDisablexipaccessonsramentryMask) != 0
}

const (
	RegisterBootflags0FieldDisablesramwindowbootShift = 21
	RegisterBootflags0FieldDisablesramwindowbootMask  = 0x200000
)

func (r *RegisterBootflags0Type) GetDisablesramwindowboot() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0FieldDisablesramwindowbootMask) != 0
}

// RegisterBootflags0r1Type Redundant copy of BOOT_FLAGS0
type RegisterBootflags0r1Type uint32

func (r *RegisterBootflags0r1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootflags0r1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootflags0r1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootflags0r1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootflags0r1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootflags0r1FieldBootflags0r1Shift = 0
	RegisterBootflags0r1FieldBootflags0r1Mask  = 0xffffff
)

func (r *RegisterBootflags0r1Type) GetBootflags0r1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0r1FieldBootflags0r1Mask) >> RegisterBootflags0r1FieldBootflags0r1Shift)
}

// RegisterBootflags0r2Type Redundant copy of BOOT_FLAGS0
type RegisterBootflags0r2Type uint32

func (r *RegisterBootflags0r2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootflags0r2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootflags0r2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootflags0r2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootflags0r2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootflags0r2FieldBootflags0r2Shift = 0
	RegisterBootflags0r2FieldBootflags0r2Mask  = 0xffffff
)

func (r *RegisterBootflags0r2Type) GetBootflags0r2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBootflags0r2FieldBootflags0r2Mask) >> RegisterBootflags0r2FieldBootflags0r2Shift)
}

// RegisterBootflags1Type Disable/Enable boot paths/features in the RP2350 mask ROM. Disables always supersede enables. Enables are provided where there are other configurations in OTP that must be valid. (RBIT-3)
type RegisterBootflags1Type uint32

func (r *RegisterBootflags1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootflags1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootflags1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootflags1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootflags1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootflags1FieldKeyvalidShift = 0
	RegisterBootflags1FieldKeyvalidMask  = 0xf
)

// GetKeyvalid Mark each of the possible boot keys as valid. The bootrom will check signatures against all valid boot keys, and ignore invalid boot keys. Each bit in this field corresponds to one of the four 256-bit boot key hashes that may be stored in page 2 of the OTP. A KEY_VALID bit is ignored if the corresponding KEY_INVALID bit is set. Boot keys are considered valid only when KEY_VALID is set and KEY_INVALID is clear. Do not mark a boot key as KEY_VALID if it does not contain a valid SHA-256 hash of your secp256k1 public key. Verify keys after programming, before setting the KEY_VALID bits -- a boot key with uncorrectable ECC faults will render your device unbootable if secure boot is enabled. Do not enable secure boot without first installing a valid key. This will render your device unbootable.
func (r *RegisterBootflags1Type) GetKeyvalid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootflags1FieldKeyvalidMask) >> RegisterBootflags1FieldKeyvalidShift)
}

const (
	RegisterBootflags1FieldKeyinvalidShift = 8
	RegisterBootflags1FieldKeyinvalidMask  = 0xf00
)

// GetKeyinvalid Mark a boot key as invalid, or prevent it from ever becoming valid. The bootrom will ignore any boot key marked as invalid during secure boot signature checks. Each bit in this field corresponds to one of the four 256-bit boot key hashes that may be stored in page 2 of the OTP. When provisioning boot keys, it's recommended to mark any boot key slots you don't intend to use as KEY_INVALID, so that spurious keys can not be installed at a later time.
func (r *RegisterBootflags1Type) GetKeyinvalid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootflags1FieldKeyinvalidMask) >> RegisterBootflags1FieldKeyinvalidShift)
}

const (
	RegisterBootflags1FieldDoubletapdelayShift = 16
	RegisterBootflags1FieldDoubletapdelayMask  = 0x70000
)

// GetDoubletapdelay Adjust how long to wait for a second reset when double tap BOOTSEL mode is enabled via DOUBLE_TAP. The minimum is 50 milliseconds, and each unit of this field adds an additional 50 milliseconds. For example, settings this field to its maximum value of 7 will cause the chip to wait for 400 milliseconds at boot to check for a second reset which requests entry to BOOTSEL mode. 200 milliseconds (DOUBLE_TAP_DELAY=3) is a good intermediate value.
func (r *RegisterBootflags1Type) GetDoubletapdelay() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootflags1FieldDoubletapdelayMask) >> RegisterBootflags1FieldDoubletapdelayShift)
}

const (
	RegisterBootflags1FieldDoubletapShift = 19
	RegisterBootflags1FieldDoubletapMask  = 0x80000
)

// GetDoubletap Enable entering BOOTSEL mode via double-tap of the RUN/RSTn pin. Adds a significant delay to boot time, as configured by DOUBLE_TAP_DELAY. This functions by waiting at startup (i.e. following a reset) to see if a second reset is applied soon afterward. The second reset is detected by the bootrom with help of the POWMAN_CHIP_RESET_DOUBLE_TAP flag, which is not reset by the external reset pin, and the bootrom enters BOOTSEL mode (NSBOOT) to await further instruction over USB or UART.
func (r *RegisterBootflags1Type) GetDoubletap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootflags1FieldDoubletapMask) != 0
}

// RegisterBootflags1r1Type Redundant copy of BOOT_FLAGS1
type RegisterBootflags1r1Type uint32

func (r *RegisterBootflags1r1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootflags1r1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootflags1r1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootflags1r1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootflags1r1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootflags1r1FieldBootflags1r1Shift = 0
	RegisterBootflags1r1FieldBootflags1r1Mask  = 0xffffff
)

func (r *RegisterBootflags1r1Type) GetBootflags1r1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBootflags1r1FieldBootflags1r1Mask) >> RegisterBootflags1r1FieldBootflags1r1Shift)
}

// RegisterBootflags1r2Type Redundant copy of BOOT_FLAGS1
type RegisterBootflags1r2Type uint32

func (r *RegisterBootflags1r2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootflags1r2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootflags1r2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootflags1r2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootflags1r2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootflags1r2FieldBootflags1r2Shift = 0
	RegisterBootflags1r2FieldBootflags1r2Mask  = 0xffffff
)

func (r *RegisterBootflags1r2Type) GetBootflags1r2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBootflags1r2FieldBootflags1r2Mask) >> RegisterBootflags1r2FieldBootflags1r2Shift)
}

// RegisterDefaultbootversion0Type Default boot version thermometer counter, bits 23:0 (RBIT-3)
type RegisterDefaultbootversion0Type uint32

func (r *RegisterDefaultbootversion0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDefaultbootversion0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDefaultbootversion0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDefaultbootversion0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDefaultbootversion0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDefaultbootversion0FieldDefaultbootversion0Shift = 0
	RegisterDefaultbootversion0FieldDefaultbootversion0Mask  = 0xffffff
)

func (r *RegisterDefaultbootversion0Type) GetDefaultbootversion0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDefaultbootversion0FieldDefaultbootversion0Mask) >> RegisterDefaultbootversion0FieldDefaultbootversion0Shift)
}

// RegisterDefaultbootversion0r1Type Redundant copy of DEFAULT_BOOT_VERSION0
type RegisterDefaultbootversion0r1Type uint32

func (r *RegisterDefaultbootversion0r1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDefaultbootversion0r1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDefaultbootversion0r1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDefaultbootversion0r1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDefaultbootversion0r1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDefaultbootversion0r1FieldDefaultbootversion0r1Shift = 0
	RegisterDefaultbootversion0r1FieldDefaultbootversion0r1Mask  = 0xffffff
)

func (r *RegisterDefaultbootversion0r1Type) GetDefaultbootversion0r1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDefaultbootversion0r1FieldDefaultbootversion0r1Mask) >> RegisterDefaultbootversion0r1FieldDefaultbootversion0r1Shift)
}

// RegisterDefaultbootversion0r2Type Redundant copy of DEFAULT_BOOT_VERSION0
type RegisterDefaultbootversion0r2Type uint32

func (r *RegisterDefaultbootversion0r2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDefaultbootversion0r2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDefaultbootversion0r2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDefaultbootversion0r2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDefaultbootversion0r2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDefaultbootversion0r2FieldDefaultbootversion0r2Shift = 0
	RegisterDefaultbootversion0r2FieldDefaultbootversion0r2Mask  = 0xffffff
)

func (r *RegisterDefaultbootversion0r2Type) GetDefaultbootversion0r2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDefaultbootversion0r2FieldDefaultbootversion0r2Mask) >> RegisterDefaultbootversion0r2FieldDefaultbootversion0r2Shift)
}

// RegisterDefaultbootversion1Type Default boot version thermometer counter, bits 47:24 (RBIT-3)
type RegisterDefaultbootversion1Type uint32

func (r *RegisterDefaultbootversion1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDefaultbootversion1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDefaultbootversion1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDefaultbootversion1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDefaultbootversion1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDefaultbootversion1FieldDefaultbootversion1Shift = 0
	RegisterDefaultbootversion1FieldDefaultbootversion1Mask  = 0xffffff
)

func (r *RegisterDefaultbootversion1Type) GetDefaultbootversion1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDefaultbootversion1FieldDefaultbootversion1Mask) >> RegisterDefaultbootversion1FieldDefaultbootversion1Shift)
}

// RegisterDefaultbootversion1r1Type Redundant copy of DEFAULT_BOOT_VERSION1
type RegisterDefaultbootversion1r1Type uint32

func (r *RegisterDefaultbootversion1r1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDefaultbootversion1r1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDefaultbootversion1r1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDefaultbootversion1r1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDefaultbootversion1r1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDefaultbootversion1r1FieldDefaultbootversion1r1Shift = 0
	RegisterDefaultbootversion1r1FieldDefaultbootversion1r1Mask  = 0xffffff
)

func (r *RegisterDefaultbootversion1r1Type) GetDefaultbootversion1r1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDefaultbootversion1r1FieldDefaultbootversion1r1Mask) >> RegisterDefaultbootversion1r1FieldDefaultbootversion1r1Shift)
}

// RegisterDefaultbootversion1r2Type Redundant copy of DEFAULT_BOOT_VERSION1
type RegisterDefaultbootversion1r2Type uint32

func (r *RegisterDefaultbootversion1r2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDefaultbootversion1r2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDefaultbootversion1r2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDefaultbootversion1r2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDefaultbootversion1r2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDefaultbootversion1r2FieldDefaultbootversion1r2Shift = 0
	RegisterDefaultbootversion1r2FieldDefaultbootversion1r2Mask  = 0xffffff
)

func (r *RegisterDefaultbootversion1r2Type) GetDefaultbootversion1r2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDefaultbootversion1r2FieldDefaultbootversion1r2Mask) >> RegisterDefaultbootversion1r2FieldDefaultbootversion1r2Shift)
}

// RegisterFlashdevinfoType Stores information about external flash device(s). (ECC) Assumed to be valid if BOOT_FLAGS0_FLASH_DEVINFO_ENABLE is set.
type RegisterFlashdevinfoType uint32

func (r *RegisterFlashdevinfoType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashdevinfoType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashdevinfoType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashdevinfoType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashdevinfoType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlashdevinfoFieldCs1gpioShift = 0
	RegisterFlashdevinfoFieldCs1gpioMask  = 0x3f
)

// GetCs1gpio Indicate a GPIO number to be used for the secondary flash chip select (CS1), which selects the external QSPI device mapped at system addresses 0x11000000 through 0x11ffffff. There is no such configuration for CS0, as the primary chip select has a dedicated pin. On RP2350 the permissible GPIO numbers are 0, 8, 19 and 47. Ignored if CS1_size is zero. If CS1_SIZE is nonzero, the bootrom will automatically configure this GPIO as a second chip select upon entering the flash boot path, or entering any other path that may use the QSPI flash interface, such as BOOTSEL mode (nsboot).
func (r *RegisterFlashdevinfoType) GetCs1gpio() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlashdevinfoFieldCs1gpioMask) >> RegisterFlashdevinfoFieldCs1gpioShift)
}

const (
	RegisterFlashdevinfoFieldD8herasesupportedShift = 7
	RegisterFlashdevinfoFieldD8herasesupportedMask  = 0x80
)

// GetD8herasesupported If true, all attached devices are assumed to support (or ignore, in the case of PSRAM) a block erase command with a command prefix of D8h, an erase size of 64 kiB, and a 24-bit address. Almost all 25-series flash devices support this command. If set, the bootrom will use the D8h erase command where it is able, to accelerate bulk erase operations. This makes flash programming faster. When BOOT_FLAGS0_FLASH_DEVINFO_ENABLE is not set, this field defaults to false.
func (r *RegisterFlashdevinfoType) GetD8herasesupported() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFlashdevinfoFieldD8herasesupportedMask) != 0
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
	return RegisterFlashdevinfoFieldCs0_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFlashdevinfoFieldCs0sizeMask) >> RegisterFlashdevinfoFieldCs0sizeShift)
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
	return RegisterFlashdevinfoFieldCs1_sizeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterFlashdevinfoFieldCs1sizeMask) >> RegisterFlashdevinfoFieldCs1sizeShift)
}

const (
	RegisterFlashdevinfoFieldEccShift = 16
	RegisterFlashdevinfoFieldEccMask  = 0xff0000
)

func (r *RegisterFlashdevinfoType) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlashdevinfoFieldEccMask) >> RegisterFlashdevinfoFieldEccShift)
}

// RegisterFlashpartitionslotsizeType Gap between partition table slot 0 and slot 1 at the start of flash (the default size is 4096 bytes) (ECC) Enabled by the OVERRIDE_FLASH_PARTITION_SLOT_SIZE bit in BOOT_FLAGS, the size is 4096 * (value + 1)
type RegisterFlashpartitionslotsizeType uint32

func (r *RegisterFlashpartitionslotsizeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFlashpartitionslotsizeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFlashpartitionslotsizeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFlashpartitionslotsizeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFlashpartitionslotsizeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFlashpartitionslotsizeFieldFlashpartitionslotsizeShift = 0
	RegisterFlashpartitionslotsizeFieldFlashpartitionslotsizeMask  = 0xffff
)

func (r *RegisterFlashpartitionslotsizeType) GetFlashpartitionslotsize() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFlashpartitionslotsizeFieldFlashpartitionslotsizeMask) >> RegisterFlashpartitionslotsizeFieldFlashpartitionslotsizeShift)
}

const (
	RegisterFlashpartitionslotsizeFieldEccShift = 16
	RegisterFlashpartitionslotsizeFieldEccMask  = 0xff0000
)

func (r *RegisterFlashpartitionslotsizeType) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFlashpartitionslotsizeFieldEccMask) >> RegisterFlashpartitionslotsizeFieldEccShift)
}

// RegisterBootselledcfgType Pin configuration for LED status, used by USB bootloader. (ECC) Must be valid if BOOT_FLAGS0_ENABLE_BOOTSEL_LED is set.
type RegisterBootselledcfgType uint32

func (r *RegisterBootselledcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootselledcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootselledcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootselledcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootselledcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootselledcfgFieldPinShift = 0
	RegisterBootselledcfgFieldPinMask  = 0x3f
)

// GetPin GPIO index to use for bootloader activity LED.
func (r *RegisterBootselledcfgType) GetPin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootselledcfgFieldPinMask) >> RegisterBootselledcfgFieldPinShift)
}

const (
	RegisterBootselledcfgFieldActivelowShift = 8
	RegisterBootselledcfgFieldActivelowMask  = 0x100
)

// GetActivelow LED is active-low. (Default: active-high.)
func (r *RegisterBootselledcfgType) GetActivelow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootselledcfgFieldActivelowMask) != 0
}

const (
	RegisterBootselledcfgFieldEccShift = 16
	RegisterBootselledcfgFieldEccMask  = 0xff0000
)

func (r *RegisterBootselledcfgType) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootselledcfgFieldEccMask) >> RegisterBootselledcfgFieldEccShift)
}

// RegisterBootselpllcfgType Optional PLL configuration for BOOTSEL mode. (ECC) This should be configured to produce an exact 48 MHz based on the crystal oscillator frequency. User mode software may also use this value to calculate the expected crystal frequency based on an assumed 48 MHz PLL output. If no configuration is given, the crystal is assumed to be 12 MHz. The PLL frequency can be calculated as: PLL out = (XOSC frequency / (REFDIV+1)) x FBDIV / (POSTDIV1 x POSTDIV2) Conversely the crystal frequency can be calculated as: XOSC frequency = 48 MHz x (REFDIV+1) x (POSTDIV1 x POSTDIV2) / FBDIV (Note the +1 on REFDIV is because the value stored in this OTP location is the actual divisor value minus one.) Used if and only if ENABLE_BOOTSEL_NON_DEFAULT_PLL_XOSC_CFG is set in BOOT_FLAGS0. That bit should be set only after this row and BOOTSEL_XOSC_CFG are both correctly programmed.
type RegisterBootselpllcfgType uint32

func (r *RegisterBootselpllcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootselpllcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootselpllcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootselpllcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootselpllcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootselpllcfgFieldFbdivShift = 0
	RegisterBootselpllcfgFieldFbdivMask  = 0x1ff
)

// GetFbdiv PLL feedback divisor, in the range 16..320 inclusive.
func (r *RegisterBootselpllcfgType) GetFbdiv() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootselpllcfgFieldFbdivMask) >> RegisterBootselpllcfgFieldFbdivShift)
}

const (
	RegisterBootselpllcfgFieldPostdiv1Shift = 9
	RegisterBootselpllcfgFieldPostdiv1Mask  = 0xe00
)

// GetPostdiv1 PLL post-divide 1 divisor, in the range 1..7 inclusive.
func (r *RegisterBootselpllcfgType) GetPostdiv1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootselpllcfgFieldPostdiv1Mask) >> RegisterBootselpllcfgFieldPostdiv1Shift)
}

const (
	RegisterBootselpllcfgFieldPostdiv2Shift = 12
	RegisterBootselpllcfgFieldPostdiv2Mask  = 0x7000
)

// GetPostdiv2 PLL post-divide 2 divisor, in the range 1..7 inclusive.
func (r *RegisterBootselpllcfgType) GetPostdiv2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootselpllcfgFieldPostdiv2Mask) >> RegisterBootselpllcfgFieldPostdiv2Shift)
}

const (
	RegisterBootselpllcfgFieldRefdivShift = 15
	RegisterBootselpllcfgFieldRefdivMask  = 0x8000
)

// GetRefdiv PLL reference divisor, minus one. Programming a value of 0 means a reference divisor of 1. Programming a value of 1 means a reference divisor of 2 (for exceptionally fast XIN inputs)
func (r *RegisterBootselpllcfgType) GetRefdiv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBootselpllcfgFieldRefdivMask) != 0
}

const (
	RegisterBootselpllcfgFieldEccShift = 16
	RegisterBootselpllcfgFieldEccMask  = 0xff0000
)

func (r *RegisterBootselpllcfgType) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootselpllcfgFieldEccMask) >> RegisterBootselpllcfgFieldEccShift)
}

// RegisterBootselxosccfgType Non-default crystal oscillator configuration for the USB bootloader. (ECC) These values may also be used by user code configuring the crystal oscillator. Used if and only if ENABLE_BOOTSEL_NON_DEFAULT_PLL_XOSC_CFG is set in BOOT_FLAGS0. That bit should be set only after this row and BOOTSEL_PLL_CFG are both correctly programmed.
type RegisterBootselxosccfgType uint32

func (r *RegisterBootselxosccfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootselxosccfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootselxosccfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootselxosccfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootselxosccfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootselxosccfgFieldStartupShift = 0
	RegisterBootselxosccfgFieldStartupMask  = 0x3fff
)

// GetStartup Value of the XOSC_STARTUP register
func (r *RegisterBootselxosccfgType) GetStartup() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootselxosccfgFieldStartupMask) >> RegisterBootselxosccfgFieldStartupShift)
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
	return RegisterBootselxosccfgFieldRangeEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBootselxosccfgFieldRangeMask) >> RegisterBootselxosccfgFieldRangeShift)
}

const (
	RegisterBootselxosccfgFieldEccShift = 16
	RegisterBootselxosccfgFieldEccMask  = 0xff0000
)

func (r *RegisterBootselxosccfgType) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootselxosccfgFieldEccMask) >> RegisterBootselxosccfgFieldEccShift)
}

// RegisterUsbbootflagsType USB boot specific feature flags (RBIT-3)
type RegisterUsbbootflagsType uint32

func (r *RegisterUsbbootflagsType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbbootflagsType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbbootflagsType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbbootflagsType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbbootflagsType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsbbootflagsFieldWlusbdevicevidvaluevalidShift = 0
	RegisterUsbbootflagsFieldWlusbdevicevidvaluevalidMask  = 0x1
)

// GetWlusbdevicevidvaluevalid valid flag for USB_DEVICE_VID_VALUE entry of the USB_WHITE_LABEL struct (index 0)
func (r *RegisterUsbbootflagsType) GetWlusbdevicevidvaluevalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldWlusbdevicevidvaluevalidMask) != 0
}

const (
	RegisterUsbbootflagsFieldWlusbdevicepidvaluevalidShift = 1
	RegisterUsbbootflagsFieldWlusbdevicepidvaluevalidMask  = 0x2
)

// GetWlusbdevicepidvaluevalid valid flag for USB_DEVICE_PID_VALUE entry of the USB_WHITE_LABEL struct (index 1)
func (r *RegisterUsbbootflagsType) GetWlusbdevicepidvaluevalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldWlusbdevicepidvaluevalidMask) != 0
}

const (
	RegisterUsbbootflagsFieldWlusbdeviceserialnumbervaluevalidShift = 2
	RegisterUsbbootflagsFieldWlusbdeviceserialnumbervaluevalidMask  = 0x4
)

// GetWlusbdeviceserialnumbervaluevalid valid flag for USB_DEVICE_BCD_DEVICEVALUE entry of the USB_WHITE_LABEL struct (index 2)
func (r *RegisterUsbbootflagsType) GetWlusbdeviceserialnumbervaluevalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldWlusbdeviceserialnumbervaluevalidMask) != 0
}

const (
	RegisterUsbbootflagsFieldWlusbdevicelangidvaluevalidShift = 3
	RegisterUsbbootflagsFieldWlusbdevicelangidvaluevalidMask  = 0x8
)

// GetWlusbdevicelangidvaluevalid valid flag for USB_DEVICE_LANG_ID_VALUE entry of the USB_WHITE_LABEL struct (index 3)
func (r *RegisterUsbbootflagsType) GetWlusbdevicelangidvaluevalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldWlusbdevicelangidvaluevalidMask) != 0
}

const (
	RegisterUsbbootflagsFieldWlusbdevicemanufacturerstrdefvalidShift = 4
	RegisterUsbbootflagsFieldWlusbdevicemanufacturerstrdefvalidMask  = 0x10
)

// GetWlusbdevicemanufacturerstrdefvalid valid flag for USB_DEVICE_MANUFACTURER_STRDEF entry of the USB_WHITE_LABEL struct (index 4)
func (r *RegisterUsbbootflagsType) GetWlusbdevicemanufacturerstrdefvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldWlusbdevicemanufacturerstrdefvalidMask) != 0
}

const (
	RegisterUsbbootflagsFieldWlusbdeviceproductstrdefvalidShift = 5
	RegisterUsbbootflagsFieldWlusbdeviceproductstrdefvalidMask  = 0x20
)

// GetWlusbdeviceproductstrdefvalid valid flag for USB_DEVICE_PRODUCT_STRDEF entry of the USB_WHITE_LABEL struct (index 5)
func (r *RegisterUsbbootflagsType) GetWlusbdeviceproductstrdefvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldWlusbdeviceproductstrdefvalidMask) != 0
}

const (
	RegisterUsbbootflagsFieldWlusbdeviceserialnumberstrdefvalidShift = 6
	RegisterUsbbootflagsFieldWlusbdeviceserialnumberstrdefvalidMask  = 0x40
)

// GetWlusbdeviceserialnumberstrdefvalid valid flag for USB_DEVICE_SERIAL_NUMBER_STRDEF entry of the USB_WHITE_LABEL struct (index 6)
func (r *RegisterUsbbootflagsType) GetWlusbdeviceserialnumberstrdefvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldWlusbdeviceserialnumberstrdefvalidMask) != 0
}

const (
	RegisterUsbbootflagsFieldWlusbconfigattributesmaxpowervaluesvalidShift = 7
	RegisterUsbbootflagsFieldWlusbconfigattributesmaxpowervaluesvalidMask  = 0x80
)

// GetWlusbconfigattributesmaxpowervaluesvalid valid flag for USB_CONFIG_ATTRIBUTES_MAX_POWER_VALUES entry of the USB_WHITE_LABEL struct (index 7)
func (r *RegisterUsbbootflagsType) GetWlusbconfigattributesmaxpowervaluesvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldWlusbconfigattributesmaxpowervaluesvalidMask) != 0
}

const (
	RegisterUsbbootflagsFieldWlvolumelabelstrdefvalidShift = 8
	RegisterUsbbootflagsFieldWlvolumelabelstrdefvalidMask  = 0x100
)

// GetWlvolumelabelstrdefvalid valid flag for VOLUME_LABEL_STRDEF entry of the USB_WHITE_LABEL struct (index 8)
func (r *RegisterUsbbootflagsType) GetWlvolumelabelstrdefvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldWlvolumelabelstrdefvalidMask) != 0
}

const (
	RegisterUsbbootflagsFieldWlscsiinquiryvendorstrdefvalidShift = 9
	RegisterUsbbootflagsFieldWlscsiinquiryvendorstrdefvalidMask  = 0x200
)

// GetWlscsiinquiryvendorstrdefvalid valid flag for SCSI_INQUIRY_VENDOR_STRDEF entry of the USB_WHITE_LABEL struct (index 9)
func (r *RegisterUsbbootflagsType) GetWlscsiinquiryvendorstrdefvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldWlscsiinquiryvendorstrdefvalidMask) != 0
}

const (
	RegisterUsbbootflagsFieldWlscsiinquiryproductstrdefvalidShift = 10
	RegisterUsbbootflagsFieldWlscsiinquiryproductstrdefvalidMask  = 0x400
)

// GetWlscsiinquiryproductstrdefvalid valid flag for SCSI_INQUIRY_PRODUCT_STRDEF entry of the USB_WHITE_LABEL struct (index 10)
func (r *RegisterUsbbootflagsType) GetWlscsiinquiryproductstrdefvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldWlscsiinquiryproductstrdefvalidMask) != 0
}

const (
	RegisterUsbbootflagsFieldWlscsiinquiryversionstrdefvalidShift = 11
	RegisterUsbbootflagsFieldWlscsiinquiryversionstrdefvalidMask  = 0x800
)

// GetWlscsiinquiryversionstrdefvalid valid flag for SCSI_INQUIRY_VERSION_STRDEF entry of the USB_WHITE_LABEL struct (index 11)
func (r *RegisterUsbbootflagsType) GetWlscsiinquiryversionstrdefvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldWlscsiinquiryversionstrdefvalidMask) != 0
}

const (
	RegisterUsbbootflagsFieldWlindexhtmredirecturlstrdefvalidShift = 12
	RegisterUsbbootflagsFieldWlindexhtmredirecturlstrdefvalidMask  = 0x1000
)

// GetWlindexhtmredirecturlstrdefvalid valid flag for INDEX_HTM_REDIRECT_URL_STRDEF entry of the USB_WHITE_LABEL struct (index 12)
func (r *RegisterUsbbootflagsType) GetWlindexhtmredirecturlstrdefvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldWlindexhtmredirecturlstrdefvalidMask) != 0
}

const (
	RegisterUsbbootflagsFieldWlindexhtmredirectnamestrdefvalidShift = 13
	RegisterUsbbootflagsFieldWlindexhtmredirectnamestrdefvalidMask  = 0x2000
)

// GetWlindexhtmredirectnamestrdefvalid valid flag for INDEX_HTM_REDIRECT_NAME_STRDEF entry of the USB_WHITE_LABEL struct (index 13)
func (r *RegisterUsbbootflagsType) GetWlindexhtmredirectnamestrdefvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldWlindexhtmredirectnamestrdefvalidMask) != 0
}

const (
	RegisterUsbbootflagsFieldWlinfouf2txtmodelstrdefvalidShift = 14
	RegisterUsbbootflagsFieldWlinfouf2txtmodelstrdefvalidMask  = 0x4000
)

// GetWlinfouf2txtmodelstrdefvalid valid flag for INFO_UF2_TXT_MODEL_STRDEF entry of the USB_WHITE_LABEL struct (index 14)
func (r *RegisterUsbbootflagsType) GetWlinfouf2txtmodelstrdefvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldWlinfouf2txtmodelstrdefvalidMask) != 0
}

const (
	RegisterUsbbootflagsFieldWlinfouf2txtboardidstrdefvalidShift = 15
	RegisterUsbbootflagsFieldWlinfouf2txtboardidstrdefvalidMask  = 0x8000
)

// GetWlinfouf2txtboardidstrdefvalid valid flag for the USB_WHITE_LABEL_ADDR field
func (r *RegisterUsbbootflagsType) GetWlinfouf2txtboardidstrdefvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldWlinfouf2txtboardidstrdefvalidMask) != 0
}

const (
	RegisterUsbbootflagsFieldWhitelabeladdrvalidShift = 22
	RegisterUsbbootflagsFieldWhitelabeladdrvalidMask  = 0x400000
)

// GetWhitelabeladdrvalid valid flag for INFO_UF2_TXT_BOARD_ID_STRDEF entry of the USB_WHITE_LABEL struct (index 15)
func (r *RegisterUsbbootflagsType) GetWhitelabeladdrvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldWhitelabeladdrvalidMask) != 0
}

const (
	RegisterUsbbootflagsFieldDpdmswapShift = 23
	RegisterUsbbootflagsFieldDpdmswapMask  = 0x800000
)

// GetDpdmswap Swap DM/DP during USB boot, to support board layouts with mirrored USB routing (deliberate or accidental).
func (r *RegisterUsbbootflagsType) GetDpdmswap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsFieldDpdmswapMask) != 0
}

// RegisterUsbbootflagsr1Type Redundant copy of USB_BOOT_FLAGS
type RegisterUsbbootflagsr1Type uint32

func (r *RegisterUsbbootflagsr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbbootflagsr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbbootflagsr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbbootflagsr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbbootflagsr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsbbootflagsr1FieldUsbbootflagsr1Shift = 0
	RegisterUsbbootflagsr1FieldUsbbootflagsr1Mask  = 0xffffff
)

func (r *RegisterUsbbootflagsr1Type) GetUsbbootflagsr1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsr1FieldUsbbootflagsr1Mask) >> RegisterUsbbootflagsr1FieldUsbbootflagsr1Shift)
}

// RegisterUsbbootflagsr2Type Redundant copy of USB_BOOT_FLAGS
type RegisterUsbbootflagsr2Type uint32

func (r *RegisterUsbbootflagsr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbbootflagsr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbbootflagsr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbbootflagsr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbbootflagsr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterUsbbootflagsr2FieldUsbbootflagsr2Shift = 0
	RegisterUsbbootflagsr2FieldUsbbootflagsr2Mask  = 0xffffff
)

func (r *RegisterUsbbootflagsr2Type) GetUsbbootflagsr2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterUsbbootflagsr2FieldUsbbootflagsr2Mask) >> RegisterUsbbootflagsr2FieldUsbbootflagsr2Shift)
}

// RegisterUsbwhitelabeladdrType Row index of the USB_WHITE_LABEL structure within OTP (ECC) The table has 16 rows, each of which are also ECC and marked valid by the corresponding valid bit in USB_BOOT_FLAGS (ECC). The entries are either _VALUEs where the 16 bit value is used as is, or _STRDEFs which acts as a pointers to a string value. The value stored in a _STRDEF is two separate bytes: The low seven bits of the first (LSB) byte indicates the number of characters in the string, and the top bit of the first (LSB) byte if set to indicate that each character in the string is two bytes (Unicode) versus one byte if unset. The second (MSB) byte represents the location of the string data, and is encoded as the number of rows from this USB_WHITE_LABEL_ADDR; i.e. the row of the start of the string is USB_WHITE_LABEL_ADDR value + msb_byte. In each case, the corresponding valid bit enables replacing the default value for the corresponding item provided by the boot rom. Note that Unicode _STRDEFs are only supported for USB_DEVICE_PRODUCT_STRDEF, USB_DEVICE_SERIAL_NUMBER_STRDEF and USB_DEVICE_MANUFACTURER_STRDEF. Unicode values will be ignored if specified for other fields, and non-unicode values for these three items will be converted to Unicode characters by setting the upper 8 bits to zero. Note that if the USB_WHITE_LABEL structure or the corresponding strings are not readable by BOOTSEL mode based on OTP permissions, or if alignment requirements are not met, then the corresponding default values are used. The index values indicate where each field is located (row USB_WHITE_LABEL_ADDR value + index):
type RegisterUsbwhitelabeladdrType uint32

func (r *RegisterUsbwhitelabeladdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterUsbwhitelabeladdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterUsbwhitelabeladdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterUsbwhitelabeladdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterUsbwhitelabeladdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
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
	return RegisterUsbwhitelabeladdrFieldUsb_white_label_addrEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrMask) >> RegisterUsbwhitelabeladdrFieldUsbwhitelabeladdrShift)
}

const (
	RegisterUsbwhitelabeladdrFieldEccShift = 16
	RegisterUsbwhitelabeladdrFieldEccMask  = 0xff0000
)

func (r *RegisterUsbwhitelabeladdrType) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterUsbwhitelabeladdrFieldEccMask) >> RegisterUsbwhitelabeladdrFieldEccShift)
}

// RegisterOtpbootsrcType OTP start row for the OTP boot image. (ECC) If OTP boot is enabled, the bootrom will load from this location into SRAM and then directly enter the loaded image. Note that the image must be signed if SECURE_BOOT_ENABLE is set. The image itself is assumed to be ECC-protected. This must be an even number. Equivalently, the OTP boot image must start at a word-aligned location in the ECC read data address window.
type RegisterOtpbootsrcType uint32

func (r *RegisterOtpbootsrcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtpbootsrcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtpbootsrcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtpbootsrcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtpbootsrcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtpbootsrcFieldOtpbootsrcShift = 0
	RegisterOtpbootsrcFieldOtpbootsrcMask  = 0xffff
)

func (r *RegisterOtpbootsrcType) GetOtpbootsrc() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOtpbootsrcFieldOtpbootsrcMask) >> RegisterOtpbootsrcFieldOtpbootsrcShift)
}

const (
	RegisterOtpbootsrcFieldEccShift = 16
	RegisterOtpbootsrcFieldEccMask  = 0xff0000
)

func (r *RegisterOtpbootsrcType) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOtpbootsrcFieldEccMask) >> RegisterOtpbootsrcFieldEccShift)
}

// RegisterOtpbootlenType Length in rows of the OTP boot image. (ECC) OTPBOOT_LEN must be even. The total image size must be a multiple of 4 bytes (32 bits).
type RegisterOtpbootlenType uint32

func (r *RegisterOtpbootlenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtpbootlenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtpbootlenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtpbootlenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtpbootlenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtpbootlenFieldOtpbootlenShift = 0
	RegisterOtpbootlenFieldOtpbootlenMask  = 0xffff
)

func (r *RegisterOtpbootlenType) GetOtpbootlen() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOtpbootlenFieldOtpbootlenMask) >> RegisterOtpbootlenFieldOtpbootlenShift)
}

const (
	RegisterOtpbootlenFieldEccShift = 16
	RegisterOtpbootlenFieldEccMask  = 0xff0000
)

func (r *RegisterOtpbootlenType) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOtpbootlenFieldEccMask) >> RegisterOtpbootlenFieldEccShift)
}

// RegisterOtpbootdst0Type Bits 15:0 of the OTP boot image load destination (and entry point). (ECC) This must be a location in main SRAM (main SRAM is addresses 0x20000000 through 0x20082000) and must be word-aligned.
type RegisterOtpbootdst0Type uint32

func (r *RegisterOtpbootdst0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtpbootdst0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtpbootdst0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtpbootdst0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtpbootdst0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtpbootdst0FieldOtpbootdst0Shift = 0
	RegisterOtpbootdst0FieldOtpbootdst0Mask  = 0xffff
)

func (r *RegisterOtpbootdst0Type) GetOtpbootdst0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOtpbootdst0FieldOtpbootdst0Mask) >> RegisterOtpbootdst0FieldOtpbootdst0Shift)
}

const (
	RegisterOtpbootdst0FieldEccShift = 16
	RegisterOtpbootdst0FieldEccMask  = 0xff0000
)

func (r *RegisterOtpbootdst0Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOtpbootdst0FieldEccMask) >> RegisterOtpbootdst0FieldEccShift)
}

// RegisterOtpbootdst1Type Bits 31:16 of the OTP boot image load destination (and entry point). (ECC) This must be a location in main SRAM (main SRAM is addresses 0x20000000 through 0x20082000) and must be word-aligned.
type RegisterOtpbootdst1Type uint32

func (r *RegisterOtpbootdst1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOtpbootdst1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOtpbootdst1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOtpbootdst1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOtpbootdst1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOtpbootdst1FieldOtpbootdst1Shift = 0
	RegisterOtpbootdst1FieldOtpbootdst1Mask  = 0xffff
)

func (r *RegisterOtpbootdst1Type) GetOtpbootdst1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterOtpbootdst1FieldOtpbootdst1Mask) >> RegisterOtpbootdst1FieldOtpbootdst1Shift)
}

const (
	RegisterOtpbootdst1FieldEccShift = 16
	RegisterOtpbootdst1FieldEccMask  = 0xff0000
)

func (r *RegisterOtpbootdst1Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOtpbootdst1FieldEccMask) >> RegisterOtpbootdst1FieldEccShift)
}

// RegisterMac0Type Bytes 0 and 1 of MAC address (ECC) The MAC is stored as bytes in network order, so bits 7:0 of this register are the aa in aa:bb:cc:dd:ee:ff, and bits 15:8 are the bb. Multiple interfaces are assigned consecutive addresses from the single MAC stored in OTP.
type RegisterMac0Type uint32

func (r *RegisterMac0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMac0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMac0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMac0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMac0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMac0FieldMac0Shift = 0
	RegisterMac0FieldMac0Mask  = 0xffff
)

func (r *RegisterMac0Type) GetMac0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMac0FieldMac0Mask) >> RegisterMac0FieldMac0Shift)
}

const (
	RegisterMac0FieldEccShift = 16
	RegisterMac0FieldEccMask  = 0xff0000
)

func (r *RegisterMac0Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMac0FieldEccMask) >> RegisterMac0FieldEccShift)
}

// RegisterMac1Type Bytes 2 and 3 of MAC address (ECC) The MAC is stored as bytes in network order, so bits 7:0 of this register are the cc in aa:bb:cc:dd:ee:ff, and bits 15:8 are the dd.
type RegisterMac1Type uint32

func (r *RegisterMac1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMac1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMac1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMac1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMac1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMac1FieldMac1Shift = 0
	RegisterMac1FieldMac1Mask  = 0xffff
)

func (r *RegisterMac1Type) GetMac1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMac1FieldMac1Mask) >> RegisterMac1FieldMac1Shift)
}

const (
	RegisterMac1FieldEccShift = 16
	RegisterMac1FieldEccMask  = 0xff0000
)

func (r *RegisterMac1Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMac1FieldEccMask) >> RegisterMac1FieldEccShift)
}

// RegisterMac2Type Bytes 4 and 5 of MAC address (ECC) The MAC is stored as bytes in network order, so bits 7:0 of this register are the ee in aa:bb:cc:dd:ee:ff, and bits 15:8 are the ff.
type RegisterMac2Type uint32

func (r *RegisterMac2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMac2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMac2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMac2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMac2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMac2FieldMac2Shift = 0
	RegisterMac2FieldMac2Mask  = 0xffff
)

func (r *RegisterMac2Type) GetMac2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMac2FieldMac2Mask) >> RegisterMac2FieldMac2Shift)
}

const (
	RegisterMac2FieldEccShift = 16
	RegisterMac2FieldEccMask  = 0xff0000
)

func (r *RegisterMac2Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMac2FieldEccMask) >> RegisterMac2FieldEccShift)
}

// RegisterBootkey00Type Bits 15:0 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey00Type uint32

func (r *RegisterBootkey00Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey00Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey00Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey00Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey00Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey00FieldBootkey00Shift = 0
	RegisterBootkey00FieldBootkey00Mask  = 0xffff
)

func (r *RegisterBootkey00Type) GetBootkey00() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey00FieldBootkey00Mask) >> RegisterBootkey00FieldBootkey00Shift)
}

const (
	RegisterBootkey00FieldEccShift = 16
	RegisterBootkey00FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey00Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey00FieldEccMask) >> RegisterBootkey00FieldEccShift)
}

// RegisterBootkey01Type Bits 31:16 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey01Type uint32

func (r *RegisterBootkey01Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey01Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey01Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey01Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey01Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey01FieldBootkey01Shift = 0
	RegisterBootkey01FieldBootkey01Mask  = 0xffff
)

func (r *RegisterBootkey01Type) GetBootkey01() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey01FieldBootkey01Mask) >> RegisterBootkey01FieldBootkey01Shift)
}

const (
	RegisterBootkey01FieldEccShift = 16
	RegisterBootkey01FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey01Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey01FieldEccMask) >> RegisterBootkey01FieldEccShift)
}

// RegisterBootkey02Type Bits 47:32 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey02Type uint32

func (r *RegisterBootkey02Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey02Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey02Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey02Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey02Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey02FieldBootkey02Shift = 0
	RegisterBootkey02FieldBootkey02Mask  = 0xffff
)

func (r *RegisterBootkey02Type) GetBootkey02() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey02FieldBootkey02Mask) >> RegisterBootkey02FieldBootkey02Shift)
}

const (
	RegisterBootkey02FieldEccShift = 16
	RegisterBootkey02FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey02Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey02FieldEccMask) >> RegisterBootkey02FieldEccShift)
}

// RegisterBootkey03Type Bits 63:48 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey03Type uint32

func (r *RegisterBootkey03Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey03Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey03Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey03Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey03Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey03FieldBootkey03Shift = 0
	RegisterBootkey03FieldBootkey03Mask  = 0xffff
)

func (r *RegisterBootkey03Type) GetBootkey03() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey03FieldBootkey03Mask) >> RegisterBootkey03FieldBootkey03Shift)
}

const (
	RegisterBootkey03FieldEccShift = 16
	RegisterBootkey03FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey03Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey03FieldEccMask) >> RegisterBootkey03FieldEccShift)
}

// RegisterBootkey04Type Bits 79:64 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey04Type uint32

func (r *RegisterBootkey04Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey04Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey04Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey04Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey04Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey04FieldBootkey04Shift = 0
	RegisterBootkey04FieldBootkey04Mask  = 0xffff
)

func (r *RegisterBootkey04Type) GetBootkey04() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey04FieldBootkey04Mask) >> RegisterBootkey04FieldBootkey04Shift)
}

const (
	RegisterBootkey04FieldEccShift = 16
	RegisterBootkey04FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey04Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey04FieldEccMask) >> RegisterBootkey04FieldEccShift)
}

// RegisterBootkey05Type Bits 95:80 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey05Type uint32

func (r *RegisterBootkey05Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey05Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey05Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey05Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey05Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey05FieldBootkey05Shift = 0
	RegisterBootkey05FieldBootkey05Mask  = 0xffff
)

func (r *RegisterBootkey05Type) GetBootkey05() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey05FieldBootkey05Mask) >> RegisterBootkey05FieldBootkey05Shift)
}

const (
	RegisterBootkey05FieldEccShift = 16
	RegisterBootkey05FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey05Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey05FieldEccMask) >> RegisterBootkey05FieldEccShift)
}

// RegisterBootkey06Type Bits 111:96 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey06Type uint32

func (r *RegisterBootkey06Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey06Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey06Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey06Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey06Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey06FieldBootkey06Shift = 0
	RegisterBootkey06FieldBootkey06Mask  = 0xffff
)

func (r *RegisterBootkey06Type) GetBootkey06() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey06FieldBootkey06Mask) >> RegisterBootkey06FieldBootkey06Shift)
}

const (
	RegisterBootkey06FieldEccShift = 16
	RegisterBootkey06FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey06Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey06FieldEccMask) >> RegisterBootkey06FieldEccShift)
}

// RegisterBootkey07Type Bits 127:112 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey07Type uint32

func (r *RegisterBootkey07Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey07Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey07Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey07Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey07Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey07FieldBootkey07Shift = 0
	RegisterBootkey07FieldBootkey07Mask  = 0xffff
)

func (r *RegisterBootkey07Type) GetBootkey07() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey07FieldBootkey07Mask) >> RegisterBootkey07FieldBootkey07Shift)
}

const (
	RegisterBootkey07FieldEccShift = 16
	RegisterBootkey07FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey07Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey07FieldEccMask) >> RegisterBootkey07FieldEccShift)
}

// RegisterBootkey08Type Bits 143:128 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey08Type uint32

func (r *RegisterBootkey08Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey08Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey08Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey08Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey08Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey08FieldBootkey08Shift = 0
	RegisterBootkey08FieldBootkey08Mask  = 0xffff
)

func (r *RegisterBootkey08Type) GetBootkey08() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey08FieldBootkey08Mask) >> RegisterBootkey08FieldBootkey08Shift)
}

const (
	RegisterBootkey08FieldEccShift = 16
	RegisterBootkey08FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey08Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey08FieldEccMask) >> RegisterBootkey08FieldEccShift)
}

// RegisterBootkey09Type Bits 159:144 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey09Type uint32

func (r *RegisterBootkey09Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey09Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey09Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey09Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey09Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey09FieldBootkey09Shift = 0
	RegisterBootkey09FieldBootkey09Mask  = 0xffff
)

func (r *RegisterBootkey09Type) GetBootkey09() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey09FieldBootkey09Mask) >> RegisterBootkey09FieldBootkey09Shift)
}

const (
	RegisterBootkey09FieldEccShift = 16
	RegisterBootkey09FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey09Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey09FieldEccMask) >> RegisterBootkey09FieldEccShift)
}

// RegisterBootkey010Type Bits 175:160 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey010Type uint32

func (r *RegisterBootkey010Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey010Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey010Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey010Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey010Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey010FieldBootkey010Shift = 0
	RegisterBootkey010FieldBootkey010Mask  = 0xffff
)

func (r *RegisterBootkey010Type) GetBootkey010() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey010FieldBootkey010Mask) >> RegisterBootkey010FieldBootkey010Shift)
}

const (
	RegisterBootkey010FieldEccShift = 16
	RegisterBootkey010FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey010Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey010FieldEccMask) >> RegisterBootkey010FieldEccShift)
}

// RegisterBootkey011Type Bits 191:176 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey011Type uint32

func (r *RegisterBootkey011Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey011Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey011Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey011Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey011Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey011FieldBootkey011Shift = 0
	RegisterBootkey011FieldBootkey011Mask  = 0xffff
)

func (r *RegisterBootkey011Type) GetBootkey011() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey011FieldBootkey011Mask) >> RegisterBootkey011FieldBootkey011Shift)
}

const (
	RegisterBootkey011FieldEccShift = 16
	RegisterBootkey011FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey011Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey011FieldEccMask) >> RegisterBootkey011FieldEccShift)
}

// RegisterBootkey012Type Bits 207:192 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey012Type uint32

func (r *RegisterBootkey012Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey012Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey012Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey012Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey012Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey012FieldBootkey012Shift = 0
	RegisterBootkey012FieldBootkey012Mask  = 0xffff
)

func (r *RegisterBootkey012Type) GetBootkey012() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey012FieldBootkey012Mask) >> RegisterBootkey012FieldBootkey012Shift)
}

const (
	RegisterBootkey012FieldEccShift = 16
	RegisterBootkey012FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey012Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey012FieldEccMask) >> RegisterBootkey012FieldEccShift)
}

// RegisterBootkey013Type Bits 223:208 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey013Type uint32

func (r *RegisterBootkey013Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey013Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey013Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey013Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey013Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey013FieldBootkey013Shift = 0
	RegisterBootkey013FieldBootkey013Mask  = 0xffff
)

func (r *RegisterBootkey013Type) GetBootkey013() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey013FieldBootkey013Mask) >> RegisterBootkey013FieldBootkey013Shift)
}

const (
	RegisterBootkey013FieldEccShift = 16
	RegisterBootkey013FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey013Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey013FieldEccMask) >> RegisterBootkey013FieldEccShift)
}

// RegisterBootkey014Type Bits 239:224 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey014Type uint32

func (r *RegisterBootkey014Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey014Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey014Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey014Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey014Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey014FieldBootkey014Shift = 0
	RegisterBootkey014FieldBootkey014Mask  = 0xffff
)

func (r *RegisterBootkey014Type) GetBootkey014() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey014FieldBootkey014Mask) >> RegisterBootkey014FieldBootkey014Shift)
}

const (
	RegisterBootkey014FieldEccShift = 16
	RegisterBootkey014FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey014Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey014FieldEccMask) >> RegisterBootkey014FieldEccShift)
}

// RegisterBootkey015Type Bits 255:240 of SHA-256 hash of boot key 0 (ECC)
type RegisterBootkey015Type uint32

func (r *RegisterBootkey015Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey015Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey015Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey015Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey015Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey015FieldBootkey015Shift = 0
	RegisterBootkey015FieldBootkey015Mask  = 0xffff
)

func (r *RegisterBootkey015Type) GetBootkey015() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey015FieldBootkey015Mask) >> RegisterBootkey015FieldBootkey015Shift)
}

const (
	RegisterBootkey015FieldEccShift = 16
	RegisterBootkey015FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey015Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey015FieldEccMask) >> RegisterBootkey015FieldEccShift)
}

// RegisterBootkey10Type Bits 15:0 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey10Type uint32

func (r *RegisterBootkey10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey10FieldBootkey10Shift = 0
	RegisterBootkey10FieldBootkey10Mask  = 0xffff
)

func (r *RegisterBootkey10Type) GetBootkey10() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey10FieldBootkey10Mask) >> RegisterBootkey10FieldBootkey10Shift)
}

const (
	RegisterBootkey10FieldEccShift = 16
	RegisterBootkey10FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey10Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey10FieldEccMask) >> RegisterBootkey10FieldEccShift)
}

// RegisterBootkey11Type Bits 31:16 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey11Type uint32

func (r *RegisterBootkey11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey11FieldBootkey11Shift = 0
	RegisterBootkey11FieldBootkey11Mask  = 0xffff
)

func (r *RegisterBootkey11Type) GetBootkey11() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey11FieldBootkey11Mask) >> RegisterBootkey11FieldBootkey11Shift)
}

const (
	RegisterBootkey11FieldEccShift = 16
	RegisterBootkey11FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey11Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey11FieldEccMask) >> RegisterBootkey11FieldEccShift)
}

// RegisterBootkey12Type Bits 47:32 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey12Type uint32

func (r *RegisterBootkey12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey12FieldBootkey12Shift = 0
	RegisterBootkey12FieldBootkey12Mask  = 0xffff
)

func (r *RegisterBootkey12Type) GetBootkey12() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey12FieldBootkey12Mask) >> RegisterBootkey12FieldBootkey12Shift)
}

const (
	RegisterBootkey12FieldEccShift = 16
	RegisterBootkey12FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey12Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey12FieldEccMask) >> RegisterBootkey12FieldEccShift)
}

// RegisterBootkey13Type Bits 63:48 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey13Type uint32

func (r *RegisterBootkey13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey13FieldBootkey13Shift = 0
	RegisterBootkey13FieldBootkey13Mask  = 0xffff
)

func (r *RegisterBootkey13Type) GetBootkey13() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey13FieldBootkey13Mask) >> RegisterBootkey13FieldBootkey13Shift)
}

const (
	RegisterBootkey13FieldEccShift = 16
	RegisterBootkey13FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey13Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey13FieldEccMask) >> RegisterBootkey13FieldEccShift)
}

// RegisterBootkey14Type Bits 79:64 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey14Type uint32

func (r *RegisterBootkey14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey14FieldBootkey14Shift = 0
	RegisterBootkey14FieldBootkey14Mask  = 0xffff
)

func (r *RegisterBootkey14Type) GetBootkey14() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey14FieldBootkey14Mask) >> RegisterBootkey14FieldBootkey14Shift)
}

const (
	RegisterBootkey14FieldEccShift = 16
	RegisterBootkey14FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey14Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey14FieldEccMask) >> RegisterBootkey14FieldEccShift)
}

// RegisterBootkey15Type Bits 95:80 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey15Type uint32

func (r *RegisterBootkey15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey15FieldBootkey15Shift = 0
	RegisterBootkey15FieldBootkey15Mask  = 0xffff
)

func (r *RegisterBootkey15Type) GetBootkey15() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey15FieldBootkey15Mask) >> RegisterBootkey15FieldBootkey15Shift)
}

const (
	RegisterBootkey15FieldEccShift = 16
	RegisterBootkey15FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey15Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey15FieldEccMask) >> RegisterBootkey15FieldEccShift)
}

// RegisterBootkey16Type Bits 111:96 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey16Type uint32

func (r *RegisterBootkey16Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey16Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey16Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey16Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey16Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey16FieldBootkey16Shift = 0
	RegisterBootkey16FieldBootkey16Mask  = 0xffff
)

func (r *RegisterBootkey16Type) GetBootkey16() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey16FieldBootkey16Mask) >> RegisterBootkey16FieldBootkey16Shift)
}

const (
	RegisterBootkey16FieldEccShift = 16
	RegisterBootkey16FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey16Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey16FieldEccMask) >> RegisterBootkey16FieldEccShift)
}

// RegisterBootkey17Type Bits 127:112 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey17Type uint32

func (r *RegisterBootkey17Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey17Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey17Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey17Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey17Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey17FieldBootkey17Shift = 0
	RegisterBootkey17FieldBootkey17Mask  = 0xffff
)

func (r *RegisterBootkey17Type) GetBootkey17() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey17FieldBootkey17Mask) >> RegisterBootkey17FieldBootkey17Shift)
}

const (
	RegisterBootkey17FieldEccShift = 16
	RegisterBootkey17FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey17Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey17FieldEccMask) >> RegisterBootkey17FieldEccShift)
}

// RegisterBootkey18Type Bits 143:128 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey18Type uint32

func (r *RegisterBootkey18Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey18Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey18Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey18Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey18Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey18FieldBootkey18Shift = 0
	RegisterBootkey18FieldBootkey18Mask  = 0xffff
)

func (r *RegisterBootkey18Type) GetBootkey18() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey18FieldBootkey18Mask) >> RegisterBootkey18FieldBootkey18Shift)
}

const (
	RegisterBootkey18FieldEccShift = 16
	RegisterBootkey18FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey18Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey18FieldEccMask) >> RegisterBootkey18FieldEccShift)
}

// RegisterBootkey19Type Bits 159:144 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey19Type uint32

func (r *RegisterBootkey19Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey19Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey19Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey19Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey19Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey19FieldBootkey19Shift = 0
	RegisterBootkey19FieldBootkey19Mask  = 0xffff
)

func (r *RegisterBootkey19Type) GetBootkey19() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey19FieldBootkey19Mask) >> RegisterBootkey19FieldBootkey19Shift)
}

const (
	RegisterBootkey19FieldEccShift = 16
	RegisterBootkey19FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey19Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey19FieldEccMask) >> RegisterBootkey19FieldEccShift)
}

// RegisterBootkey110Type Bits 175:160 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey110Type uint32

func (r *RegisterBootkey110Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey110Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey110Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey110Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey110Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey110FieldBootkey110Shift = 0
	RegisterBootkey110FieldBootkey110Mask  = 0xffff
)

func (r *RegisterBootkey110Type) GetBootkey110() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey110FieldBootkey110Mask) >> RegisterBootkey110FieldBootkey110Shift)
}

const (
	RegisterBootkey110FieldEccShift = 16
	RegisterBootkey110FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey110Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey110FieldEccMask) >> RegisterBootkey110FieldEccShift)
}

// RegisterBootkey111Type Bits 191:176 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey111Type uint32

func (r *RegisterBootkey111Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey111Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey111Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey111Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey111Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey111FieldBootkey111Shift = 0
	RegisterBootkey111FieldBootkey111Mask  = 0xffff
)

func (r *RegisterBootkey111Type) GetBootkey111() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey111FieldBootkey111Mask) >> RegisterBootkey111FieldBootkey111Shift)
}

const (
	RegisterBootkey111FieldEccShift = 16
	RegisterBootkey111FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey111Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey111FieldEccMask) >> RegisterBootkey111FieldEccShift)
}

// RegisterBootkey112Type Bits 207:192 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey112Type uint32

func (r *RegisterBootkey112Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey112Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey112Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey112Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey112Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey112FieldBootkey112Shift = 0
	RegisterBootkey112FieldBootkey112Mask  = 0xffff
)

func (r *RegisterBootkey112Type) GetBootkey112() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey112FieldBootkey112Mask) >> RegisterBootkey112FieldBootkey112Shift)
}

const (
	RegisterBootkey112FieldEccShift = 16
	RegisterBootkey112FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey112Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey112FieldEccMask) >> RegisterBootkey112FieldEccShift)
}

// RegisterBootkey113Type Bits 223:208 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey113Type uint32

func (r *RegisterBootkey113Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey113Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey113Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey113Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey113Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey113FieldBootkey113Shift = 0
	RegisterBootkey113FieldBootkey113Mask  = 0xffff
)

func (r *RegisterBootkey113Type) GetBootkey113() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey113FieldBootkey113Mask) >> RegisterBootkey113FieldBootkey113Shift)
}

const (
	RegisterBootkey113FieldEccShift = 16
	RegisterBootkey113FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey113Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey113FieldEccMask) >> RegisterBootkey113FieldEccShift)
}

// RegisterBootkey114Type Bits 239:224 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey114Type uint32

func (r *RegisterBootkey114Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey114Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey114Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey114Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey114Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey114FieldBootkey114Shift = 0
	RegisterBootkey114FieldBootkey114Mask  = 0xffff
)

func (r *RegisterBootkey114Type) GetBootkey114() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey114FieldBootkey114Mask) >> RegisterBootkey114FieldBootkey114Shift)
}

const (
	RegisterBootkey114FieldEccShift = 16
	RegisterBootkey114FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey114Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey114FieldEccMask) >> RegisterBootkey114FieldEccShift)
}

// RegisterBootkey115Type Bits 255:240 of SHA-256 hash of boot key 1 (ECC)
type RegisterBootkey115Type uint32

func (r *RegisterBootkey115Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey115Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey115Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey115Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey115Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey115FieldBootkey115Shift = 0
	RegisterBootkey115FieldBootkey115Mask  = 0xffff
)

func (r *RegisterBootkey115Type) GetBootkey115() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey115FieldBootkey115Mask) >> RegisterBootkey115FieldBootkey115Shift)
}

const (
	RegisterBootkey115FieldEccShift = 16
	RegisterBootkey115FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey115Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey115FieldEccMask) >> RegisterBootkey115FieldEccShift)
}

// RegisterBootkey20Type Bits 15:0 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey20Type uint32

func (r *RegisterBootkey20Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey20Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey20Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey20Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey20Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey20FieldBootkey20Shift = 0
	RegisterBootkey20FieldBootkey20Mask  = 0xffff
)

func (r *RegisterBootkey20Type) GetBootkey20() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey20FieldBootkey20Mask) >> RegisterBootkey20FieldBootkey20Shift)
}

const (
	RegisterBootkey20FieldEccShift = 16
	RegisterBootkey20FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey20Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey20FieldEccMask) >> RegisterBootkey20FieldEccShift)
}

// RegisterBootkey21Type Bits 31:16 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey21Type uint32

func (r *RegisterBootkey21Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey21Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey21Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey21Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey21Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey21FieldBootkey21Shift = 0
	RegisterBootkey21FieldBootkey21Mask  = 0xffff
)

func (r *RegisterBootkey21Type) GetBootkey21() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey21FieldBootkey21Mask) >> RegisterBootkey21FieldBootkey21Shift)
}

const (
	RegisterBootkey21FieldEccShift = 16
	RegisterBootkey21FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey21Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey21FieldEccMask) >> RegisterBootkey21FieldEccShift)
}

// RegisterBootkey22Type Bits 47:32 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey22Type uint32

func (r *RegisterBootkey22Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey22Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey22Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey22Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey22Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey22FieldBootkey22Shift = 0
	RegisterBootkey22FieldBootkey22Mask  = 0xffff
)

func (r *RegisterBootkey22Type) GetBootkey22() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey22FieldBootkey22Mask) >> RegisterBootkey22FieldBootkey22Shift)
}

const (
	RegisterBootkey22FieldEccShift = 16
	RegisterBootkey22FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey22Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey22FieldEccMask) >> RegisterBootkey22FieldEccShift)
}

// RegisterBootkey23Type Bits 63:48 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey23Type uint32

func (r *RegisterBootkey23Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey23Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey23Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey23Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey23Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey23FieldBootkey23Shift = 0
	RegisterBootkey23FieldBootkey23Mask  = 0xffff
)

func (r *RegisterBootkey23Type) GetBootkey23() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey23FieldBootkey23Mask) >> RegisterBootkey23FieldBootkey23Shift)
}

const (
	RegisterBootkey23FieldEccShift = 16
	RegisterBootkey23FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey23Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey23FieldEccMask) >> RegisterBootkey23FieldEccShift)
}

// RegisterBootkey24Type Bits 79:64 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey24Type uint32

func (r *RegisterBootkey24Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey24Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey24Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey24Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey24Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey24FieldBootkey24Shift = 0
	RegisterBootkey24FieldBootkey24Mask  = 0xffff
)

func (r *RegisterBootkey24Type) GetBootkey24() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey24FieldBootkey24Mask) >> RegisterBootkey24FieldBootkey24Shift)
}

const (
	RegisterBootkey24FieldEccShift = 16
	RegisterBootkey24FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey24Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey24FieldEccMask) >> RegisterBootkey24FieldEccShift)
}

// RegisterBootkey25Type Bits 95:80 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey25Type uint32

func (r *RegisterBootkey25Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey25Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey25Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey25Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey25Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey25FieldBootkey25Shift = 0
	RegisterBootkey25FieldBootkey25Mask  = 0xffff
)

func (r *RegisterBootkey25Type) GetBootkey25() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey25FieldBootkey25Mask) >> RegisterBootkey25FieldBootkey25Shift)
}

const (
	RegisterBootkey25FieldEccShift = 16
	RegisterBootkey25FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey25Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey25FieldEccMask) >> RegisterBootkey25FieldEccShift)
}

// RegisterBootkey26Type Bits 111:96 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey26Type uint32

func (r *RegisterBootkey26Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey26Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey26Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey26Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey26Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey26FieldBootkey26Shift = 0
	RegisterBootkey26FieldBootkey26Mask  = 0xffff
)

func (r *RegisterBootkey26Type) GetBootkey26() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey26FieldBootkey26Mask) >> RegisterBootkey26FieldBootkey26Shift)
}

const (
	RegisterBootkey26FieldEccShift = 16
	RegisterBootkey26FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey26Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey26FieldEccMask) >> RegisterBootkey26FieldEccShift)
}

// RegisterBootkey27Type Bits 127:112 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey27Type uint32

func (r *RegisterBootkey27Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey27Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey27Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey27Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey27Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey27FieldBootkey27Shift = 0
	RegisterBootkey27FieldBootkey27Mask  = 0xffff
)

func (r *RegisterBootkey27Type) GetBootkey27() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey27FieldBootkey27Mask) >> RegisterBootkey27FieldBootkey27Shift)
}

const (
	RegisterBootkey27FieldEccShift = 16
	RegisterBootkey27FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey27Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey27FieldEccMask) >> RegisterBootkey27FieldEccShift)
}

// RegisterBootkey28Type Bits 143:128 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey28Type uint32

func (r *RegisterBootkey28Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey28Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey28Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey28Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey28Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey28FieldBootkey28Shift = 0
	RegisterBootkey28FieldBootkey28Mask  = 0xffff
)

func (r *RegisterBootkey28Type) GetBootkey28() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey28FieldBootkey28Mask) >> RegisterBootkey28FieldBootkey28Shift)
}

const (
	RegisterBootkey28FieldEccShift = 16
	RegisterBootkey28FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey28Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey28FieldEccMask) >> RegisterBootkey28FieldEccShift)
}

// RegisterBootkey29Type Bits 159:144 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey29Type uint32

func (r *RegisterBootkey29Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey29Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey29Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey29Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey29Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey29FieldBootkey29Shift = 0
	RegisterBootkey29FieldBootkey29Mask  = 0xffff
)

func (r *RegisterBootkey29Type) GetBootkey29() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey29FieldBootkey29Mask) >> RegisterBootkey29FieldBootkey29Shift)
}

const (
	RegisterBootkey29FieldEccShift = 16
	RegisterBootkey29FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey29Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey29FieldEccMask) >> RegisterBootkey29FieldEccShift)
}

// RegisterBootkey210Type Bits 175:160 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey210Type uint32

func (r *RegisterBootkey210Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey210Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey210Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey210Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey210Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey210FieldBootkey210Shift = 0
	RegisterBootkey210FieldBootkey210Mask  = 0xffff
)

func (r *RegisterBootkey210Type) GetBootkey210() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey210FieldBootkey210Mask) >> RegisterBootkey210FieldBootkey210Shift)
}

const (
	RegisterBootkey210FieldEccShift = 16
	RegisterBootkey210FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey210Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey210FieldEccMask) >> RegisterBootkey210FieldEccShift)
}

// RegisterBootkey211Type Bits 191:176 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey211Type uint32

func (r *RegisterBootkey211Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey211Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey211Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey211Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey211Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey211FieldBootkey211Shift = 0
	RegisterBootkey211FieldBootkey211Mask  = 0xffff
)

func (r *RegisterBootkey211Type) GetBootkey211() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey211FieldBootkey211Mask) >> RegisterBootkey211FieldBootkey211Shift)
}

const (
	RegisterBootkey211FieldEccShift = 16
	RegisterBootkey211FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey211Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey211FieldEccMask) >> RegisterBootkey211FieldEccShift)
}

// RegisterBootkey212Type Bits 207:192 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey212Type uint32

func (r *RegisterBootkey212Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey212Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey212Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey212Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey212Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey212FieldBootkey212Shift = 0
	RegisterBootkey212FieldBootkey212Mask  = 0xffff
)

func (r *RegisterBootkey212Type) GetBootkey212() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey212FieldBootkey212Mask) >> RegisterBootkey212FieldBootkey212Shift)
}

const (
	RegisterBootkey212FieldEccShift = 16
	RegisterBootkey212FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey212Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey212FieldEccMask) >> RegisterBootkey212FieldEccShift)
}

// RegisterBootkey213Type Bits 223:208 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey213Type uint32

func (r *RegisterBootkey213Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey213Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey213Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey213Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey213Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey213FieldBootkey213Shift = 0
	RegisterBootkey213FieldBootkey213Mask  = 0xffff
)

func (r *RegisterBootkey213Type) GetBootkey213() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey213FieldBootkey213Mask) >> RegisterBootkey213FieldBootkey213Shift)
}

const (
	RegisterBootkey213FieldEccShift = 16
	RegisterBootkey213FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey213Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey213FieldEccMask) >> RegisterBootkey213FieldEccShift)
}

// RegisterBootkey214Type Bits 239:224 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey214Type uint32

func (r *RegisterBootkey214Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey214Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey214Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey214Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey214Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey214FieldBootkey214Shift = 0
	RegisterBootkey214FieldBootkey214Mask  = 0xffff
)

func (r *RegisterBootkey214Type) GetBootkey214() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey214FieldBootkey214Mask) >> RegisterBootkey214FieldBootkey214Shift)
}

const (
	RegisterBootkey214FieldEccShift = 16
	RegisterBootkey214FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey214Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey214FieldEccMask) >> RegisterBootkey214FieldEccShift)
}

// RegisterBootkey215Type Bits 255:240 of SHA-256 hash of boot key 2 (ECC)
type RegisterBootkey215Type uint32

func (r *RegisterBootkey215Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey215Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey215Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey215Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey215Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey215FieldBootkey215Shift = 0
	RegisterBootkey215FieldBootkey215Mask  = 0xffff
)

func (r *RegisterBootkey215Type) GetBootkey215() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey215FieldBootkey215Mask) >> RegisterBootkey215FieldBootkey215Shift)
}

const (
	RegisterBootkey215FieldEccShift = 16
	RegisterBootkey215FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey215Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey215FieldEccMask) >> RegisterBootkey215FieldEccShift)
}

// RegisterBootkey30Type Bits 15:0 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey30Type uint32

func (r *RegisterBootkey30Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey30Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey30Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey30Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey30Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey30FieldBootkey30Shift = 0
	RegisterBootkey30FieldBootkey30Mask  = 0xffff
)

func (r *RegisterBootkey30Type) GetBootkey30() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey30FieldBootkey30Mask) >> RegisterBootkey30FieldBootkey30Shift)
}

const (
	RegisterBootkey30FieldEccShift = 16
	RegisterBootkey30FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey30Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey30FieldEccMask) >> RegisterBootkey30FieldEccShift)
}

// RegisterBootkey31Type Bits 31:16 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey31Type uint32

func (r *RegisterBootkey31Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey31Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey31Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey31Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey31Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey31FieldBootkey31Shift = 0
	RegisterBootkey31FieldBootkey31Mask  = 0xffff
)

func (r *RegisterBootkey31Type) GetBootkey31() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey31FieldBootkey31Mask) >> RegisterBootkey31FieldBootkey31Shift)
}

const (
	RegisterBootkey31FieldEccShift = 16
	RegisterBootkey31FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey31Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey31FieldEccMask) >> RegisterBootkey31FieldEccShift)
}

// RegisterBootkey32Type Bits 47:32 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey32Type uint32

func (r *RegisterBootkey32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey32FieldBootkey32Shift = 0
	RegisterBootkey32FieldBootkey32Mask  = 0xffff
)

func (r *RegisterBootkey32Type) GetBootkey32() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey32FieldBootkey32Mask) >> RegisterBootkey32FieldBootkey32Shift)
}

const (
	RegisterBootkey32FieldEccShift = 16
	RegisterBootkey32FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey32Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey32FieldEccMask) >> RegisterBootkey32FieldEccShift)
}

// RegisterBootkey33Type Bits 63:48 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey33Type uint32

func (r *RegisterBootkey33Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey33Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey33Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey33Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey33Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey33FieldBootkey33Shift = 0
	RegisterBootkey33FieldBootkey33Mask  = 0xffff
)

func (r *RegisterBootkey33Type) GetBootkey33() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey33FieldBootkey33Mask) >> RegisterBootkey33FieldBootkey33Shift)
}

const (
	RegisterBootkey33FieldEccShift = 16
	RegisterBootkey33FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey33Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey33FieldEccMask) >> RegisterBootkey33FieldEccShift)
}

// RegisterBootkey34Type Bits 79:64 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey34Type uint32

func (r *RegisterBootkey34Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey34Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey34Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey34Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey34Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey34FieldBootkey34Shift = 0
	RegisterBootkey34FieldBootkey34Mask  = 0xffff
)

func (r *RegisterBootkey34Type) GetBootkey34() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey34FieldBootkey34Mask) >> RegisterBootkey34FieldBootkey34Shift)
}

const (
	RegisterBootkey34FieldEccShift = 16
	RegisterBootkey34FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey34Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey34FieldEccMask) >> RegisterBootkey34FieldEccShift)
}

// RegisterBootkey35Type Bits 95:80 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey35Type uint32

func (r *RegisterBootkey35Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey35Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey35Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey35Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey35Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey35FieldBootkey35Shift = 0
	RegisterBootkey35FieldBootkey35Mask  = 0xffff
)

func (r *RegisterBootkey35Type) GetBootkey35() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey35FieldBootkey35Mask) >> RegisterBootkey35FieldBootkey35Shift)
}

const (
	RegisterBootkey35FieldEccShift = 16
	RegisterBootkey35FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey35Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey35FieldEccMask) >> RegisterBootkey35FieldEccShift)
}

// RegisterBootkey36Type Bits 111:96 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey36Type uint32

func (r *RegisterBootkey36Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey36Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey36Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey36Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey36Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey36FieldBootkey36Shift = 0
	RegisterBootkey36FieldBootkey36Mask  = 0xffff
)

func (r *RegisterBootkey36Type) GetBootkey36() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey36FieldBootkey36Mask) >> RegisterBootkey36FieldBootkey36Shift)
}

const (
	RegisterBootkey36FieldEccShift = 16
	RegisterBootkey36FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey36Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey36FieldEccMask) >> RegisterBootkey36FieldEccShift)
}

// RegisterBootkey37Type Bits 127:112 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey37Type uint32

func (r *RegisterBootkey37Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey37Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey37Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey37Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey37Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey37FieldBootkey37Shift = 0
	RegisterBootkey37FieldBootkey37Mask  = 0xffff
)

func (r *RegisterBootkey37Type) GetBootkey37() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey37FieldBootkey37Mask) >> RegisterBootkey37FieldBootkey37Shift)
}

const (
	RegisterBootkey37FieldEccShift = 16
	RegisterBootkey37FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey37Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey37FieldEccMask) >> RegisterBootkey37FieldEccShift)
}

// RegisterBootkey38Type Bits 143:128 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey38Type uint32

func (r *RegisterBootkey38Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey38Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey38Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey38Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey38Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey38FieldBootkey38Shift = 0
	RegisterBootkey38FieldBootkey38Mask  = 0xffff
)

func (r *RegisterBootkey38Type) GetBootkey38() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey38FieldBootkey38Mask) >> RegisterBootkey38FieldBootkey38Shift)
}

const (
	RegisterBootkey38FieldEccShift = 16
	RegisterBootkey38FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey38Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey38FieldEccMask) >> RegisterBootkey38FieldEccShift)
}

// RegisterBootkey39Type Bits 159:144 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey39Type uint32

func (r *RegisterBootkey39Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey39Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey39Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey39Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey39Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey39FieldBootkey39Shift = 0
	RegisterBootkey39FieldBootkey39Mask  = 0xffff
)

func (r *RegisterBootkey39Type) GetBootkey39() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey39FieldBootkey39Mask) >> RegisterBootkey39FieldBootkey39Shift)
}

const (
	RegisterBootkey39FieldEccShift = 16
	RegisterBootkey39FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey39Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey39FieldEccMask) >> RegisterBootkey39FieldEccShift)
}

// RegisterBootkey310Type Bits 175:160 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey310Type uint32

func (r *RegisterBootkey310Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey310Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey310Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey310Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey310Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey310FieldBootkey310Shift = 0
	RegisterBootkey310FieldBootkey310Mask  = 0xffff
)

func (r *RegisterBootkey310Type) GetBootkey310() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey310FieldBootkey310Mask) >> RegisterBootkey310FieldBootkey310Shift)
}

const (
	RegisterBootkey310FieldEccShift = 16
	RegisterBootkey310FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey310Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey310FieldEccMask) >> RegisterBootkey310FieldEccShift)
}

// RegisterBootkey311Type Bits 191:176 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey311Type uint32

func (r *RegisterBootkey311Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey311Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey311Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey311Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey311Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey311FieldBootkey311Shift = 0
	RegisterBootkey311FieldBootkey311Mask  = 0xffff
)

func (r *RegisterBootkey311Type) GetBootkey311() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey311FieldBootkey311Mask) >> RegisterBootkey311FieldBootkey311Shift)
}

const (
	RegisterBootkey311FieldEccShift = 16
	RegisterBootkey311FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey311Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey311FieldEccMask) >> RegisterBootkey311FieldEccShift)
}

// RegisterBootkey312Type Bits 207:192 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey312Type uint32

func (r *RegisterBootkey312Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey312Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey312Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey312Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey312Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey312FieldBootkey312Shift = 0
	RegisterBootkey312FieldBootkey312Mask  = 0xffff
)

func (r *RegisterBootkey312Type) GetBootkey312() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey312FieldBootkey312Mask) >> RegisterBootkey312FieldBootkey312Shift)
}

const (
	RegisterBootkey312FieldEccShift = 16
	RegisterBootkey312FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey312Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey312FieldEccMask) >> RegisterBootkey312FieldEccShift)
}

// RegisterBootkey313Type Bits 223:208 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey313Type uint32

func (r *RegisterBootkey313Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey313Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey313Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey313Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey313Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey313FieldBootkey313Shift = 0
	RegisterBootkey313FieldBootkey313Mask  = 0xffff
)

func (r *RegisterBootkey313Type) GetBootkey313() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey313FieldBootkey313Mask) >> RegisterBootkey313FieldBootkey313Shift)
}

const (
	RegisterBootkey313FieldEccShift = 16
	RegisterBootkey313FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey313Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey313FieldEccMask) >> RegisterBootkey313FieldEccShift)
}

// RegisterBootkey314Type Bits 239:224 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey314Type uint32

func (r *RegisterBootkey314Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey314Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey314Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey314Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey314Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey314FieldBootkey314Shift = 0
	RegisterBootkey314FieldBootkey314Mask  = 0xffff
)

func (r *RegisterBootkey314Type) GetBootkey314() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey314FieldBootkey314Mask) >> RegisterBootkey314FieldBootkey314Shift)
}

const (
	RegisterBootkey314FieldEccShift = 16
	RegisterBootkey314FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey314Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey314FieldEccMask) >> RegisterBootkey314FieldEccShift)
}

// RegisterBootkey315Type Bits 255:240 of SHA-256 hash of boot key 3 (ECC)
type RegisterBootkey315Type uint32

func (r *RegisterBootkey315Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootkey315Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootkey315Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootkey315Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootkey315Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootkey315FieldBootkey315Shift = 0
	RegisterBootkey315FieldBootkey315Mask  = 0xffff
)

func (r *RegisterBootkey315Type) GetBootkey315() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey315FieldBootkey315Mask) >> RegisterBootkey315FieldBootkey315Shift)
}

const (
	RegisterBootkey315FieldEccShift = 16
	RegisterBootkey315FieldEccMask  = 0xff0000
)

func (r *RegisterBootkey315Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootkey315FieldEccMask) >> RegisterBootkey315FieldEccShift)
}

// RegisterKey10Type Bits 15:0 of OTP access key 1 (ECC)
type RegisterKey10Type uint32

func (r *RegisterKey10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey10FieldKey10Shift = 0
	RegisterKey10FieldKey10Mask  = 0xffff
)

func (r *RegisterKey10Type) GetKey10() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey10FieldKey10Mask) >> RegisterKey10FieldKey10Shift)
}

const (
	RegisterKey10FieldEccShift = 16
	RegisterKey10FieldEccMask  = 0xff0000
)

func (r *RegisterKey10Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey10FieldEccMask) >> RegisterKey10FieldEccShift)
}

// RegisterKey11Type Bits 31:16 of OTP access key 1 (ECC)
type RegisterKey11Type uint32

func (r *RegisterKey11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey11FieldKey11Shift = 0
	RegisterKey11FieldKey11Mask  = 0xffff
)

func (r *RegisterKey11Type) GetKey11() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey11FieldKey11Mask) >> RegisterKey11FieldKey11Shift)
}

const (
	RegisterKey11FieldEccShift = 16
	RegisterKey11FieldEccMask  = 0xff0000
)

func (r *RegisterKey11Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey11FieldEccMask) >> RegisterKey11FieldEccShift)
}

// RegisterKey12Type Bits 47:32 of OTP access key 1 (ECC)
type RegisterKey12Type uint32

func (r *RegisterKey12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey12FieldKey12Shift = 0
	RegisterKey12FieldKey12Mask  = 0xffff
)

func (r *RegisterKey12Type) GetKey12() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey12FieldKey12Mask) >> RegisterKey12FieldKey12Shift)
}

const (
	RegisterKey12FieldEccShift = 16
	RegisterKey12FieldEccMask  = 0xff0000
)

func (r *RegisterKey12Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey12FieldEccMask) >> RegisterKey12FieldEccShift)
}

// RegisterKey13Type Bits 63:48 of OTP access key 1 (ECC)
type RegisterKey13Type uint32

func (r *RegisterKey13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey13FieldKey13Shift = 0
	RegisterKey13FieldKey13Mask  = 0xffff
)

func (r *RegisterKey13Type) GetKey13() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey13FieldKey13Mask) >> RegisterKey13FieldKey13Shift)
}

const (
	RegisterKey13FieldEccShift = 16
	RegisterKey13FieldEccMask  = 0xff0000
)

func (r *RegisterKey13Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey13FieldEccMask) >> RegisterKey13FieldEccShift)
}

// RegisterKey14Type Bits 79:64 of OTP access key 1 (ECC)
type RegisterKey14Type uint32

func (r *RegisterKey14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey14FieldKey14Shift = 0
	RegisterKey14FieldKey14Mask  = 0xffff
)

func (r *RegisterKey14Type) GetKey14() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey14FieldKey14Mask) >> RegisterKey14FieldKey14Shift)
}

const (
	RegisterKey14FieldEccShift = 16
	RegisterKey14FieldEccMask  = 0xff0000
)

func (r *RegisterKey14Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey14FieldEccMask) >> RegisterKey14FieldEccShift)
}

// RegisterKey15Type Bits 95:80 of OTP access key 1 (ECC)
type RegisterKey15Type uint32

func (r *RegisterKey15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey15FieldKey15Shift = 0
	RegisterKey15FieldKey15Mask  = 0xffff
)

func (r *RegisterKey15Type) GetKey15() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey15FieldKey15Mask) >> RegisterKey15FieldKey15Shift)
}

const (
	RegisterKey15FieldEccShift = 16
	RegisterKey15FieldEccMask  = 0xff0000
)

func (r *RegisterKey15Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey15FieldEccMask) >> RegisterKey15FieldEccShift)
}

// RegisterKey16Type Bits 111:96 of OTP access key 1 (ECC)
type RegisterKey16Type uint32

func (r *RegisterKey16Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey16Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey16Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey16Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey16Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey16FieldKey16Shift = 0
	RegisterKey16FieldKey16Mask  = 0xffff
)

func (r *RegisterKey16Type) GetKey16() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey16FieldKey16Mask) >> RegisterKey16FieldKey16Shift)
}

const (
	RegisterKey16FieldEccShift = 16
	RegisterKey16FieldEccMask  = 0xff0000
)

func (r *RegisterKey16Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey16FieldEccMask) >> RegisterKey16FieldEccShift)
}

// RegisterKey17Type Bits 127:112 of OTP access key 1 (ECC)
type RegisterKey17Type uint32

func (r *RegisterKey17Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey17Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey17Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey17Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey17Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey17FieldKey17Shift = 0
	RegisterKey17FieldKey17Mask  = 0xffff
)

func (r *RegisterKey17Type) GetKey17() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey17FieldKey17Mask) >> RegisterKey17FieldKey17Shift)
}

const (
	RegisterKey17FieldEccShift = 16
	RegisterKey17FieldEccMask  = 0xff0000
)

func (r *RegisterKey17Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey17FieldEccMask) >> RegisterKey17FieldEccShift)
}

// RegisterKey20Type Bits 15:0 of OTP access key 2 (ECC)
type RegisterKey20Type uint32

func (r *RegisterKey20Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey20Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey20Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey20Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey20Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey20FieldKey20Shift = 0
	RegisterKey20FieldKey20Mask  = 0xffff
)

func (r *RegisterKey20Type) GetKey20() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey20FieldKey20Mask) >> RegisterKey20FieldKey20Shift)
}

const (
	RegisterKey20FieldEccShift = 16
	RegisterKey20FieldEccMask  = 0xff0000
)

func (r *RegisterKey20Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey20FieldEccMask) >> RegisterKey20FieldEccShift)
}

// RegisterKey21Type Bits 31:16 of OTP access key 2 (ECC)
type RegisterKey21Type uint32

func (r *RegisterKey21Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey21Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey21Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey21Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey21Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey21FieldKey21Shift = 0
	RegisterKey21FieldKey21Mask  = 0xffff
)

func (r *RegisterKey21Type) GetKey21() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey21FieldKey21Mask) >> RegisterKey21FieldKey21Shift)
}

const (
	RegisterKey21FieldEccShift = 16
	RegisterKey21FieldEccMask  = 0xff0000
)

func (r *RegisterKey21Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey21FieldEccMask) >> RegisterKey21FieldEccShift)
}

// RegisterKey22Type Bits 47:32 of OTP access key 2 (ECC)
type RegisterKey22Type uint32

func (r *RegisterKey22Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey22Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey22Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey22Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey22Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey22FieldKey22Shift = 0
	RegisterKey22FieldKey22Mask  = 0xffff
)

func (r *RegisterKey22Type) GetKey22() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey22FieldKey22Mask) >> RegisterKey22FieldKey22Shift)
}

const (
	RegisterKey22FieldEccShift = 16
	RegisterKey22FieldEccMask  = 0xff0000
)

func (r *RegisterKey22Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey22FieldEccMask) >> RegisterKey22FieldEccShift)
}

// RegisterKey23Type Bits 63:48 of OTP access key 2 (ECC)
type RegisterKey23Type uint32

func (r *RegisterKey23Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey23Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey23Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey23Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey23Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey23FieldKey23Shift = 0
	RegisterKey23FieldKey23Mask  = 0xffff
)

func (r *RegisterKey23Type) GetKey23() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey23FieldKey23Mask) >> RegisterKey23FieldKey23Shift)
}

const (
	RegisterKey23FieldEccShift = 16
	RegisterKey23FieldEccMask  = 0xff0000
)

func (r *RegisterKey23Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey23FieldEccMask) >> RegisterKey23FieldEccShift)
}

// RegisterKey24Type Bits 79:64 of OTP access key 2 (ECC)
type RegisterKey24Type uint32

func (r *RegisterKey24Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey24Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey24Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey24Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey24Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey24FieldKey24Shift = 0
	RegisterKey24FieldKey24Mask  = 0xffff
)

func (r *RegisterKey24Type) GetKey24() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey24FieldKey24Mask) >> RegisterKey24FieldKey24Shift)
}

const (
	RegisterKey24FieldEccShift = 16
	RegisterKey24FieldEccMask  = 0xff0000
)

func (r *RegisterKey24Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey24FieldEccMask) >> RegisterKey24FieldEccShift)
}

// RegisterKey25Type Bits 95:80 of OTP access key 2 (ECC)
type RegisterKey25Type uint32

func (r *RegisterKey25Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey25Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey25Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey25Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey25Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey25FieldKey25Shift = 0
	RegisterKey25FieldKey25Mask  = 0xffff
)

func (r *RegisterKey25Type) GetKey25() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey25FieldKey25Mask) >> RegisterKey25FieldKey25Shift)
}

const (
	RegisterKey25FieldEccShift = 16
	RegisterKey25FieldEccMask  = 0xff0000
)

func (r *RegisterKey25Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey25FieldEccMask) >> RegisterKey25FieldEccShift)
}

// RegisterKey26Type Bits 111:96 of OTP access key 2 (ECC)
type RegisterKey26Type uint32

func (r *RegisterKey26Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey26Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey26Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey26Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey26Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey26FieldKey26Shift = 0
	RegisterKey26FieldKey26Mask  = 0xffff
)

func (r *RegisterKey26Type) GetKey26() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey26FieldKey26Mask) >> RegisterKey26FieldKey26Shift)
}

const (
	RegisterKey26FieldEccShift = 16
	RegisterKey26FieldEccMask  = 0xff0000
)

func (r *RegisterKey26Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey26FieldEccMask) >> RegisterKey26FieldEccShift)
}

// RegisterKey27Type Bits 127:112 of OTP access key 2 (ECC)
type RegisterKey27Type uint32

func (r *RegisterKey27Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey27Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey27Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey27Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey27Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey27FieldKey27Shift = 0
	RegisterKey27FieldKey27Mask  = 0xffff
)

func (r *RegisterKey27Type) GetKey27() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey27FieldKey27Mask) >> RegisterKey27FieldKey27Shift)
}

const (
	RegisterKey27FieldEccShift = 16
	RegisterKey27FieldEccMask  = 0xff0000
)

func (r *RegisterKey27Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey27FieldEccMask) >> RegisterKey27FieldEccShift)
}

// RegisterKey30Type Bits 15:0 of OTP access key 3 (ECC)
type RegisterKey30Type uint32

func (r *RegisterKey30Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey30Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey30Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey30Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey30Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey30FieldKey30Shift = 0
	RegisterKey30FieldKey30Mask  = 0xffff
)

func (r *RegisterKey30Type) GetKey30() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey30FieldKey30Mask) >> RegisterKey30FieldKey30Shift)
}

const (
	RegisterKey30FieldEccShift = 16
	RegisterKey30FieldEccMask  = 0xff0000
)

func (r *RegisterKey30Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey30FieldEccMask) >> RegisterKey30FieldEccShift)
}

// RegisterKey31Type Bits 31:16 of OTP access key 3 (ECC)
type RegisterKey31Type uint32

func (r *RegisterKey31Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey31Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey31Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey31Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey31Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey31FieldKey31Shift = 0
	RegisterKey31FieldKey31Mask  = 0xffff
)

func (r *RegisterKey31Type) GetKey31() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey31FieldKey31Mask) >> RegisterKey31FieldKey31Shift)
}

const (
	RegisterKey31FieldEccShift = 16
	RegisterKey31FieldEccMask  = 0xff0000
)

func (r *RegisterKey31Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey31FieldEccMask) >> RegisterKey31FieldEccShift)
}

// RegisterKey32Type Bits 47:32 of OTP access key 3 (ECC)
type RegisterKey32Type uint32

func (r *RegisterKey32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey32FieldKey32Shift = 0
	RegisterKey32FieldKey32Mask  = 0xffff
)

func (r *RegisterKey32Type) GetKey32() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey32FieldKey32Mask) >> RegisterKey32FieldKey32Shift)
}

const (
	RegisterKey32FieldEccShift = 16
	RegisterKey32FieldEccMask  = 0xff0000
)

func (r *RegisterKey32Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey32FieldEccMask) >> RegisterKey32FieldEccShift)
}

// RegisterKey33Type Bits 63:48 of OTP access key 3 (ECC)
type RegisterKey33Type uint32

func (r *RegisterKey33Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey33Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey33Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey33Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey33Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey33FieldKey33Shift = 0
	RegisterKey33FieldKey33Mask  = 0xffff
)

func (r *RegisterKey33Type) GetKey33() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey33FieldKey33Mask) >> RegisterKey33FieldKey33Shift)
}

const (
	RegisterKey33FieldEccShift = 16
	RegisterKey33FieldEccMask  = 0xff0000
)

func (r *RegisterKey33Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey33FieldEccMask) >> RegisterKey33FieldEccShift)
}

// RegisterKey34Type Bits 79:64 of OTP access key 3 (ECC)
type RegisterKey34Type uint32

func (r *RegisterKey34Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey34Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey34Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey34Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey34Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey34FieldKey34Shift = 0
	RegisterKey34FieldKey34Mask  = 0xffff
)

func (r *RegisterKey34Type) GetKey34() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey34FieldKey34Mask) >> RegisterKey34FieldKey34Shift)
}

const (
	RegisterKey34FieldEccShift = 16
	RegisterKey34FieldEccMask  = 0xff0000
)

func (r *RegisterKey34Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey34FieldEccMask) >> RegisterKey34FieldEccShift)
}

// RegisterKey35Type Bits 95:80 of OTP access key 3 (ECC)
type RegisterKey35Type uint32

func (r *RegisterKey35Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey35Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey35Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey35Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey35Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey35FieldKey35Shift = 0
	RegisterKey35FieldKey35Mask  = 0xffff
)

func (r *RegisterKey35Type) GetKey35() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey35FieldKey35Mask) >> RegisterKey35FieldKey35Shift)
}

const (
	RegisterKey35FieldEccShift = 16
	RegisterKey35FieldEccMask  = 0xff0000
)

func (r *RegisterKey35Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey35FieldEccMask) >> RegisterKey35FieldEccShift)
}

// RegisterKey36Type Bits 111:96 of OTP access key 3 (ECC)
type RegisterKey36Type uint32

func (r *RegisterKey36Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey36Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey36Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey36Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey36Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey36FieldKey36Shift = 0
	RegisterKey36FieldKey36Mask  = 0xffff
)

func (r *RegisterKey36Type) GetKey36() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey36FieldKey36Mask) >> RegisterKey36FieldKey36Shift)
}

const (
	RegisterKey36FieldEccShift = 16
	RegisterKey36FieldEccMask  = 0xff0000
)

func (r *RegisterKey36Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey36FieldEccMask) >> RegisterKey36FieldEccShift)
}

// RegisterKey37Type Bits 127:112 of OTP access key 3 (ECC)
type RegisterKey37Type uint32

func (r *RegisterKey37Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey37Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey37Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey37Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey37Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey37FieldKey37Shift = 0
	RegisterKey37FieldKey37Mask  = 0xffff
)

func (r *RegisterKey37Type) GetKey37() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey37FieldKey37Mask) >> RegisterKey37FieldKey37Shift)
}

const (
	RegisterKey37FieldEccShift = 16
	RegisterKey37FieldEccMask  = 0xff0000
)

func (r *RegisterKey37Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey37FieldEccMask) >> RegisterKey37FieldEccShift)
}

// RegisterKey40Type Bits 15:0 of OTP access key 4 (ECC)
type RegisterKey40Type uint32

func (r *RegisterKey40Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey40Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey40Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey40Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey40Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey40FieldKey40Shift = 0
	RegisterKey40FieldKey40Mask  = 0xffff
)

func (r *RegisterKey40Type) GetKey40() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey40FieldKey40Mask) >> RegisterKey40FieldKey40Shift)
}

const (
	RegisterKey40FieldEccShift = 16
	RegisterKey40FieldEccMask  = 0xff0000
)

func (r *RegisterKey40Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey40FieldEccMask) >> RegisterKey40FieldEccShift)
}

// RegisterKey41Type Bits 31:16 of OTP access key 4 (ECC)
type RegisterKey41Type uint32

func (r *RegisterKey41Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey41Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey41Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey41Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey41Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey41FieldKey41Shift = 0
	RegisterKey41FieldKey41Mask  = 0xffff
)

func (r *RegisterKey41Type) GetKey41() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey41FieldKey41Mask) >> RegisterKey41FieldKey41Shift)
}

const (
	RegisterKey41FieldEccShift = 16
	RegisterKey41FieldEccMask  = 0xff0000
)

func (r *RegisterKey41Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey41FieldEccMask) >> RegisterKey41FieldEccShift)
}

// RegisterKey42Type Bits 47:32 of OTP access key 4 (ECC)
type RegisterKey42Type uint32

func (r *RegisterKey42Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey42Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey42Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey42Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey42Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey42FieldKey42Shift = 0
	RegisterKey42FieldKey42Mask  = 0xffff
)

func (r *RegisterKey42Type) GetKey42() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey42FieldKey42Mask) >> RegisterKey42FieldKey42Shift)
}

const (
	RegisterKey42FieldEccShift = 16
	RegisterKey42FieldEccMask  = 0xff0000
)

func (r *RegisterKey42Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey42FieldEccMask) >> RegisterKey42FieldEccShift)
}

// RegisterKey43Type Bits 63:48 of OTP access key 4 (ECC)
type RegisterKey43Type uint32

func (r *RegisterKey43Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey43Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey43Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey43Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey43Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey43FieldKey43Shift = 0
	RegisterKey43FieldKey43Mask  = 0xffff
)

func (r *RegisterKey43Type) GetKey43() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey43FieldKey43Mask) >> RegisterKey43FieldKey43Shift)
}

const (
	RegisterKey43FieldEccShift = 16
	RegisterKey43FieldEccMask  = 0xff0000
)

func (r *RegisterKey43Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey43FieldEccMask) >> RegisterKey43FieldEccShift)
}

// RegisterKey44Type Bits 79:64 of OTP access key 4 (ECC)
type RegisterKey44Type uint32

func (r *RegisterKey44Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey44Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey44Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey44Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey44Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey44FieldKey44Shift = 0
	RegisterKey44FieldKey44Mask  = 0xffff
)

func (r *RegisterKey44Type) GetKey44() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey44FieldKey44Mask) >> RegisterKey44FieldKey44Shift)
}

const (
	RegisterKey44FieldEccShift = 16
	RegisterKey44FieldEccMask  = 0xff0000
)

func (r *RegisterKey44Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey44FieldEccMask) >> RegisterKey44FieldEccShift)
}

// RegisterKey45Type Bits 95:80 of OTP access key 4 (ECC)
type RegisterKey45Type uint32

func (r *RegisterKey45Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey45Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey45Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey45Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey45Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey45FieldKey45Shift = 0
	RegisterKey45FieldKey45Mask  = 0xffff
)

func (r *RegisterKey45Type) GetKey45() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey45FieldKey45Mask) >> RegisterKey45FieldKey45Shift)
}

const (
	RegisterKey45FieldEccShift = 16
	RegisterKey45FieldEccMask  = 0xff0000
)

func (r *RegisterKey45Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey45FieldEccMask) >> RegisterKey45FieldEccShift)
}

// RegisterKey46Type Bits 111:96 of OTP access key 4 (ECC)
type RegisterKey46Type uint32

func (r *RegisterKey46Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey46Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey46Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey46Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey46Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey46FieldKey46Shift = 0
	RegisterKey46FieldKey46Mask  = 0xffff
)

func (r *RegisterKey46Type) GetKey46() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey46FieldKey46Mask) >> RegisterKey46FieldKey46Shift)
}

const (
	RegisterKey46FieldEccShift = 16
	RegisterKey46FieldEccMask  = 0xff0000
)

func (r *RegisterKey46Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey46FieldEccMask) >> RegisterKey46FieldEccShift)
}

// RegisterKey47Type Bits 127:112 of OTP access key 4 (ECC)
type RegisterKey47Type uint32

func (r *RegisterKey47Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey47Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey47Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey47Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey47Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey47FieldKey47Shift = 0
	RegisterKey47FieldKey47Mask  = 0xffff
)

func (r *RegisterKey47Type) GetKey47() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey47FieldKey47Mask) >> RegisterKey47FieldKey47Shift)
}

const (
	RegisterKey47FieldEccShift = 16
	RegisterKey47FieldEccMask  = 0xff0000
)

func (r *RegisterKey47Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey47FieldEccMask) >> RegisterKey47FieldEccShift)
}

// RegisterKey50Type Bits 15:0 of OTP access key 5 (ECC)
type RegisterKey50Type uint32

func (r *RegisterKey50Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey50Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey50Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey50Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey50Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey50FieldKey50Shift = 0
	RegisterKey50FieldKey50Mask  = 0xffff
)

func (r *RegisterKey50Type) GetKey50() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey50FieldKey50Mask) >> RegisterKey50FieldKey50Shift)
}

const (
	RegisterKey50FieldEccShift = 16
	RegisterKey50FieldEccMask  = 0xff0000
)

func (r *RegisterKey50Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey50FieldEccMask) >> RegisterKey50FieldEccShift)
}

// RegisterKey51Type Bits 31:16 of OTP access key 5 (ECC)
type RegisterKey51Type uint32

func (r *RegisterKey51Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey51Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey51Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey51Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey51Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey51FieldKey51Shift = 0
	RegisterKey51FieldKey51Mask  = 0xffff
)

func (r *RegisterKey51Type) GetKey51() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey51FieldKey51Mask) >> RegisterKey51FieldKey51Shift)
}

const (
	RegisterKey51FieldEccShift = 16
	RegisterKey51FieldEccMask  = 0xff0000
)

func (r *RegisterKey51Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey51FieldEccMask) >> RegisterKey51FieldEccShift)
}

// RegisterKey52Type Bits 47:32 of OTP access key 5 (ECC)
type RegisterKey52Type uint32

func (r *RegisterKey52Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey52Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey52Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey52Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey52Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey52FieldKey52Shift = 0
	RegisterKey52FieldKey52Mask  = 0xffff
)

func (r *RegisterKey52Type) GetKey52() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey52FieldKey52Mask) >> RegisterKey52FieldKey52Shift)
}

const (
	RegisterKey52FieldEccShift = 16
	RegisterKey52FieldEccMask  = 0xff0000
)

func (r *RegisterKey52Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey52FieldEccMask) >> RegisterKey52FieldEccShift)
}

// RegisterKey53Type Bits 63:48 of OTP access key 5 (ECC)
type RegisterKey53Type uint32

func (r *RegisterKey53Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey53Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey53Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey53Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey53Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey53FieldKey53Shift = 0
	RegisterKey53FieldKey53Mask  = 0xffff
)

func (r *RegisterKey53Type) GetKey53() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey53FieldKey53Mask) >> RegisterKey53FieldKey53Shift)
}

const (
	RegisterKey53FieldEccShift = 16
	RegisterKey53FieldEccMask  = 0xff0000
)

func (r *RegisterKey53Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey53FieldEccMask) >> RegisterKey53FieldEccShift)
}

// RegisterKey54Type Bits 79:64 of OTP access key 5 (ECC)
type RegisterKey54Type uint32

func (r *RegisterKey54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey54FieldKey54Shift = 0
	RegisterKey54FieldKey54Mask  = 0xffff
)

func (r *RegisterKey54Type) GetKey54() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey54FieldKey54Mask) >> RegisterKey54FieldKey54Shift)
}

const (
	RegisterKey54FieldEccShift = 16
	RegisterKey54FieldEccMask  = 0xff0000
)

func (r *RegisterKey54Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey54FieldEccMask) >> RegisterKey54FieldEccShift)
}

// RegisterKey55Type Bits 95:80 of OTP access key 5 (ECC)
type RegisterKey55Type uint32

func (r *RegisterKey55Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey55Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey55Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey55Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey55Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey55FieldKey55Shift = 0
	RegisterKey55FieldKey55Mask  = 0xffff
)

func (r *RegisterKey55Type) GetKey55() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey55FieldKey55Mask) >> RegisterKey55FieldKey55Shift)
}

const (
	RegisterKey55FieldEccShift = 16
	RegisterKey55FieldEccMask  = 0xff0000
)

func (r *RegisterKey55Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey55FieldEccMask) >> RegisterKey55FieldEccShift)
}

// RegisterKey56Type Bits 111:96 of OTP access key 5 (ECC)
type RegisterKey56Type uint32

func (r *RegisterKey56Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey56Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey56Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey56Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey56Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey56FieldKey56Shift = 0
	RegisterKey56FieldKey56Mask  = 0xffff
)

func (r *RegisterKey56Type) GetKey56() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey56FieldKey56Mask) >> RegisterKey56FieldKey56Shift)
}

const (
	RegisterKey56FieldEccShift = 16
	RegisterKey56FieldEccMask  = 0xff0000
)

func (r *RegisterKey56Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey56FieldEccMask) >> RegisterKey56FieldEccShift)
}

// RegisterKey57Type Bits 127:112 of OTP access key 5 (ECC)
type RegisterKey57Type uint32

func (r *RegisterKey57Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey57Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey57Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey57Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey57Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey57FieldKey57Shift = 0
	RegisterKey57FieldKey57Mask  = 0xffff
)

func (r *RegisterKey57Type) GetKey57() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey57FieldKey57Mask) >> RegisterKey57FieldKey57Shift)
}

const (
	RegisterKey57FieldEccShift = 16
	RegisterKey57FieldEccMask  = 0xff0000
)

func (r *RegisterKey57Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey57FieldEccMask) >> RegisterKey57FieldEccShift)
}

// RegisterKey60Type Bits 15:0 of OTP access key 6 (ECC)
type RegisterKey60Type uint32

func (r *RegisterKey60Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey60Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey60Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey60Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey60Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey60FieldKey60Shift = 0
	RegisterKey60FieldKey60Mask  = 0xffff
)

func (r *RegisterKey60Type) GetKey60() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey60FieldKey60Mask) >> RegisterKey60FieldKey60Shift)
}

const (
	RegisterKey60FieldEccShift = 16
	RegisterKey60FieldEccMask  = 0xff0000
)

func (r *RegisterKey60Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey60FieldEccMask) >> RegisterKey60FieldEccShift)
}

// RegisterKey61Type Bits 31:16 of OTP access key 6 (ECC)
type RegisterKey61Type uint32

func (r *RegisterKey61Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey61Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey61Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey61Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey61Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey61FieldKey61Shift = 0
	RegisterKey61FieldKey61Mask  = 0xffff
)

func (r *RegisterKey61Type) GetKey61() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey61FieldKey61Mask) >> RegisterKey61FieldKey61Shift)
}

const (
	RegisterKey61FieldEccShift = 16
	RegisterKey61FieldEccMask  = 0xff0000
)

func (r *RegisterKey61Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey61FieldEccMask) >> RegisterKey61FieldEccShift)
}

// RegisterKey62Type Bits 47:32 of OTP access key 6 (ECC)
type RegisterKey62Type uint32

func (r *RegisterKey62Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey62Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey62Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey62Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey62Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey62FieldKey62Shift = 0
	RegisterKey62FieldKey62Mask  = 0xffff
)

func (r *RegisterKey62Type) GetKey62() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey62FieldKey62Mask) >> RegisterKey62FieldKey62Shift)
}

const (
	RegisterKey62FieldEccShift = 16
	RegisterKey62FieldEccMask  = 0xff0000
)

func (r *RegisterKey62Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey62FieldEccMask) >> RegisterKey62FieldEccShift)
}

// RegisterKey63Type Bits 63:48 of OTP access key 6 (ECC)
type RegisterKey63Type uint32

func (r *RegisterKey63Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey63Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey63Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey63Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey63Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey63FieldKey63Shift = 0
	RegisterKey63FieldKey63Mask  = 0xffff
)

func (r *RegisterKey63Type) GetKey63() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey63FieldKey63Mask) >> RegisterKey63FieldKey63Shift)
}

const (
	RegisterKey63FieldEccShift = 16
	RegisterKey63FieldEccMask  = 0xff0000
)

func (r *RegisterKey63Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey63FieldEccMask) >> RegisterKey63FieldEccShift)
}

// RegisterKey64Type Bits 79:64 of OTP access key 6 (ECC)
type RegisterKey64Type uint32

func (r *RegisterKey64Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey64Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey64Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey64Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey64Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey64FieldKey64Shift = 0
	RegisterKey64FieldKey64Mask  = 0xffff
)

func (r *RegisterKey64Type) GetKey64() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey64FieldKey64Mask) >> RegisterKey64FieldKey64Shift)
}

const (
	RegisterKey64FieldEccShift = 16
	RegisterKey64FieldEccMask  = 0xff0000
)

func (r *RegisterKey64Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey64FieldEccMask) >> RegisterKey64FieldEccShift)
}

// RegisterKey65Type Bits 95:80 of OTP access key 6 (ECC)
type RegisterKey65Type uint32

func (r *RegisterKey65Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey65Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey65Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey65Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey65Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey65FieldKey65Shift = 0
	RegisterKey65FieldKey65Mask  = 0xffff
)

func (r *RegisterKey65Type) GetKey65() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey65FieldKey65Mask) >> RegisterKey65FieldKey65Shift)
}

const (
	RegisterKey65FieldEccShift = 16
	RegisterKey65FieldEccMask  = 0xff0000
)

func (r *RegisterKey65Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey65FieldEccMask) >> RegisterKey65FieldEccShift)
}

// RegisterKey66Type Bits 111:96 of OTP access key 6 (ECC)
type RegisterKey66Type uint32

func (r *RegisterKey66Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey66Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey66Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey66Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey66Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey66FieldKey66Shift = 0
	RegisterKey66FieldKey66Mask  = 0xffff
)

func (r *RegisterKey66Type) GetKey66() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey66FieldKey66Mask) >> RegisterKey66FieldKey66Shift)
}

const (
	RegisterKey66FieldEccShift = 16
	RegisterKey66FieldEccMask  = 0xff0000
)

func (r *RegisterKey66Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey66FieldEccMask) >> RegisterKey66FieldEccShift)
}

// RegisterKey67Type Bits 127:112 of OTP access key 6 (ECC)
type RegisterKey67Type uint32

func (r *RegisterKey67Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey67Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey67Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey67Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey67Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey67FieldKey67Shift = 0
	RegisterKey67FieldKey67Mask  = 0xffff
)

func (r *RegisterKey67Type) GetKey67() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterKey67FieldKey67Mask) >> RegisterKey67FieldKey67Shift)
}

const (
	RegisterKey67FieldEccShift = 16
	RegisterKey67FieldEccMask  = 0xff0000
)

func (r *RegisterKey67Type) GetEcc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterKey67FieldEccMask) >> RegisterKey67FieldEccShift)
}

// RegisterKey1validType Valid flag for key 1. Once the valid flag is set, the key can no longer be read or written, and becomes a valid fixed key for protecting OTP pages.
type RegisterKey1validType uint32

func (r *RegisterKey1validType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey1validType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey1validType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey1validType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey1validType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey1validFieldValidShift = 0
	RegisterKey1validFieldValidMask  = 0x1
)

func (r *RegisterKey1validType) GetValid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey1validFieldValidMask) != 0
}

const (
	RegisterKey1validFieldValidr1Shift = 8
	RegisterKey1validFieldValidr1Mask  = 0x100
)

// GetValidr1 Redundant copy of VALID, with 3-way majority vote
func (r *RegisterKey1validType) GetValidr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey1validFieldValidr1Mask) != 0
}

const (
	RegisterKey1validFieldValidr2Shift = 16
	RegisterKey1validFieldValidr2Mask  = 0x10000
)

// GetValidr2 Redundant copy of VALID, with 3-way majority vote
func (r *RegisterKey1validType) GetValidr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey1validFieldValidr2Mask) != 0
}

// RegisterKey2validType Valid flag for key 2. Once the valid flag is set, the key can no longer be read or written, and becomes a valid fixed key for protecting OTP pages.
type RegisterKey2validType uint32

func (r *RegisterKey2validType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey2validType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey2validType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey2validType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey2validType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey2validFieldValidShift = 0
	RegisterKey2validFieldValidMask  = 0x1
)

func (r *RegisterKey2validType) GetValid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey2validFieldValidMask) != 0
}

const (
	RegisterKey2validFieldValidr1Shift = 8
	RegisterKey2validFieldValidr1Mask  = 0x100
)

// GetValidr1 Redundant copy of VALID, with 3-way majority vote
func (r *RegisterKey2validType) GetValidr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey2validFieldValidr1Mask) != 0
}

const (
	RegisterKey2validFieldValidr2Shift = 16
	RegisterKey2validFieldValidr2Mask  = 0x10000
)

// GetValidr2 Redundant copy of VALID, with 3-way majority vote
func (r *RegisterKey2validType) GetValidr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey2validFieldValidr2Mask) != 0
}

// RegisterKey3validType Valid flag for key 3. Once the valid flag is set, the key can no longer be read or written, and becomes a valid fixed key for protecting OTP pages.
type RegisterKey3validType uint32

func (r *RegisterKey3validType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey3validType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey3validType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey3validType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey3validType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey3validFieldValidShift = 0
	RegisterKey3validFieldValidMask  = 0x1
)

func (r *RegisterKey3validType) GetValid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey3validFieldValidMask) != 0
}

const (
	RegisterKey3validFieldValidr1Shift = 8
	RegisterKey3validFieldValidr1Mask  = 0x100
)

// GetValidr1 Redundant copy of VALID, with 3-way majority vote
func (r *RegisterKey3validType) GetValidr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey3validFieldValidr1Mask) != 0
}

const (
	RegisterKey3validFieldValidr2Shift = 16
	RegisterKey3validFieldValidr2Mask  = 0x10000
)

// GetValidr2 Redundant copy of VALID, with 3-way majority vote
func (r *RegisterKey3validType) GetValidr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey3validFieldValidr2Mask) != 0
}

// RegisterKey4validType Valid flag for key 4. Once the valid flag is set, the key can no longer be read or written, and becomes a valid fixed key for protecting OTP pages.
type RegisterKey4validType uint32

func (r *RegisterKey4validType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey4validType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey4validType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey4validType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey4validType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey4validFieldValidShift = 0
	RegisterKey4validFieldValidMask  = 0x1
)

func (r *RegisterKey4validType) GetValid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey4validFieldValidMask) != 0
}

const (
	RegisterKey4validFieldValidr1Shift = 8
	RegisterKey4validFieldValidr1Mask  = 0x100
)

// GetValidr1 Redundant copy of VALID, with 3-way majority vote
func (r *RegisterKey4validType) GetValidr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey4validFieldValidr1Mask) != 0
}

const (
	RegisterKey4validFieldValidr2Shift = 16
	RegisterKey4validFieldValidr2Mask  = 0x10000
)

// GetValidr2 Redundant copy of VALID, with 3-way majority vote
func (r *RegisterKey4validType) GetValidr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey4validFieldValidr2Mask) != 0
}

// RegisterKey5validType Valid flag for key 5. Once the valid flag is set, the key can no longer be read or written, and becomes a valid fixed key for protecting OTP pages.
type RegisterKey5validType uint32

func (r *RegisterKey5validType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey5validType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey5validType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey5validType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey5validType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey5validFieldValidShift = 0
	RegisterKey5validFieldValidMask  = 0x1
)

func (r *RegisterKey5validType) GetValid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey5validFieldValidMask) != 0
}

const (
	RegisterKey5validFieldValidr1Shift = 8
	RegisterKey5validFieldValidr1Mask  = 0x100
)

// GetValidr1 Redundant copy of VALID, with 3-way majority vote
func (r *RegisterKey5validType) GetValidr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey5validFieldValidr1Mask) != 0
}

const (
	RegisterKey5validFieldValidr2Shift = 16
	RegisterKey5validFieldValidr2Mask  = 0x10000
)

// GetValidr2 Redundant copy of VALID, with 3-way majority vote
func (r *RegisterKey5validType) GetValidr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey5validFieldValidr2Mask) != 0
}

// RegisterKey6validType Valid flag for key 6. Once the valid flag is set, the key can no longer be read or written, and becomes a valid fixed key for protecting OTP pages.
type RegisterKey6validType uint32

func (r *RegisterKey6validType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterKey6validType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterKey6validType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterKey6validType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterKey6validType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterKey6validFieldValidShift = 0
	RegisterKey6validFieldValidMask  = 0x1
)

func (r *RegisterKey6validType) GetValid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey6validFieldValidMask) != 0
}

const (
	RegisterKey6validFieldValidr1Shift = 8
	RegisterKey6validFieldValidr1Mask  = 0x100
)

// GetValidr1 Redundant copy of VALID, with 3-way majority vote
func (r *RegisterKey6validType) GetValidr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey6validFieldValidr1Mask) != 0
}

const (
	RegisterKey6validFieldValidr2Shift = 16
	RegisterKey6validFieldValidr2Mask  = 0x10000
)

// GetValidr2 Redundant copy of VALID, with 3-way majority vote
func (r *RegisterKey6validType) GetValidr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterKey6validFieldValidr2Mask) != 0
}

// RegisterPage0lock0Type Lock configuration LSBs for page 0 (rows 0x0 through 0x3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage0lock0Type uint32

func (r *RegisterPage0lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage0lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage0lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage0lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage0lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage0lock0FieldKeywShift = 0
	RegisterPage0lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage0lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage0lock0FieldKeywMask) >> RegisterPage0lock0FieldKeywShift)
}

const (
	RegisterPage0lock0FieldKeyrShift = 3
	RegisterPage0lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage0lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage0lock0FieldKeyrMask) >> RegisterPage0lock0FieldKeyrShift)
}

type RegisterPage0lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage0lock0FieldNokeystateEnumRead_only    RegisterPage0lock0FieldNo_key_stateEnumType = false
	RegisterPage0lock0FieldNokeystateEnumInaccessible RegisterPage0lock0FieldNo_key_stateEnumType = true

	RegisterPage0lock0FieldNokeystateShift = 6
	RegisterPage0lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage0lock0Type) GetNokeystate() RegisterPage0lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage0lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage0lock0FieldR1Shift = 8
	RegisterPage0lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage0lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage0lock0FieldR1Mask) >> RegisterPage0lock0FieldR1Shift)
}

const (
	RegisterPage0lock0FieldR2Shift = 16
	RegisterPage0lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage0lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage0lock0FieldR2Mask) >> RegisterPage0lock0FieldR2Shift)
}

// RegisterPage0lock1Type Lock configuration MSBs for page 0 (rows 0x0 through 0x3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage0lock1Type uint32

func (r *RegisterPage0lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage0lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage0lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage0lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage0lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage0lock1FieldLock_sEnumType uint8

const (
	// RegisterPage0lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage0lock1FieldLocksEnumRead_write RegisterPage0lock1FieldLock_sEnumType = 0x0

	// RegisterPage0lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage0lock1FieldLocksEnumRead_only RegisterPage0lock1FieldLock_sEnumType = 0x1

	// RegisterPage0lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage0lock1FieldLocksEnumReserved RegisterPage0lock1FieldLock_sEnumType = 0x2

	// RegisterPage0lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage0lock1FieldLocksEnumInaccessible RegisterPage0lock1FieldLock_sEnumType = 0x3

	RegisterPage0lock1FieldLocksShift = 0
	RegisterPage0lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage0lock1Type) GetLocks() RegisterPage0lock1FieldLock_sEnumType {
	return RegisterPage0lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage0lock1FieldLocksMask) >> RegisterPage0lock1FieldLocksShift)
}

type RegisterPage0lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage0lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage0lock1FieldLocknsEnumRead_write RegisterPage0lock1FieldLock_nsEnumType = 0x0

	// RegisterPage0lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage0lock1FieldLocknsEnumRead_only RegisterPage0lock1FieldLock_nsEnumType = 0x1

	// RegisterPage0lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage0lock1FieldLocknsEnumReserved RegisterPage0lock1FieldLock_nsEnumType = 0x2

	// RegisterPage0lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage0lock1FieldLocknsEnumInaccessible RegisterPage0lock1FieldLock_nsEnumType = 0x3

	RegisterPage0lock1FieldLocknsShift = 2
	RegisterPage0lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage0lock1Type) GetLockns() RegisterPage0lock1FieldLock_nsEnumType {
	return RegisterPage0lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage0lock1FieldLocknsMask) >> RegisterPage0lock1FieldLocknsShift)
}

type RegisterPage0lock1FieldLock_blEnumType uint8

const (
	// RegisterPage0lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage0lock1FieldLockblEnumRead_write RegisterPage0lock1FieldLock_blEnumType = 0x0

	// RegisterPage0lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage0lock1FieldLockblEnumRead_only RegisterPage0lock1FieldLock_blEnumType = 0x1

	// RegisterPage0lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage0lock1FieldLockblEnumReserved RegisterPage0lock1FieldLock_blEnumType = 0x2

	// RegisterPage0lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage0lock1FieldLockblEnumInaccessible RegisterPage0lock1FieldLock_blEnumType = 0x3

	RegisterPage0lock1FieldLockblShift = 4
	RegisterPage0lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage0lock1Type) GetLockbl() RegisterPage0lock1FieldLock_blEnumType {
	return RegisterPage0lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage0lock1FieldLockblMask) >> RegisterPage0lock1FieldLockblShift)
}

const (
	RegisterPage0lock1FieldR1Shift = 8
	RegisterPage0lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage0lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage0lock1FieldR1Mask) >> RegisterPage0lock1FieldR1Shift)
}

const (
	RegisterPage0lock1FieldR2Shift = 16
	RegisterPage0lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage0lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage0lock1FieldR2Mask) >> RegisterPage0lock1FieldR2Shift)
}

// RegisterPage1lock0Type Lock configuration LSBs for page 1 (rows 0x40 through 0x7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage1lock0Type uint32

func (r *RegisterPage1lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage1lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage1lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage1lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage1lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage1lock0FieldKeywShift = 0
	RegisterPage1lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage1lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage1lock0FieldKeywMask) >> RegisterPage1lock0FieldKeywShift)
}

const (
	RegisterPage1lock0FieldKeyrShift = 3
	RegisterPage1lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage1lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage1lock0FieldKeyrMask) >> RegisterPage1lock0FieldKeyrShift)
}

type RegisterPage1lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage1lock0FieldNokeystateEnumRead_only    RegisterPage1lock0FieldNo_key_stateEnumType = false
	RegisterPage1lock0FieldNokeystateEnumInaccessible RegisterPage1lock0FieldNo_key_stateEnumType = true

	RegisterPage1lock0FieldNokeystateShift = 6
	RegisterPage1lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage1lock0Type) GetNokeystate() RegisterPage1lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage1lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage1lock0FieldR1Shift = 8
	RegisterPage1lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage1lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage1lock0FieldR1Mask) >> RegisterPage1lock0FieldR1Shift)
}

const (
	RegisterPage1lock0FieldR2Shift = 16
	RegisterPage1lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage1lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage1lock0FieldR2Mask) >> RegisterPage1lock0FieldR2Shift)
}

// RegisterPage1lock1Type Lock configuration MSBs for page 1 (rows 0x40 through 0x7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage1lock1Type uint32

func (r *RegisterPage1lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage1lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage1lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage1lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage1lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage1lock1FieldLock_sEnumType uint8

const (
	// RegisterPage1lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage1lock1FieldLocksEnumRead_write RegisterPage1lock1FieldLock_sEnumType = 0x0

	// RegisterPage1lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage1lock1FieldLocksEnumRead_only RegisterPage1lock1FieldLock_sEnumType = 0x1

	// RegisterPage1lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage1lock1FieldLocksEnumReserved RegisterPage1lock1FieldLock_sEnumType = 0x2

	// RegisterPage1lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage1lock1FieldLocksEnumInaccessible RegisterPage1lock1FieldLock_sEnumType = 0x3

	RegisterPage1lock1FieldLocksShift = 0
	RegisterPage1lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage1lock1Type) GetLocks() RegisterPage1lock1FieldLock_sEnumType {
	return RegisterPage1lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage1lock1FieldLocksMask) >> RegisterPage1lock1FieldLocksShift)
}

type RegisterPage1lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage1lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage1lock1FieldLocknsEnumRead_write RegisterPage1lock1FieldLock_nsEnumType = 0x0

	// RegisterPage1lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage1lock1FieldLocknsEnumRead_only RegisterPage1lock1FieldLock_nsEnumType = 0x1

	// RegisterPage1lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage1lock1FieldLocknsEnumReserved RegisterPage1lock1FieldLock_nsEnumType = 0x2

	// RegisterPage1lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage1lock1FieldLocknsEnumInaccessible RegisterPage1lock1FieldLock_nsEnumType = 0x3

	RegisterPage1lock1FieldLocknsShift = 2
	RegisterPage1lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage1lock1Type) GetLockns() RegisterPage1lock1FieldLock_nsEnumType {
	return RegisterPage1lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage1lock1FieldLocknsMask) >> RegisterPage1lock1FieldLocknsShift)
}

type RegisterPage1lock1FieldLock_blEnumType uint8

const (
	// RegisterPage1lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage1lock1FieldLockblEnumRead_write RegisterPage1lock1FieldLock_blEnumType = 0x0

	// RegisterPage1lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage1lock1FieldLockblEnumRead_only RegisterPage1lock1FieldLock_blEnumType = 0x1

	// RegisterPage1lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage1lock1FieldLockblEnumReserved RegisterPage1lock1FieldLock_blEnumType = 0x2

	// RegisterPage1lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage1lock1FieldLockblEnumInaccessible RegisterPage1lock1FieldLock_blEnumType = 0x3

	RegisterPage1lock1FieldLockblShift = 4
	RegisterPage1lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage1lock1Type) GetLockbl() RegisterPage1lock1FieldLock_blEnumType {
	return RegisterPage1lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage1lock1FieldLockblMask) >> RegisterPage1lock1FieldLockblShift)
}

const (
	RegisterPage1lock1FieldR1Shift = 8
	RegisterPage1lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage1lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage1lock1FieldR1Mask) >> RegisterPage1lock1FieldR1Shift)
}

const (
	RegisterPage1lock1FieldR2Shift = 16
	RegisterPage1lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage1lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage1lock1FieldR2Mask) >> RegisterPage1lock1FieldR2Shift)
}

// RegisterPage2lock0Type Lock configuration LSBs for page 2 (rows 0x80 through 0xbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage2lock0Type uint32

func (r *RegisterPage2lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage2lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage2lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage2lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage2lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage2lock0FieldKeywShift = 0
	RegisterPage2lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage2lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage2lock0FieldKeywMask) >> RegisterPage2lock0FieldKeywShift)
}

const (
	RegisterPage2lock0FieldKeyrShift = 3
	RegisterPage2lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage2lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage2lock0FieldKeyrMask) >> RegisterPage2lock0FieldKeyrShift)
}

type RegisterPage2lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage2lock0FieldNokeystateEnumRead_only    RegisterPage2lock0FieldNo_key_stateEnumType = false
	RegisterPage2lock0FieldNokeystateEnumInaccessible RegisterPage2lock0FieldNo_key_stateEnumType = true

	RegisterPage2lock0FieldNokeystateShift = 6
	RegisterPage2lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage2lock0Type) GetNokeystate() RegisterPage2lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage2lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage2lock0FieldR1Shift = 8
	RegisterPage2lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage2lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage2lock0FieldR1Mask) >> RegisterPage2lock0FieldR1Shift)
}

const (
	RegisterPage2lock0FieldR2Shift = 16
	RegisterPage2lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage2lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage2lock0FieldR2Mask) >> RegisterPage2lock0FieldR2Shift)
}

// RegisterPage2lock1Type Lock configuration MSBs for page 2 (rows 0x80 through 0xbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage2lock1Type uint32

func (r *RegisterPage2lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage2lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage2lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage2lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage2lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage2lock1FieldLock_sEnumType uint8

const (
	// RegisterPage2lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage2lock1FieldLocksEnumRead_write RegisterPage2lock1FieldLock_sEnumType = 0x0

	// RegisterPage2lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage2lock1FieldLocksEnumRead_only RegisterPage2lock1FieldLock_sEnumType = 0x1

	// RegisterPage2lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage2lock1FieldLocksEnumReserved RegisterPage2lock1FieldLock_sEnumType = 0x2

	// RegisterPage2lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage2lock1FieldLocksEnumInaccessible RegisterPage2lock1FieldLock_sEnumType = 0x3

	RegisterPage2lock1FieldLocksShift = 0
	RegisterPage2lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage2lock1Type) GetLocks() RegisterPage2lock1FieldLock_sEnumType {
	return RegisterPage2lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage2lock1FieldLocksMask) >> RegisterPage2lock1FieldLocksShift)
}

type RegisterPage2lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage2lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage2lock1FieldLocknsEnumRead_write RegisterPage2lock1FieldLock_nsEnumType = 0x0

	// RegisterPage2lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage2lock1FieldLocknsEnumRead_only RegisterPage2lock1FieldLock_nsEnumType = 0x1

	// RegisterPage2lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage2lock1FieldLocknsEnumReserved RegisterPage2lock1FieldLock_nsEnumType = 0x2

	// RegisterPage2lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage2lock1FieldLocknsEnumInaccessible RegisterPage2lock1FieldLock_nsEnumType = 0x3

	RegisterPage2lock1FieldLocknsShift = 2
	RegisterPage2lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage2lock1Type) GetLockns() RegisterPage2lock1FieldLock_nsEnumType {
	return RegisterPage2lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage2lock1FieldLocknsMask) >> RegisterPage2lock1FieldLocknsShift)
}

type RegisterPage2lock1FieldLock_blEnumType uint8

const (
	// RegisterPage2lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage2lock1FieldLockblEnumRead_write RegisterPage2lock1FieldLock_blEnumType = 0x0

	// RegisterPage2lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage2lock1FieldLockblEnumRead_only RegisterPage2lock1FieldLock_blEnumType = 0x1

	// RegisterPage2lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage2lock1FieldLockblEnumReserved RegisterPage2lock1FieldLock_blEnumType = 0x2

	// RegisterPage2lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage2lock1FieldLockblEnumInaccessible RegisterPage2lock1FieldLock_blEnumType = 0x3

	RegisterPage2lock1FieldLockblShift = 4
	RegisterPage2lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage2lock1Type) GetLockbl() RegisterPage2lock1FieldLock_blEnumType {
	return RegisterPage2lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage2lock1FieldLockblMask) >> RegisterPage2lock1FieldLockblShift)
}

const (
	RegisterPage2lock1FieldR1Shift = 8
	RegisterPage2lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage2lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage2lock1FieldR1Mask) >> RegisterPage2lock1FieldR1Shift)
}

const (
	RegisterPage2lock1FieldR2Shift = 16
	RegisterPage2lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage2lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage2lock1FieldR2Mask) >> RegisterPage2lock1FieldR2Shift)
}

// RegisterPage3lock0Type Lock configuration LSBs for page 3 (rows 0xc0 through 0xff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage3lock0Type uint32

func (r *RegisterPage3lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage3lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage3lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage3lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage3lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage3lock0FieldKeywShift = 0
	RegisterPage3lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage3lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage3lock0FieldKeywMask) >> RegisterPage3lock0FieldKeywShift)
}

const (
	RegisterPage3lock0FieldKeyrShift = 3
	RegisterPage3lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage3lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage3lock0FieldKeyrMask) >> RegisterPage3lock0FieldKeyrShift)
}

type RegisterPage3lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage3lock0FieldNokeystateEnumRead_only    RegisterPage3lock0FieldNo_key_stateEnumType = false
	RegisterPage3lock0FieldNokeystateEnumInaccessible RegisterPage3lock0FieldNo_key_stateEnumType = true

	RegisterPage3lock0FieldNokeystateShift = 6
	RegisterPage3lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage3lock0Type) GetNokeystate() RegisterPage3lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage3lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage3lock0FieldR1Shift = 8
	RegisterPage3lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage3lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage3lock0FieldR1Mask) >> RegisterPage3lock0FieldR1Shift)
}

const (
	RegisterPage3lock0FieldR2Shift = 16
	RegisterPage3lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage3lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage3lock0FieldR2Mask) >> RegisterPage3lock0FieldR2Shift)
}

// RegisterPage3lock1Type Lock configuration MSBs for page 3 (rows 0xc0 through 0xff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage3lock1Type uint32

func (r *RegisterPage3lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage3lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage3lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage3lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage3lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage3lock1FieldLock_sEnumType uint8

const (
	// RegisterPage3lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage3lock1FieldLocksEnumRead_write RegisterPage3lock1FieldLock_sEnumType = 0x0

	// RegisterPage3lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage3lock1FieldLocksEnumRead_only RegisterPage3lock1FieldLock_sEnumType = 0x1

	// RegisterPage3lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage3lock1FieldLocksEnumReserved RegisterPage3lock1FieldLock_sEnumType = 0x2

	// RegisterPage3lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage3lock1FieldLocksEnumInaccessible RegisterPage3lock1FieldLock_sEnumType = 0x3

	RegisterPage3lock1FieldLocksShift = 0
	RegisterPage3lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage3lock1Type) GetLocks() RegisterPage3lock1FieldLock_sEnumType {
	return RegisterPage3lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage3lock1FieldLocksMask) >> RegisterPage3lock1FieldLocksShift)
}

type RegisterPage3lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage3lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage3lock1FieldLocknsEnumRead_write RegisterPage3lock1FieldLock_nsEnumType = 0x0

	// RegisterPage3lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage3lock1FieldLocknsEnumRead_only RegisterPage3lock1FieldLock_nsEnumType = 0x1

	// RegisterPage3lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage3lock1FieldLocknsEnumReserved RegisterPage3lock1FieldLock_nsEnumType = 0x2

	// RegisterPage3lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage3lock1FieldLocknsEnumInaccessible RegisterPage3lock1FieldLock_nsEnumType = 0x3

	RegisterPage3lock1FieldLocknsShift = 2
	RegisterPage3lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage3lock1Type) GetLockns() RegisterPage3lock1FieldLock_nsEnumType {
	return RegisterPage3lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage3lock1FieldLocknsMask) >> RegisterPage3lock1FieldLocknsShift)
}

type RegisterPage3lock1FieldLock_blEnumType uint8

const (
	// RegisterPage3lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage3lock1FieldLockblEnumRead_write RegisterPage3lock1FieldLock_blEnumType = 0x0

	// RegisterPage3lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage3lock1FieldLockblEnumRead_only RegisterPage3lock1FieldLock_blEnumType = 0x1

	// RegisterPage3lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage3lock1FieldLockblEnumReserved RegisterPage3lock1FieldLock_blEnumType = 0x2

	// RegisterPage3lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage3lock1FieldLockblEnumInaccessible RegisterPage3lock1FieldLock_blEnumType = 0x3

	RegisterPage3lock1FieldLockblShift = 4
	RegisterPage3lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage3lock1Type) GetLockbl() RegisterPage3lock1FieldLock_blEnumType {
	return RegisterPage3lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage3lock1FieldLockblMask) >> RegisterPage3lock1FieldLockblShift)
}

const (
	RegisterPage3lock1FieldR1Shift = 8
	RegisterPage3lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage3lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage3lock1FieldR1Mask) >> RegisterPage3lock1FieldR1Shift)
}

const (
	RegisterPage3lock1FieldR2Shift = 16
	RegisterPage3lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage3lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage3lock1FieldR2Mask) >> RegisterPage3lock1FieldR2Shift)
}

// RegisterPage4lock0Type Lock configuration LSBs for page 4 (rows 0x100 through 0x13f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage4lock0Type uint32

func (r *RegisterPage4lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage4lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage4lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage4lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage4lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage4lock0FieldKeywShift = 0
	RegisterPage4lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage4lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage4lock0FieldKeywMask) >> RegisterPage4lock0FieldKeywShift)
}

const (
	RegisterPage4lock0FieldKeyrShift = 3
	RegisterPage4lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage4lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage4lock0FieldKeyrMask) >> RegisterPage4lock0FieldKeyrShift)
}

type RegisterPage4lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage4lock0FieldNokeystateEnumRead_only    RegisterPage4lock0FieldNo_key_stateEnumType = false
	RegisterPage4lock0FieldNokeystateEnumInaccessible RegisterPage4lock0FieldNo_key_stateEnumType = true

	RegisterPage4lock0FieldNokeystateShift = 6
	RegisterPage4lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage4lock0Type) GetNokeystate() RegisterPage4lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage4lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage4lock0FieldR1Shift = 8
	RegisterPage4lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage4lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage4lock0FieldR1Mask) >> RegisterPage4lock0FieldR1Shift)
}

const (
	RegisterPage4lock0FieldR2Shift = 16
	RegisterPage4lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage4lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage4lock0FieldR2Mask) >> RegisterPage4lock0FieldR2Shift)
}

// RegisterPage4lock1Type Lock configuration MSBs for page 4 (rows 0x100 through 0x13f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage4lock1Type uint32

func (r *RegisterPage4lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage4lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage4lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage4lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage4lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage4lock1FieldLock_sEnumType uint8

const (
	// RegisterPage4lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage4lock1FieldLocksEnumRead_write RegisterPage4lock1FieldLock_sEnumType = 0x0

	// RegisterPage4lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage4lock1FieldLocksEnumRead_only RegisterPage4lock1FieldLock_sEnumType = 0x1

	// RegisterPage4lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage4lock1FieldLocksEnumReserved RegisterPage4lock1FieldLock_sEnumType = 0x2

	// RegisterPage4lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage4lock1FieldLocksEnumInaccessible RegisterPage4lock1FieldLock_sEnumType = 0x3

	RegisterPage4lock1FieldLocksShift = 0
	RegisterPage4lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage4lock1Type) GetLocks() RegisterPage4lock1FieldLock_sEnumType {
	return RegisterPage4lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage4lock1FieldLocksMask) >> RegisterPage4lock1FieldLocksShift)
}

type RegisterPage4lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage4lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage4lock1FieldLocknsEnumRead_write RegisterPage4lock1FieldLock_nsEnumType = 0x0

	// RegisterPage4lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage4lock1FieldLocknsEnumRead_only RegisterPage4lock1FieldLock_nsEnumType = 0x1

	// RegisterPage4lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage4lock1FieldLocknsEnumReserved RegisterPage4lock1FieldLock_nsEnumType = 0x2

	// RegisterPage4lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage4lock1FieldLocknsEnumInaccessible RegisterPage4lock1FieldLock_nsEnumType = 0x3

	RegisterPage4lock1FieldLocknsShift = 2
	RegisterPage4lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage4lock1Type) GetLockns() RegisterPage4lock1FieldLock_nsEnumType {
	return RegisterPage4lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage4lock1FieldLocknsMask) >> RegisterPage4lock1FieldLocknsShift)
}

type RegisterPage4lock1FieldLock_blEnumType uint8

const (
	// RegisterPage4lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage4lock1FieldLockblEnumRead_write RegisterPage4lock1FieldLock_blEnumType = 0x0

	// RegisterPage4lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage4lock1FieldLockblEnumRead_only RegisterPage4lock1FieldLock_blEnumType = 0x1

	// RegisterPage4lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage4lock1FieldLockblEnumReserved RegisterPage4lock1FieldLock_blEnumType = 0x2

	// RegisterPage4lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage4lock1FieldLockblEnumInaccessible RegisterPage4lock1FieldLock_blEnumType = 0x3

	RegisterPage4lock1FieldLockblShift = 4
	RegisterPage4lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage4lock1Type) GetLockbl() RegisterPage4lock1FieldLock_blEnumType {
	return RegisterPage4lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage4lock1FieldLockblMask) >> RegisterPage4lock1FieldLockblShift)
}

const (
	RegisterPage4lock1FieldR1Shift = 8
	RegisterPage4lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage4lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage4lock1FieldR1Mask) >> RegisterPage4lock1FieldR1Shift)
}

const (
	RegisterPage4lock1FieldR2Shift = 16
	RegisterPage4lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage4lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage4lock1FieldR2Mask) >> RegisterPage4lock1FieldR2Shift)
}

// RegisterPage5lock0Type Lock configuration LSBs for page 5 (rows 0x140 through 0x17f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage5lock0Type uint32

func (r *RegisterPage5lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage5lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage5lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage5lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage5lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage5lock0FieldKeywShift = 0
	RegisterPage5lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage5lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage5lock0FieldKeywMask) >> RegisterPage5lock0FieldKeywShift)
}

const (
	RegisterPage5lock0FieldKeyrShift = 3
	RegisterPage5lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage5lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage5lock0FieldKeyrMask) >> RegisterPage5lock0FieldKeyrShift)
}

type RegisterPage5lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage5lock0FieldNokeystateEnumRead_only    RegisterPage5lock0FieldNo_key_stateEnumType = false
	RegisterPage5lock0FieldNokeystateEnumInaccessible RegisterPage5lock0FieldNo_key_stateEnumType = true

	RegisterPage5lock0FieldNokeystateShift = 6
	RegisterPage5lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage5lock0Type) GetNokeystate() RegisterPage5lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage5lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage5lock0FieldR1Shift = 8
	RegisterPage5lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage5lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage5lock0FieldR1Mask) >> RegisterPage5lock0FieldR1Shift)
}

const (
	RegisterPage5lock0FieldR2Shift = 16
	RegisterPage5lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage5lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage5lock0FieldR2Mask) >> RegisterPage5lock0FieldR2Shift)
}

// RegisterPage5lock1Type Lock configuration MSBs for page 5 (rows 0x140 through 0x17f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage5lock1Type uint32

func (r *RegisterPage5lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage5lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage5lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage5lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage5lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage5lock1FieldLock_sEnumType uint8

const (
	// RegisterPage5lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage5lock1FieldLocksEnumRead_write RegisterPage5lock1FieldLock_sEnumType = 0x0

	// RegisterPage5lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage5lock1FieldLocksEnumRead_only RegisterPage5lock1FieldLock_sEnumType = 0x1

	// RegisterPage5lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage5lock1FieldLocksEnumReserved RegisterPage5lock1FieldLock_sEnumType = 0x2

	// RegisterPage5lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage5lock1FieldLocksEnumInaccessible RegisterPage5lock1FieldLock_sEnumType = 0x3

	RegisterPage5lock1FieldLocksShift = 0
	RegisterPage5lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage5lock1Type) GetLocks() RegisterPage5lock1FieldLock_sEnumType {
	return RegisterPage5lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage5lock1FieldLocksMask) >> RegisterPage5lock1FieldLocksShift)
}

type RegisterPage5lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage5lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage5lock1FieldLocknsEnumRead_write RegisterPage5lock1FieldLock_nsEnumType = 0x0

	// RegisterPage5lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage5lock1FieldLocknsEnumRead_only RegisterPage5lock1FieldLock_nsEnumType = 0x1

	// RegisterPage5lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage5lock1FieldLocknsEnumReserved RegisterPage5lock1FieldLock_nsEnumType = 0x2

	// RegisterPage5lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage5lock1FieldLocknsEnumInaccessible RegisterPage5lock1FieldLock_nsEnumType = 0x3

	RegisterPage5lock1FieldLocknsShift = 2
	RegisterPage5lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage5lock1Type) GetLockns() RegisterPage5lock1FieldLock_nsEnumType {
	return RegisterPage5lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage5lock1FieldLocknsMask) >> RegisterPage5lock1FieldLocknsShift)
}

type RegisterPage5lock1FieldLock_blEnumType uint8

const (
	// RegisterPage5lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage5lock1FieldLockblEnumRead_write RegisterPage5lock1FieldLock_blEnumType = 0x0

	// RegisterPage5lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage5lock1FieldLockblEnumRead_only RegisterPage5lock1FieldLock_blEnumType = 0x1

	// RegisterPage5lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage5lock1FieldLockblEnumReserved RegisterPage5lock1FieldLock_blEnumType = 0x2

	// RegisterPage5lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage5lock1FieldLockblEnumInaccessible RegisterPage5lock1FieldLock_blEnumType = 0x3

	RegisterPage5lock1FieldLockblShift = 4
	RegisterPage5lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage5lock1Type) GetLockbl() RegisterPage5lock1FieldLock_blEnumType {
	return RegisterPage5lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage5lock1FieldLockblMask) >> RegisterPage5lock1FieldLockblShift)
}

const (
	RegisterPage5lock1FieldR1Shift = 8
	RegisterPage5lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage5lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage5lock1FieldR1Mask) >> RegisterPage5lock1FieldR1Shift)
}

const (
	RegisterPage5lock1FieldR2Shift = 16
	RegisterPage5lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage5lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage5lock1FieldR2Mask) >> RegisterPage5lock1FieldR2Shift)
}

// RegisterPage6lock0Type Lock configuration LSBs for page 6 (rows 0x180 through 0x1bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage6lock0Type uint32

func (r *RegisterPage6lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage6lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage6lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage6lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage6lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage6lock0FieldKeywShift = 0
	RegisterPage6lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage6lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage6lock0FieldKeywMask) >> RegisterPage6lock0FieldKeywShift)
}

const (
	RegisterPage6lock0FieldKeyrShift = 3
	RegisterPage6lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage6lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage6lock0FieldKeyrMask) >> RegisterPage6lock0FieldKeyrShift)
}

type RegisterPage6lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage6lock0FieldNokeystateEnumRead_only    RegisterPage6lock0FieldNo_key_stateEnumType = false
	RegisterPage6lock0FieldNokeystateEnumInaccessible RegisterPage6lock0FieldNo_key_stateEnumType = true

	RegisterPage6lock0FieldNokeystateShift = 6
	RegisterPage6lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage6lock0Type) GetNokeystate() RegisterPage6lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage6lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage6lock0FieldR1Shift = 8
	RegisterPage6lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage6lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage6lock0FieldR1Mask) >> RegisterPage6lock0FieldR1Shift)
}

const (
	RegisterPage6lock0FieldR2Shift = 16
	RegisterPage6lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage6lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage6lock0FieldR2Mask) >> RegisterPage6lock0FieldR2Shift)
}

// RegisterPage6lock1Type Lock configuration MSBs for page 6 (rows 0x180 through 0x1bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage6lock1Type uint32

func (r *RegisterPage6lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage6lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage6lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage6lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage6lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage6lock1FieldLock_sEnumType uint8

const (
	// RegisterPage6lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage6lock1FieldLocksEnumRead_write RegisterPage6lock1FieldLock_sEnumType = 0x0

	// RegisterPage6lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage6lock1FieldLocksEnumRead_only RegisterPage6lock1FieldLock_sEnumType = 0x1

	// RegisterPage6lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage6lock1FieldLocksEnumReserved RegisterPage6lock1FieldLock_sEnumType = 0x2

	// RegisterPage6lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage6lock1FieldLocksEnumInaccessible RegisterPage6lock1FieldLock_sEnumType = 0x3

	RegisterPage6lock1FieldLocksShift = 0
	RegisterPage6lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage6lock1Type) GetLocks() RegisterPage6lock1FieldLock_sEnumType {
	return RegisterPage6lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage6lock1FieldLocksMask) >> RegisterPage6lock1FieldLocksShift)
}

type RegisterPage6lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage6lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage6lock1FieldLocknsEnumRead_write RegisterPage6lock1FieldLock_nsEnumType = 0x0

	// RegisterPage6lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage6lock1FieldLocknsEnumRead_only RegisterPage6lock1FieldLock_nsEnumType = 0x1

	// RegisterPage6lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage6lock1FieldLocknsEnumReserved RegisterPage6lock1FieldLock_nsEnumType = 0x2

	// RegisterPage6lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage6lock1FieldLocknsEnumInaccessible RegisterPage6lock1FieldLock_nsEnumType = 0x3

	RegisterPage6lock1FieldLocknsShift = 2
	RegisterPage6lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage6lock1Type) GetLockns() RegisterPage6lock1FieldLock_nsEnumType {
	return RegisterPage6lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage6lock1FieldLocknsMask) >> RegisterPage6lock1FieldLocknsShift)
}

type RegisterPage6lock1FieldLock_blEnumType uint8

const (
	// RegisterPage6lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage6lock1FieldLockblEnumRead_write RegisterPage6lock1FieldLock_blEnumType = 0x0

	// RegisterPage6lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage6lock1FieldLockblEnumRead_only RegisterPage6lock1FieldLock_blEnumType = 0x1

	// RegisterPage6lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage6lock1FieldLockblEnumReserved RegisterPage6lock1FieldLock_blEnumType = 0x2

	// RegisterPage6lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage6lock1FieldLockblEnumInaccessible RegisterPage6lock1FieldLock_blEnumType = 0x3

	RegisterPage6lock1FieldLockblShift = 4
	RegisterPage6lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage6lock1Type) GetLockbl() RegisterPage6lock1FieldLock_blEnumType {
	return RegisterPage6lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage6lock1FieldLockblMask) >> RegisterPage6lock1FieldLockblShift)
}

const (
	RegisterPage6lock1FieldR1Shift = 8
	RegisterPage6lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage6lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage6lock1FieldR1Mask) >> RegisterPage6lock1FieldR1Shift)
}

const (
	RegisterPage6lock1FieldR2Shift = 16
	RegisterPage6lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage6lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage6lock1FieldR2Mask) >> RegisterPage6lock1FieldR2Shift)
}

// RegisterPage7lock0Type Lock configuration LSBs for page 7 (rows 0x1c0 through 0x1ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage7lock0Type uint32

func (r *RegisterPage7lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage7lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage7lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage7lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage7lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage7lock0FieldKeywShift = 0
	RegisterPage7lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage7lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage7lock0FieldKeywMask) >> RegisterPage7lock0FieldKeywShift)
}

const (
	RegisterPage7lock0FieldKeyrShift = 3
	RegisterPage7lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage7lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage7lock0FieldKeyrMask) >> RegisterPage7lock0FieldKeyrShift)
}

type RegisterPage7lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage7lock0FieldNokeystateEnumRead_only    RegisterPage7lock0FieldNo_key_stateEnumType = false
	RegisterPage7lock0FieldNokeystateEnumInaccessible RegisterPage7lock0FieldNo_key_stateEnumType = true

	RegisterPage7lock0FieldNokeystateShift = 6
	RegisterPage7lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage7lock0Type) GetNokeystate() RegisterPage7lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage7lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage7lock0FieldR1Shift = 8
	RegisterPage7lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage7lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage7lock0FieldR1Mask) >> RegisterPage7lock0FieldR1Shift)
}

const (
	RegisterPage7lock0FieldR2Shift = 16
	RegisterPage7lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage7lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage7lock0FieldR2Mask) >> RegisterPage7lock0FieldR2Shift)
}

// RegisterPage7lock1Type Lock configuration MSBs for page 7 (rows 0x1c0 through 0x1ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage7lock1Type uint32

func (r *RegisterPage7lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage7lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage7lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage7lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage7lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage7lock1FieldLock_sEnumType uint8

const (
	// RegisterPage7lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage7lock1FieldLocksEnumRead_write RegisterPage7lock1FieldLock_sEnumType = 0x0

	// RegisterPage7lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage7lock1FieldLocksEnumRead_only RegisterPage7lock1FieldLock_sEnumType = 0x1

	// RegisterPage7lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage7lock1FieldLocksEnumReserved RegisterPage7lock1FieldLock_sEnumType = 0x2

	// RegisterPage7lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage7lock1FieldLocksEnumInaccessible RegisterPage7lock1FieldLock_sEnumType = 0x3

	RegisterPage7lock1FieldLocksShift = 0
	RegisterPage7lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage7lock1Type) GetLocks() RegisterPage7lock1FieldLock_sEnumType {
	return RegisterPage7lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage7lock1FieldLocksMask) >> RegisterPage7lock1FieldLocksShift)
}

type RegisterPage7lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage7lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage7lock1FieldLocknsEnumRead_write RegisterPage7lock1FieldLock_nsEnumType = 0x0

	// RegisterPage7lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage7lock1FieldLocknsEnumRead_only RegisterPage7lock1FieldLock_nsEnumType = 0x1

	// RegisterPage7lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage7lock1FieldLocknsEnumReserved RegisterPage7lock1FieldLock_nsEnumType = 0x2

	// RegisterPage7lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage7lock1FieldLocknsEnumInaccessible RegisterPage7lock1FieldLock_nsEnumType = 0x3

	RegisterPage7lock1FieldLocknsShift = 2
	RegisterPage7lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage7lock1Type) GetLockns() RegisterPage7lock1FieldLock_nsEnumType {
	return RegisterPage7lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage7lock1FieldLocknsMask) >> RegisterPage7lock1FieldLocknsShift)
}

type RegisterPage7lock1FieldLock_blEnumType uint8

const (
	// RegisterPage7lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage7lock1FieldLockblEnumRead_write RegisterPage7lock1FieldLock_blEnumType = 0x0

	// RegisterPage7lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage7lock1FieldLockblEnumRead_only RegisterPage7lock1FieldLock_blEnumType = 0x1

	// RegisterPage7lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage7lock1FieldLockblEnumReserved RegisterPage7lock1FieldLock_blEnumType = 0x2

	// RegisterPage7lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage7lock1FieldLockblEnumInaccessible RegisterPage7lock1FieldLock_blEnumType = 0x3

	RegisterPage7lock1FieldLockblShift = 4
	RegisterPage7lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage7lock1Type) GetLockbl() RegisterPage7lock1FieldLock_blEnumType {
	return RegisterPage7lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage7lock1FieldLockblMask) >> RegisterPage7lock1FieldLockblShift)
}

const (
	RegisterPage7lock1FieldR1Shift = 8
	RegisterPage7lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage7lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage7lock1FieldR1Mask) >> RegisterPage7lock1FieldR1Shift)
}

const (
	RegisterPage7lock1FieldR2Shift = 16
	RegisterPage7lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage7lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage7lock1FieldR2Mask) >> RegisterPage7lock1FieldR2Shift)
}

// RegisterPage8lock0Type Lock configuration LSBs for page 8 (rows 0x200 through 0x23f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage8lock0Type uint32

func (r *RegisterPage8lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage8lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage8lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage8lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage8lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage8lock0FieldKeywShift = 0
	RegisterPage8lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage8lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage8lock0FieldKeywMask) >> RegisterPage8lock0FieldKeywShift)
}

const (
	RegisterPage8lock0FieldKeyrShift = 3
	RegisterPage8lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage8lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage8lock0FieldKeyrMask) >> RegisterPage8lock0FieldKeyrShift)
}

type RegisterPage8lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage8lock0FieldNokeystateEnumRead_only    RegisterPage8lock0FieldNo_key_stateEnumType = false
	RegisterPage8lock0FieldNokeystateEnumInaccessible RegisterPage8lock0FieldNo_key_stateEnumType = true

	RegisterPage8lock0FieldNokeystateShift = 6
	RegisterPage8lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage8lock0Type) GetNokeystate() RegisterPage8lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage8lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage8lock0FieldR1Shift = 8
	RegisterPage8lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage8lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage8lock0FieldR1Mask) >> RegisterPage8lock0FieldR1Shift)
}

const (
	RegisterPage8lock0FieldR2Shift = 16
	RegisterPage8lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage8lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage8lock0FieldR2Mask) >> RegisterPage8lock0FieldR2Shift)
}

// RegisterPage8lock1Type Lock configuration MSBs for page 8 (rows 0x200 through 0x23f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage8lock1Type uint32

func (r *RegisterPage8lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage8lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage8lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage8lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage8lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage8lock1FieldLock_sEnumType uint8

const (
	// RegisterPage8lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage8lock1FieldLocksEnumRead_write RegisterPage8lock1FieldLock_sEnumType = 0x0

	// RegisterPage8lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage8lock1FieldLocksEnumRead_only RegisterPage8lock1FieldLock_sEnumType = 0x1

	// RegisterPage8lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage8lock1FieldLocksEnumReserved RegisterPage8lock1FieldLock_sEnumType = 0x2

	// RegisterPage8lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage8lock1FieldLocksEnumInaccessible RegisterPage8lock1FieldLock_sEnumType = 0x3

	RegisterPage8lock1FieldLocksShift = 0
	RegisterPage8lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage8lock1Type) GetLocks() RegisterPage8lock1FieldLock_sEnumType {
	return RegisterPage8lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage8lock1FieldLocksMask) >> RegisterPage8lock1FieldLocksShift)
}

type RegisterPage8lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage8lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage8lock1FieldLocknsEnumRead_write RegisterPage8lock1FieldLock_nsEnumType = 0x0

	// RegisterPage8lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage8lock1FieldLocknsEnumRead_only RegisterPage8lock1FieldLock_nsEnumType = 0x1

	// RegisterPage8lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage8lock1FieldLocknsEnumReserved RegisterPage8lock1FieldLock_nsEnumType = 0x2

	// RegisterPage8lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage8lock1FieldLocknsEnumInaccessible RegisterPage8lock1FieldLock_nsEnumType = 0x3

	RegisterPage8lock1FieldLocknsShift = 2
	RegisterPage8lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage8lock1Type) GetLockns() RegisterPage8lock1FieldLock_nsEnumType {
	return RegisterPage8lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage8lock1FieldLocknsMask) >> RegisterPage8lock1FieldLocknsShift)
}

type RegisterPage8lock1FieldLock_blEnumType uint8

const (
	// RegisterPage8lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage8lock1FieldLockblEnumRead_write RegisterPage8lock1FieldLock_blEnumType = 0x0

	// RegisterPage8lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage8lock1FieldLockblEnumRead_only RegisterPage8lock1FieldLock_blEnumType = 0x1

	// RegisterPage8lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage8lock1FieldLockblEnumReserved RegisterPage8lock1FieldLock_blEnumType = 0x2

	// RegisterPage8lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage8lock1FieldLockblEnumInaccessible RegisterPage8lock1FieldLock_blEnumType = 0x3

	RegisterPage8lock1FieldLockblShift = 4
	RegisterPage8lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage8lock1Type) GetLockbl() RegisterPage8lock1FieldLock_blEnumType {
	return RegisterPage8lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage8lock1FieldLockblMask) >> RegisterPage8lock1FieldLockblShift)
}

const (
	RegisterPage8lock1FieldR1Shift = 8
	RegisterPage8lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage8lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage8lock1FieldR1Mask) >> RegisterPage8lock1FieldR1Shift)
}

const (
	RegisterPage8lock1FieldR2Shift = 16
	RegisterPage8lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage8lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage8lock1FieldR2Mask) >> RegisterPage8lock1FieldR2Shift)
}

// RegisterPage9lock0Type Lock configuration LSBs for page 9 (rows 0x240 through 0x27f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage9lock0Type uint32

func (r *RegisterPage9lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage9lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage9lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage9lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage9lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage9lock0FieldKeywShift = 0
	RegisterPage9lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage9lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage9lock0FieldKeywMask) >> RegisterPage9lock0FieldKeywShift)
}

const (
	RegisterPage9lock0FieldKeyrShift = 3
	RegisterPage9lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage9lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage9lock0FieldKeyrMask) >> RegisterPage9lock0FieldKeyrShift)
}

type RegisterPage9lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage9lock0FieldNokeystateEnumRead_only    RegisterPage9lock0FieldNo_key_stateEnumType = false
	RegisterPage9lock0FieldNokeystateEnumInaccessible RegisterPage9lock0FieldNo_key_stateEnumType = true

	RegisterPage9lock0FieldNokeystateShift = 6
	RegisterPage9lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage9lock0Type) GetNokeystate() RegisterPage9lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage9lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage9lock0FieldR1Shift = 8
	RegisterPage9lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage9lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage9lock0FieldR1Mask) >> RegisterPage9lock0FieldR1Shift)
}

const (
	RegisterPage9lock0FieldR2Shift = 16
	RegisterPage9lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage9lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage9lock0FieldR2Mask) >> RegisterPage9lock0FieldR2Shift)
}

// RegisterPage9lock1Type Lock configuration MSBs for page 9 (rows 0x240 through 0x27f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage9lock1Type uint32

func (r *RegisterPage9lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage9lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage9lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage9lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage9lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage9lock1FieldLock_sEnumType uint8

const (
	// RegisterPage9lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage9lock1FieldLocksEnumRead_write RegisterPage9lock1FieldLock_sEnumType = 0x0

	// RegisterPage9lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage9lock1FieldLocksEnumRead_only RegisterPage9lock1FieldLock_sEnumType = 0x1

	// RegisterPage9lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage9lock1FieldLocksEnumReserved RegisterPage9lock1FieldLock_sEnumType = 0x2

	// RegisterPage9lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage9lock1FieldLocksEnumInaccessible RegisterPage9lock1FieldLock_sEnumType = 0x3

	RegisterPage9lock1FieldLocksShift = 0
	RegisterPage9lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage9lock1Type) GetLocks() RegisterPage9lock1FieldLock_sEnumType {
	return RegisterPage9lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage9lock1FieldLocksMask) >> RegisterPage9lock1FieldLocksShift)
}

type RegisterPage9lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage9lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage9lock1FieldLocknsEnumRead_write RegisterPage9lock1FieldLock_nsEnumType = 0x0

	// RegisterPage9lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage9lock1FieldLocknsEnumRead_only RegisterPage9lock1FieldLock_nsEnumType = 0x1

	// RegisterPage9lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage9lock1FieldLocknsEnumReserved RegisterPage9lock1FieldLock_nsEnumType = 0x2

	// RegisterPage9lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage9lock1FieldLocknsEnumInaccessible RegisterPage9lock1FieldLock_nsEnumType = 0x3

	RegisterPage9lock1FieldLocknsShift = 2
	RegisterPage9lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage9lock1Type) GetLockns() RegisterPage9lock1FieldLock_nsEnumType {
	return RegisterPage9lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage9lock1FieldLocknsMask) >> RegisterPage9lock1FieldLocknsShift)
}

type RegisterPage9lock1FieldLock_blEnumType uint8

const (
	// RegisterPage9lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage9lock1FieldLockblEnumRead_write RegisterPage9lock1FieldLock_blEnumType = 0x0

	// RegisterPage9lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage9lock1FieldLockblEnumRead_only RegisterPage9lock1FieldLock_blEnumType = 0x1

	// RegisterPage9lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage9lock1FieldLockblEnumReserved RegisterPage9lock1FieldLock_blEnumType = 0x2

	// RegisterPage9lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage9lock1FieldLockblEnumInaccessible RegisterPage9lock1FieldLock_blEnumType = 0x3

	RegisterPage9lock1FieldLockblShift = 4
	RegisterPage9lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage9lock1Type) GetLockbl() RegisterPage9lock1FieldLock_blEnumType {
	return RegisterPage9lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage9lock1FieldLockblMask) >> RegisterPage9lock1FieldLockblShift)
}

const (
	RegisterPage9lock1FieldR1Shift = 8
	RegisterPage9lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage9lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage9lock1FieldR1Mask) >> RegisterPage9lock1FieldR1Shift)
}

const (
	RegisterPage9lock1FieldR2Shift = 16
	RegisterPage9lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage9lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage9lock1FieldR2Mask) >> RegisterPage9lock1FieldR2Shift)
}

// RegisterPage10lock0Type Lock configuration LSBs for page 10 (rows 0x280 through 0x2bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage10lock0Type uint32

func (r *RegisterPage10lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage10lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage10lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage10lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage10lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage10lock0FieldKeywShift = 0
	RegisterPage10lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage10lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage10lock0FieldKeywMask) >> RegisterPage10lock0FieldKeywShift)
}

const (
	RegisterPage10lock0FieldKeyrShift = 3
	RegisterPage10lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage10lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage10lock0FieldKeyrMask) >> RegisterPage10lock0FieldKeyrShift)
}

type RegisterPage10lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage10lock0FieldNokeystateEnumRead_only    RegisterPage10lock0FieldNo_key_stateEnumType = false
	RegisterPage10lock0FieldNokeystateEnumInaccessible RegisterPage10lock0FieldNo_key_stateEnumType = true

	RegisterPage10lock0FieldNokeystateShift = 6
	RegisterPage10lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage10lock0Type) GetNokeystate() RegisterPage10lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage10lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage10lock0FieldR1Shift = 8
	RegisterPage10lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage10lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage10lock0FieldR1Mask) >> RegisterPage10lock0FieldR1Shift)
}

const (
	RegisterPage10lock0FieldR2Shift = 16
	RegisterPage10lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage10lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage10lock0FieldR2Mask) >> RegisterPage10lock0FieldR2Shift)
}

// RegisterPage10lock1Type Lock configuration MSBs for page 10 (rows 0x280 through 0x2bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage10lock1Type uint32

func (r *RegisterPage10lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage10lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage10lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage10lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage10lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage10lock1FieldLock_sEnumType uint8

const (
	// RegisterPage10lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage10lock1FieldLocksEnumRead_write RegisterPage10lock1FieldLock_sEnumType = 0x0

	// RegisterPage10lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage10lock1FieldLocksEnumRead_only RegisterPage10lock1FieldLock_sEnumType = 0x1

	// RegisterPage10lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage10lock1FieldLocksEnumReserved RegisterPage10lock1FieldLock_sEnumType = 0x2

	// RegisterPage10lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage10lock1FieldLocksEnumInaccessible RegisterPage10lock1FieldLock_sEnumType = 0x3

	RegisterPage10lock1FieldLocksShift = 0
	RegisterPage10lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage10lock1Type) GetLocks() RegisterPage10lock1FieldLock_sEnumType {
	return RegisterPage10lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage10lock1FieldLocksMask) >> RegisterPage10lock1FieldLocksShift)
}

type RegisterPage10lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage10lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage10lock1FieldLocknsEnumRead_write RegisterPage10lock1FieldLock_nsEnumType = 0x0

	// RegisterPage10lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage10lock1FieldLocknsEnumRead_only RegisterPage10lock1FieldLock_nsEnumType = 0x1

	// RegisterPage10lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage10lock1FieldLocknsEnumReserved RegisterPage10lock1FieldLock_nsEnumType = 0x2

	// RegisterPage10lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage10lock1FieldLocknsEnumInaccessible RegisterPage10lock1FieldLock_nsEnumType = 0x3

	RegisterPage10lock1FieldLocknsShift = 2
	RegisterPage10lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage10lock1Type) GetLockns() RegisterPage10lock1FieldLock_nsEnumType {
	return RegisterPage10lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage10lock1FieldLocknsMask) >> RegisterPage10lock1FieldLocknsShift)
}

type RegisterPage10lock1FieldLock_blEnumType uint8

const (
	// RegisterPage10lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage10lock1FieldLockblEnumRead_write RegisterPage10lock1FieldLock_blEnumType = 0x0

	// RegisterPage10lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage10lock1FieldLockblEnumRead_only RegisterPage10lock1FieldLock_blEnumType = 0x1

	// RegisterPage10lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage10lock1FieldLockblEnumReserved RegisterPage10lock1FieldLock_blEnumType = 0x2

	// RegisterPage10lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage10lock1FieldLockblEnumInaccessible RegisterPage10lock1FieldLock_blEnumType = 0x3

	RegisterPage10lock1FieldLockblShift = 4
	RegisterPage10lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage10lock1Type) GetLockbl() RegisterPage10lock1FieldLock_blEnumType {
	return RegisterPage10lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage10lock1FieldLockblMask) >> RegisterPage10lock1FieldLockblShift)
}

const (
	RegisterPage10lock1FieldR1Shift = 8
	RegisterPage10lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage10lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage10lock1FieldR1Mask) >> RegisterPage10lock1FieldR1Shift)
}

const (
	RegisterPage10lock1FieldR2Shift = 16
	RegisterPage10lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage10lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage10lock1FieldR2Mask) >> RegisterPage10lock1FieldR2Shift)
}

// RegisterPage11lock0Type Lock configuration LSBs for page 11 (rows 0x2c0 through 0x2ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage11lock0Type uint32

func (r *RegisterPage11lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage11lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage11lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage11lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage11lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage11lock0FieldKeywShift = 0
	RegisterPage11lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage11lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage11lock0FieldKeywMask) >> RegisterPage11lock0FieldKeywShift)
}

const (
	RegisterPage11lock0FieldKeyrShift = 3
	RegisterPage11lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage11lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage11lock0FieldKeyrMask) >> RegisterPage11lock0FieldKeyrShift)
}

type RegisterPage11lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage11lock0FieldNokeystateEnumRead_only    RegisterPage11lock0FieldNo_key_stateEnumType = false
	RegisterPage11lock0FieldNokeystateEnumInaccessible RegisterPage11lock0FieldNo_key_stateEnumType = true

	RegisterPage11lock0FieldNokeystateShift = 6
	RegisterPage11lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage11lock0Type) GetNokeystate() RegisterPage11lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage11lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage11lock0FieldR1Shift = 8
	RegisterPage11lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage11lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage11lock0FieldR1Mask) >> RegisterPage11lock0FieldR1Shift)
}

const (
	RegisterPage11lock0FieldR2Shift = 16
	RegisterPage11lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage11lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage11lock0FieldR2Mask) >> RegisterPage11lock0FieldR2Shift)
}

// RegisterPage11lock1Type Lock configuration MSBs for page 11 (rows 0x2c0 through 0x2ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage11lock1Type uint32

func (r *RegisterPage11lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage11lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage11lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage11lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage11lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage11lock1FieldLock_sEnumType uint8

const (
	// RegisterPage11lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage11lock1FieldLocksEnumRead_write RegisterPage11lock1FieldLock_sEnumType = 0x0

	// RegisterPage11lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage11lock1FieldLocksEnumRead_only RegisterPage11lock1FieldLock_sEnumType = 0x1

	// RegisterPage11lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage11lock1FieldLocksEnumReserved RegisterPage11lock1FieldLock_sEnumType = 0x2

	// RegisterPage11lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage11lock1FieldLocksEnumInaccessible RegisterPage11lock1FieldLock_sEnumType = 0x3

	RegisterPage11lock1FieldLocksShift = 0
	RegisterPage11lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage11lock1Type) GetLocks() RegisterPage11lock1FieldLock_sEnumType {
	return RegisterPage11lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage11lock1FieldLocksMask) >> RegisterPage11lock1FieldLocksShift)
}

type RegisterPage11lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage11lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage11lock1FieldLocknsEnumRead_write RegisterPage11lock1FieldLock_nsEnumType = 0x0

	// RegisterPage11lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage11lock1FieldLocknsEnumRead_only RegisterPage11lock1FieldLock_nsEnumType = 0x1

	// RegisterPage11lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage11lock1FieldLocknsEnumReserved RegisterPage11lock1FieldLock_nsEnumType = 0x2

	// RegisterPage11lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage11lock1FieldLocknsEnumInaccessible RegisterPage11lock1FieldLock_nsEnumType = 0x3

	RegisterPage11lock1FieldLocknsShift = 2
	RegisterPage11lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage11lock1Type) GetLockns() RegisterPage11lock1FieldLock_nsEnumType {
	return RegisterPage11lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage11lock1FieldLocknsMask) >> RegisterPage11lock1FieldLocknsShift)
}

type RegisterPage11lock1FieldLock_blEnumType uint8

const (
	// RegisterPage11lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage11lock1FieldLockblEnumRead_write RegisterPage11lock1FieldLock_blEnumType = 0x0

	// RegisterPage11lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage11lock1FieldLockblEnumRead_only RegisterPage11lock1FieldLock_blEnumType = 0x1

	// RegisterPage11lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage11lock1FieldLockblEnumReserved RegisterPage11lock1FieldLock_blEnumType = 0x2

	// RegisterPage11lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage11lock1FieldLockblEnumInaccessible RegisterPage11lock1FieldLock_blEnumType = 0x3

	RegisterPage11lock1FieldLockblShift = 4
	RegisterPage11lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage11lock1Type) GetLockbl() RegisterPage11lock1FieldLock_blEnumType {
	return RegisterPage11lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage11lock1FieldLockblMask) >> RegisterPage11lock1FieldLockblShift)
}

const (
	RegisterPage11lock1FieldR1Shift = 8
	RegisterPage11lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage11lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage11lock1FieldR1Mask) >> RegisterPage11lock1FieldR1Shift)
}

const (
	RegisterPage11lock1FieldR2Shift = 16
	RegisterPage11lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage11lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage11lock1FieldR2Mask) >> RegisterPage11lock1FieldR2Shift)
}

// RegisterPage12lock0Type Lock configuration LSBs for page 12 (rows 0x300 through 0x33f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage12lock0Type uint32

func (r *RegisterPage12lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage12lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage12lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage12lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage12lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage12lock0FieldKeywShift = 0
	RegisterPage12lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage12lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage12lock0FieldKeywMask) >> RegisterPage12lock0FieldKeywShift)
}

const (
	RegisterPage12lock0FieldKeyrShift = 3
	RegisterPage12lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage12lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage12lock0FieldKeyrMask) >> RegisterPage12lock0FieldKeyrShift)
}

type RegisterPage12lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage12lock0FieldNokeystateEnumRead_only    RegisterPage12lock0FieldNo_key_stateEnumType = false
	RegisterPage12lock0FieldNokeystateEnumInaccessible RegisterPage12lock0FieldNo_key_stateEnumType = true

	RegisterPage12lock0FieldNokeystateShift = 6
	RegisterPage12lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage12lock0Type) GetNokeystate() RegisterPage12lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage12lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage12lock0FieldR1Shift = 8
	RegisterPage12lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage12lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage12lock0FieldR1Mask) >> RegisterPage12lock0FieldR1Shift)
}

const (
	RegisterPage12lock0FieldR2Shift = 16
	RegisterPage12lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage12lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage12lock0FieldR2Mask) >> RegisterPage12lock0FieldR2Shift)
}

// RegisterPage12lock1Type Lock configuration MSBs for page 12 (rows 0x300 through 0x33f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage12lock1Type uint32

func (r *RegisterPage12lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage12lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage12lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage12lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage12lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage12lock1FieldLock_sEnumType uint8

const (
	// RegisterPage12lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage12lock1FieldLocksEnumRead_write RegisterPage12lock1FieldLock_sEnumType = 0x0

	// RegisterPage12lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage12lock1FieldLocksEnumRead_only RegisterPage12lock1FieldLock_sEnumType = 0x1

	// RegisterPage12lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage12lock1FieldLocksEnumReserved RegisterPage12lock1FieldLock_sEnumType = 0x2

	// RegisterPage12lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage12lock1FieldLocksEnumInaccessible RegisterPage12lock1FieldLock_sEnumType = 0x3

	RegisterPage12lock1FieldLocksShift = 0
	RegisterPage12lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage12lock1Type) GetLocks() RegisterPage12lock1FieldLock_sEnumType {
	return RegisterPage12lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage12lock1FieldLocksMask) >> RegisterPage12lock1FieldLocksShift)
}

type RegisterPage12lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage12lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage12lock1FieldLocknsEnumRead_write RegisterPage12lock1FieldLock_nsEnumType = 0x0

	// RegisterPage12lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage12lock1FieldLocknsEnumRead_only RegisterPage12lock1FieldLock_nsEnumType = 0x1

	// RegisterPage12lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage12lock1FieldLocknsEnumReserved RegisterPage12lock1FieldLock_nsEnumType = 0x2

	// RegisterPage12lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage12lock1FieldLocknsEnumInaccessible RegisterPage12lock1FieldLock_nsEnumType = 0x3

	RegisterPage12lock1FieldLocknsShift = 2
	RegisterPage12lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage12lock1Type) GetLockns() RegisterPage12lock1FieldLock_nsEnumType {
	return RegisterPage12lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage12lock1FieldLocknsMask) >> RegisterPage12lock1FieldLocknsShift)
}

type RegisterPage12lock1FieldLock_blEnumType uint8

const (
	// RegisterPage12lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage12lock1FieldLockblEnumRead_write RegisterPage12lock1FieldLock_blEnumType = 0x0

	// RegisterPage12lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage12lock1FieldLockblEnumRead_only RegisterPage12lock1FieldLock_blEnumType = 0x1

	// RegisterPage12lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage12lock1FieldLockblEnumReserved RegisterPage12lock1FieldLock_blEnumType = 0x2

	// RegisterPage12lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage12lock1FieldLockblEnumInaccessible RegisterPage12lock1FieldLock_blEnumType = 0x3

	RegisterPage12lock1FieldLockblShift = 4
	RegisterPage12lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage12lock1Type) GetLockbl() RegisterPage12lock1FieldLock_blEnumType {
	return RegisterPage12lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage12lock1FieldLockblMask) >> RegisterPage12lock1FieldLockblShift)
}

const (
	RegisterPage12lock1FieldR1Shift = 8
	RegisterPage12lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage12lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage12lock1FieldR1Mask) >> RegisterPage12lock1FieldR1Shift)
}

const (
	RegisterPage12lock1FieldR2Shift = 16
	RegisterPage12lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage12lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage12lock1FieldR2Mask) >> RegisterPage12lock1FieldR2Shift)
}

// RegisterPage13lock0Type Lock configuration LSBs for page 13 (rows 0x340 through 0x37f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage13lock0Type uint32

func (r *RegisterPage13lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage13lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage13lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage13lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage13lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage13lock0FieldKeywShift = 0
	RegisterPage13lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage13lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage13lock0FieldKeywMask) >> RegisterPage13lock0FieldKeywShift)
}

const (
	RegisterPage13lock0FieldKeyrShift = 3
	RegisterPage13lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage13lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage13lock0FieldKeyrMask) >> RegisterPage13lock0FieldKeyrShift)
}

type RegisterPage13lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage13lock0FieldNokeystateEnumRead_only    RegisterPage13lock0FieldNo_key_stateEnumType = false
	RegisterPage13lock0FieldNokeystateEnumInaccessible RegisterPage13lock0FieldNo_key_stateEnumType = true

	RegisterPage13lock0FieldNokeystateShift = 6
	RegisterPage13lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage13lock0Type) GetNokeystate() RegisterPage13lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage13lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage13lock0FieldR1Shift = 8
	RegisterPage13lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage13lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage13lock0FieldR1Mask) >> RegisterPage13lock0FieldR1Shift)
}

const (
	RegisterPage13lock0FieldR2Shift = 16
	RegisterPage13lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage13lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage13lock0FieldR2Mask) >> RegisterPage13lock0FieldR2Shift)
}

// RegisterPage13lock1Type Lock configuration MSBs for page 13 (rows 0x340 through 0x37f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage13lock1Type uint32

func (r *RegisterPage13lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage13lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage13lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage13lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage13lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage13lock1FieldLock_sEnumType uint8

const (
	// RegisterPage13lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage13lock1FieldLocksEnumRead_write RegisterPage13lock1FieldLock_sEnumType = 0x0

	// RegisterPage13lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage13lock1FieldLocksEnumRead_only RegisterPage13lock1FieldLock_sEnumType = 0x1

	// RegisterPage13lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage13lock1FieldLocksEnumReserved RegisterPage13lock1FieldLock_sEnumType = 0x2

	// RegisterPage13lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage13lock1FieldLocksEnumInaccessible RegisterPage13lock1FieldLock_sEnumType = 0x3

	RegisterPage13lock1FieldLocksShift = 0
	RegisterPage13lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage13lock1Type) GetLocks() RegisterPage13lock1FieldLock_sEnumType {
	return RegisterPage13lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage13lock1FieldLocksMask) >> RegisterPage13lock1FieldLocksShift)
}

type RegisterPage13lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage13lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage13lock1FieldLocknsEnumRead_write RegisterPage13lock1FieldLock_nsEnumType = 0x0

	// RegisterPage13lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage13lock1FieldLocknsEnumRead_only RegisterPage13lock1FieldLock_nsEnumType = 0x1

	// RegisterPage13lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage13lock1FieldLocknsEnumReserved RegisterPage13lock1FieldLock_nsEnumType = 0x2

	// RegisterPage13lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage13lock1FieldLocknsEnumInaccessible RegisterPage13lock1FieldLock_nsEnumType = 0x3

	RegisterPage13lock1FieldLocknsShift = 2
	RegisterPage13lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage13lock1Type) GetLockns() RegisterPage13lock1FieldLock_nsEnumType {
	return RegisterPage13lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage13lock1FieldLocknsMask) >> RegisterPage13lock1FieldLocknsShift)
}

type RegisterPage13lock1FieldLock_blEnumType uint8

const (
	// RegisterPage13lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage13lock1FieldLockblEnumRead_write RegisterPage13lock1FieldLock_blEnumType = 0x0

	// RegisterPage13lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage13lock1FieldLockblEnumRead_only RegisterPage13lock1FieldLock_blEnumType = 0x1

	// RegisterPage13lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage13lock1FieldLockblEnumReserved RegisterPage13lock1FieldLock_blEnumType = 0x2

	// RegisterPage13lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage13lock1FieldLockblEnumInaccessible RegisterPage13lock1FieldLock_blEnumType = 0x3

	RegisterPage13lock1FieldLockblShift = 4
	RegisterPage13lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage13lock1Type) GetLockbl() RegisterPage13lock1FieldLock_blEnumType {
	return RegisterPage13lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage13lock1FieldLockblMask) >> RegisterPage13lock1FieldLockblShift)
}

const (
	RegisterPage13lock1FieldR1Shift = 8
	RegisterPage13lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage13lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage13lock1FieldR1Mask) >> RegisterPage13lock1FieldR1Shift)
}

const (
	RegisterPage13lock1FieldR2Shift = 16
	RegisterPage13lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage13lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage13lock1FieldR2Mask) >> RegisterPage13lock1FieldR2Shift)
}

// RegisterPage14lock0Type Lock configuration LSBs for page 14 (rows 0x380 through 0x3bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage14lock0Type uint32

func (r *RegisterPage14lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage14lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage14lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage14lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage14lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage14lock0FieldKeywShift = 0
	RegisterPage14lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage14lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage14lock0FieldKeywMask) >> RegisterPage14lock0FieldKeywShift)
}

const (
	RegisterPage14lock0FieldKeyrShift = 3
	RegisterPage14lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage14lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage14lock0FieldKeyrMask) >> RegisterPage14lock0FieldKeyrShift)
}

type RegisterPage14lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage14lock0FieldNokeystateEnumRead_only    RegisterPage14lock0FieldNo_key_stateEnumType = false
	RegisterPage14lock0FieldNokeystateEnumInaccessible RegisterPage14lock0FieldNo_key_stateEnumType = true

	RegisterPage14lock0FieldNokeystateShift = 6
	RegisterPage14lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage14lock0Type) GetNokeystate() RegisterPage14lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage14lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage14lock0FieldR1Shift = 8
	RegisterPage14lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage14lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage14lock0FieldR1Mask) >> RegisterPage14lock0FieldR1Shift)
}

const (
	RegisterPage14lock0FieldR2Shift = 16
	RegisterPage14lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage14lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage14lock0FieldR2Mask) >> RegisterPage14lock0FieldR2Shift)
}

// RegisterPage14lock1Type Lock configuration MSBs for page 14 (rows 0x380 through 0x3bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage14lock1Type uint32

func (r *RegisterPage14lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage14lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage14lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage14lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage14lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage14lock1FieldLock_sEnumType uint8

const (
	// RegisterPage14lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage14lock1FieldLocksEnumRead_write RegisterPage14lock1FieldLock_sEnumType = 0x0

	// RegisterPage14lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage14lock1FieldLocksEnumRead_only RegisterPage14lock1FieldLock_sEnumType = 0x1

	// RegisterPage14lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage14lock1FieldLocksEnumReserved RegisterPage14lock1FieldLock_sEnumType = 0x2

	// RegisterPage14lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage14lock1FieldLocksEnumInaccessible RegisterPage14lock1FieldLock_sEnumType = 0x3

	RegisterPage14lock1FieldLocksShift = 0
	RegisterPage14lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage14lock1Type) GetLocks() RegisterPage14lock1FieldLock_sEnumType {
	return RegisterPage14lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage14lock1FieldLocksMask) >> RegisterPage14lock1FieldLocksShift)
}

type RegisterPage14lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage14lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage14lock1FieldLocknsEnumRead_write RegisterPage14lock1FieldLock_nsEnumType = 0x0

	// RegisterPage14lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage14lock1FieldLocknsEnumRead_only RegisterPage14lock1FieldLock_nsEnumType = 0x1

	// RegisterPage14lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage14lock1FieldLocknsEnumReserved RegisterPage14lock1FieldLock_nsEnumType = 0x2

	// RegisterPage14lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage14lock1FieldLocknsEnumInaccessible RegisterPage14lock1FieldLock_nsEnumType = 0x3

	RegisterPage14lock1FieldLocknsShift = 2
	RegisterPage14lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage14lock1Type) GetLockns() RegisterPage14lock1FieldLock_nsEnumType {
	return RegisterPage14lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage14lock1FieldLocknsMask) >> RegisterPage14lock1FieldLocknsShift)
}

type RegisterPage14lock1FieldLock_blEnumType uint8

const (
	// RegisterPage14lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage14lock1FieldLockblEnumRead_write RegisterPage14lock1FieldLock_blEnumType = 0x0

	// RegisterPage14lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage14lock1FieldLockblEnumRead_only RegisterPage14lock1FieldLock_blEnumType = 0x1

	// RegisterPage14lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage14lock1FieldLockblEnumReserved RegisterPage14lock1FieldLock_blEnumType = 0x2

	// RegisterPage14lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage14lock1FieldLockblEnumInaccessible RegisterPage14lock1FieldLock_blEnumType = 0x3

	RegisterPage14lock1FieldLockblShift = 4
	RegisterPage14lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage14lock1Type) GetLockbl() RegisterPage14lock1FieldLock_blEnumType {
	return RegisterPage14lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage14lock1FieldLockblMask) >> RegisterPage14lock1FieldLockblShift)
}

const (
	RegisterPage14lock1FieldR1Shift = 8
	RegisterPage14lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage14lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage14lock1FieldR1Mask) >> RegisterPage14lock1FieldR1Shift)
}

const (
	RegisterPage14lock1FieldR2Shift = 16
	RegisterPage14lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage14lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage14lock1FieldR2Mask) >> RegisterPage14lock1FieldR2Shift)
}

// RegisterPage15lock0Type Lock configuration LSBs for page 15 (rows 0x3c0 through 0x3ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage15lock0Type uint32

func (r *RegisterPage15lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage15lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage15lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage15lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage15lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage15lock0FieldKeywShift = 0
	RegisterPage15lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage15lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage15lock0FieldKeywMask) >> RegisterPage15lock0FieldKeywShift)
}

const (
	RegisterPage15lock0FieldKeyrShift = 3
	RegisterPage15lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage15lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage15lock0FieldKeyrMask) >> RegisterPage15lock0FieldKeyrShift)
}

type RegisterPage15lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage15lock0FieldNokeystateEnumRead_only    RegisterPage15lock0FieldNo_key_stateEnumType = false
	RegisterPage15lock0FieldNokeystateEnumInaccessible RegisterPage15lock0FieldNo_key_stateEnumType = true

	RegisterPage15lock0FieldNokeystateShift = 6
	RegisterPage15lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage15lock0Type) GetNokeystate() RegisterPage15lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage15lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage15lock0FieldR1Shift = 8
	RegisterPage15lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage15lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage15lock0FieldR1Mask) >> RegisterPage15lock0FieldR1Shift)
}

const (
	RegisterPage15lock0FieldR2Shift = 16
	RegisterPage15lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage15lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage15lock0FieldR2Mask) >> RegisterPage15lock0FieldR2Shift)
}

// RegisterPage15lock1Type Lock configuration MSBs for page 15 (rows 0x3c0 through 0x3ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage15lock1Type uint32

func (r *RegisterPage15lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage15lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage15lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage15lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage15lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage15lock1FieldLock_sEnumType uint8

const (
	// RegisterPage15lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage15lock1FieldLocksEnumRead_write RegisterPage15lock1FieldLock_sEnumType = 0x0

	// RegisterPage15lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage15lock1FieldLocksEnumRead_only RegisterPage15lock1FieldLock_sEnumType = 0x1

	// RegisterPage15lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage15lock1FieldLocksEnumReserved RegisterPage15lock1FieldLock_sEnumType = 0x2

	// RegisterPage15lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage15lock1FieldLocksEnumInaccessible RegisterPage15lock1FieldLock_sEnumType = 0x3

	RegisterPage15lock1FieldLocksShift = 0
	RegisterPage15lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage15lock1Type) GetLocks() RegisterPage15lock1FieldLock_sEnumType {
	return RegisterPage15lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage15lock1FieldLocksMask) >> RegisterPage15lock1FieldLocksShift)
}

type RegisterPage15lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage15lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage15lock1FieldLocknsEnumRead_write RegisterPage15lock1FieldLock_nsEnumType = 0x0

	// RegisterPage15lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage15lock1FieldLocknsEnumRead_only RegisterPage15lock1FieldLock_nsEnumType = 0x1

	// RegisterPage15lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage15lock1FieldLocknsEnumReserved RegisterPage15lock1FieldLock_nsEnumType = 0x2

	// RegisterPage15lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage15lock1FieldLocknsEnumInaccessible RegisterPage15lock1FieldLock_nsEnumType = 0x3

	RegisterPage15lock1FieldLocknsShift = 2
	RegisterPage15lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage15lock1Type) GetLockns() RegisterPage15lock1FieldLock_nsEnumType {
	return RegisterPage15lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage15lock1FieldLocknsMask) >> RegisterPage15lock1FieldLocknsShift)
}

type RegisterPage15lock1FieldLock_blEnumType uint8

const (
	// RegisterPage15lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage15lock1FieldLockblEnumRead_write RegisterPage15lock1FieldLock_blEnumType = 0x0

	// RegisterPage15lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage15lock1FieldLockblEnumRead_only RegisterPage15lock1FieldLock_blEnumType = 0x1

	// RegisterPage15lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage15lock1FieldLockblEnumReserved RegisterPage15lock1FieldLock_blEnumType = 0x2

	// RegisterPage15lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage15lock1FieldLockblEnumInaccessible RegisterPage15lock1FieldLock_blEnumType = 0x3

	RegisterPage15lock1FieldLockblShift = 4
	RegisterPage15lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage15lock1Type) GetLockbl() RegisterPage15lock1FieldLock_blEnumType {
	return RegisterPage15lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage15lock1FieldLockblMask) >> RegisterPage15lock1FieldLockblShift)
}

const (
	RegisterPage15lock1FieldR1Shift = 8
	RegisterPage15lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage15lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage15lock1FieldR1Mask) >> RegisterPage15lock1FieldR1Shift)
}

const (
	RegisterPage15lock1FieldR2Shift = 16
	RegisterPage15lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage15lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage15lock1FieldR2Mask) >> RegisterPage15lock1FieldR2Shift)
}

// RegisterPage16lock0Type Lock configuration LSBs for page 16 (rows 0x400 through 0x43f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage16lock0Type uint32

func (r *RegisterPage16lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage16lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage16lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage16lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage16lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage16lock0FieldKeywShift = 0
	RegisterPage16lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage16lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage16lock0FieldKeywMask) >> RegisterPage16lock0FieldKeywShift)
}

const (
	RegisterPage16lock0FieldKeyrShift = 3
	RegisterPage16lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage16lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage16lock0FieldKeyrMask) >> RegisterPage16lock0FieldKeyrShift)
}

type RegisterPage16lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage16lock0FieldNokeystateEnumRead_only    RegisterPage16lock0FieldNo_key_stateEnumType = false
	RegisterPage16lock0FieldNokeystateEnumInaccessible RegisterPage16lock0FieldNo_key_stateEnumType = true

	RegisterPage16lock0FieldNokeystateShift = 6
	RegisterPage16lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage16lock0Type) GetNokeystate() RegisterPage16lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage16lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage16lock0FieldR1Shift = 8
	RegisterPage16lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage16lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage16lock0FieldR1Mask) >> RegisterPage16lock0FieldR1Shift)
}

const (
	RegisterPage16lock0FieldR2Shift = 16
	RegisterPage16lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage16lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage16lock0FieldR2Mask) >> RegisterPage16lock0FieldR2Shift)
}

// RegisterPage16lock1Type Lock configuration MSBs for page 16 (rows 0x400 through 0x43f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage16lock1Type uint32

func (r *RegisterPage16lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage16lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage16lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage16lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage16lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage16lock1FieldLock_sEnumType uint8

const (
	// RegisterPage16lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage16lock1FieldLocksEnumRead_write RegisterPage16lock1FieldLock_sEnumType = 0x0

	// RegisterPage16lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage16lock1FieldLocksEnumRead_only RegisterPage16lock1FieldLock_sEnumType = 0x1

	// RegisterPage16lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage16lock1FieldLocksEnumReserved RegisterPage16lock1FieldLock_sEnumType = 0x2

	// RegisterPage16lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage16lock1FieldLocksEnumInaccessible RegisterPage16lock1FieldLock_sEnumType = 0x3

	RegisterPage16lock1FieldLocksShift = 0
	RegisterPage16lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage16lock1Type) GetLocks() RegisterPage16lock1FieldLock_sEnumType {
	return RegisterPage16lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage16lock1FieldLocksMask) >> RegisterPage16lock1FieldLocksShift)
}

type RegisterPage16lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage16lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage16lock1FieldLocknsEnumRead_write RegisterPage16lock1FieldLock_nsEnumType = 0x0

	// RegisterPage16lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage16lock1FieldLocknsEnumRead_only RegisterPage16lock1FieldLock_nsEnumType = 0x1

	// RegisterPage16lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage16lock1FieldLocknsEnumReserved RegisterPage16lock1FieldLock_nsEnumType = 0x2

	// RegisterPage16lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage16lock1FieldLocknsEnumInaccessible RegisterPage16lock1FieldLock_nsEnumType = 0x3

	RegisterPage16lock1FieldLocknsShift = 2
	RegisterPage16lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage16lock1Type) GetLockns() RegisterPage16lock1FieldLock_nsEnumType {
	return RegisterPage16lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage16lock1FieldLocknsMask) >> RegisterPage16lock1FieldLocknsShift)
}

type RegisterPage16lock1FieldLock_blEnumType uint8

const (
	// RegisterPage16lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage16lock1FieldLockblEnumRead_write RegisterPage16lock1FieldLock_blEnumType = 0x0

	// RegisterPage16lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage16lock1FieldLockblEnumRead_only RegisterPage16lock1FieldLock_blEnumType = 0x1

	// RegisterPage16lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage16lock1FieldLockblEnumReserved RegisterPage16lock1FieldLock_blEnumType = 0x2

	// RegisterPage16lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage16lock1FieldLockblEnumInaccessible RegisterPage16lock1FieldLock_blEnumType = 0x3

	RegisterPage16lock1FieldLockblShift = 4
	RegisterPage16lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage16lock1Type) GetLockbl() RegisterPage16lock1FieldLock_blEnumType {
	return RegisterPage16lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage16lock1FieldLockblMask) >> RegisterPage16lock1FieldLockblShift)
}

const (
	RegisterPage16lock1FieldR1Shift = 8
	RegisterPage16lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage16lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage16lock1FieldR1Mask) >> RegisterPage16lock1FieldR1Shift)
}

const (
	RegisterPage16lock1FieldR2Shift = 16
	RegisterPage16lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage16lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage16lock1FieldR2Mask) >> RegisterPage16lock1FieldR2Shift)
}

// RegisterPage17lock0Type Lock configuration LSBs for page 17 (rows 0x440 through 0x47f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage17lock0Type uint32

func (r *RegisterPage17lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage17lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage17lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage17lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage17lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage17lock0FieldKeywShift = 0
	RegisterPage17lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage17lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage17lock0FieldKeywMask) >> RegisterPage17lock0FieldKeywShift)
}

const (
	RegisterPage17lock0FieldKeyrShift = 3
	RegisterPage17lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage17lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage17lock0FieldKeyrMask) >> RegisterPage17lock0FieldKeyrShift)
}

type RegisterPage17lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage17lock0FieldNokeystateEnumRead_only    RegisterPage17lock0FieldNo_key_stateEnumType = false
	RegisterPage17lock0FieldNokeystateEnumInaccessible RegisterPage17lock0FieldNo_key_stateEnumType = true

	RegisterPage17lock0FieldNokeystateShift = 6
	RegisterPage17lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage17lock0Type) GetNokeystate() RegisterPage17lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage17lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage17lock0FieldR1Shift = 8
	RegisterPage17lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage17lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage17lock0FieldR1Mask) >> RegisterPage17lock0FieldR1Shift)
}

const (
	RegisterPage17lock0FieldR2Shift = 16
	RegisterPage17lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage17lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage17lock0FieldR2Mask) >> RegisterPage17lock0FieldR2Shift)
}

// RegisterPage17lock1Type Lock configuration MSBs for page 17 (rows 0x440 through 0x47f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage17lock1Type uint32

func (r *RegisterPage17lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage17lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage17lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage17lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage17lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage17lock1FieldLock_sEnumType uint8

const (
	// RegisterPage17lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage17lock1FieldLocksEnumRead_write RegisterPage17lock1FieldLock_sEnumType = 0x0

	// RegisterPage17lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage17lock1FieldLocksEnumRead_only RegisterPage17lock1FieldLock_sEnumType = 0x1

	// RegisterPage17lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage17lock1FieldLocksEnumReserved RegisterPage17lock1FieldLock_sEnumType = 0x2

	// RegisterPage17lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage17lock1FieldLocksEnumInaccessible RegisterPage17lock1FieldLock_sEnumType = 0x3

	RegisterPage17lock1FieldLocksShift = 0
	RegisterPage17lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage17lock1Type) GetLocks() RegisterPage17lock1FieldLock_sEnumType {
	return RegisterPage17lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage17lock1FieldLocksMask) >> RegisterPage17lock1FieldLocksShift)
}

type RegisterPage17lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage17lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage17lock1FieldLocknsEnumRead_write RegisterPage17lock1FieldLock_nsEnumType = 0x0

	// RegisterPage17lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage17lock1FieldLocknsEnumRead_only RegisterPage17lock1FieldLock_nsEnumType = 0x1

	// RegisterPage17lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage17lock1FieldLocknsEnumReserved RegisterPage17lock1FieldLock_nsEnumType = 0x2

	// RegisterPage17lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage17lock1FieldLocknsEnumInaccessible RegisterPage17lock1FieldLock_nsEnumType = 0x3

	RegisterPage17lock1FieldLocknsShift = 2
	RegisterPage17lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage17lock1Type) GetLockns() RegisterPage17lock1FieldLock_nsEnumType {
	return RegisterPage17lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage17lock1FieldLocknsMask) >> RegisterPage17lock1FieldLocknsShift)
}

type RegisterPage17lock1FieldLock_blEnumType uint8

const (
	// RegisterPage17lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage17lock1FieldLockblEnumRead_write RegisterPage17lock1FieldLock_blEnumType = 0x0

	// RegisterPage17lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage17lock1FieldLockblEnumRead_only RegisterPage17lock1FieldLock_blEnumType = 0x1

	// RegisterPage17lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage17lock1FieldLockblEnumReserved RegisterPage17lock1FieldLock_blEnumType = 0x2

	// RegisterPage17lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage17lock1FieldLockblEnumInaccessible RegisterPage17lock1FieldLock_blEnumType = 0x3

	RegisterPage17lock1FieldLockblShift = 4
	RegisterPage17lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage17lock1Type) GetLockbl() RegisterPage17lock1FieldLock_blEnumType {
	return RegisterPage17lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage17lock1FieldLockblMask) >> RegisterPage17lock1FieldLockblShift)
}

const (
	RegisterPage17lock1FieldR1Shift = 8
	RegisterPage17lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage17lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage17lock1FieldR1Mask) >> RegisterPage17lock1FieldR1Shift)
}

const (
	RegisterPage17lock1FieldR2Shift = 16
	RegisterPage17lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage17lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage17lock1FieldR2Mask) >> RegisterPage17lock1FieldR2Shift)
}

// RegisterPage18lock0Type Lock configuration LSBs for page 18 (rows 0x480 through 0x4bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage18lock0Type uint32

func (r *RegisterPage18lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage18lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage18lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage18lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage18lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage18lock0FieldKeywShift = 0
	RegisterPage18lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage18lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage18lock0FieldKeywMask) >> RegisterPage18lock0FieldKeywShift)
}

const (
	RegisterPage18lock0FieldKeyrShift = 3
	RegisterPage18lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage18lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage18lock0FieldKeyrMask) >> RegisterPage18lock0FieldKeyrShift)
}

type RegisterPage18lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage18lock0FieldNokeystateEnumRead_only    RegisterPage18lock0FieldNo_key_stateEnumType = false
	RegisterPage18lock0FieldNokeystateEnumInaccessible RegisterPage18lock0FieldNo_key_stateEnumType = true

	RegisterPage18lock0FieldNokeystateShift = 6
	RegisterPage18lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage18lock0Type) GetNokeystate() RegisterPage18lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage18lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage18lock0FieldR1Shift = 8
	RegisterPage18lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage18lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage18lock0FieldR1Mask) >> RegisterPage18lock0FieldR1Shift)
}

const (
	RegisterPage18lock0FieldR2Shift = 16
	RegisterPage18lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage18lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage18lock0FieldR2Mask) >> RegisterPage18lock0FieldR2Shift)
}

// RegisterPage18lock1Type Lock configuration MSBs for page 18 (rows 0x480 through 0x4bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage18lock1Type uint32

func (r *RegisterPage18lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage18lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage18lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage18lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage18lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage18lock1FieldLock_sEnumType uint8

const (
	// RegisterPage18lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage18lock1FieldLocksEnumRead_write RegisterPage18lock1FieldLock_sEnumType = 0x0

	// RegisterPage18lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage18lock1FieldLocksEnumRead_only RegisterPage18lock1FieldLock_sEnumType = 0x1

	// RegisterPage18lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage18lock1FieldLocksEnumReserved RegisterPage18lock1FieldLock_sEnumType = 0x2

	// RegisterPage18lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage18lock1FieldLocksEnumInaccessible RegisterPage18lock1FieldLock_sEnumType = 0x3

	RegisterPage18lock1FieldLocksShift = 0
	RegisterPage18lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage18lock1Type) GetLocks() RegisterPage18lock1FieldLock_sEnumType {
	return RegisterPage18lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage18lock1FieldLocksMask) >> RegisterPage18lock1FieldLocksShift)
}

type RegisterPage18lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage18lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage18lock1FieldLocknsEnumRead_write RegisterPage18lock1FieldLock_nsEnumType = 0x0

	// RegisterPage18lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage18lock1FieldLocknsEnumRead_only RegisterPage18lock1FieldLock_nsEnumType = 0x1

	// RegisterPage18lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage18lock1FieldLocknsEnumReserved RegisterPage18lock1FieldLock_nsEnumType = 0x2

	// RegisterPage18lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage18lock1FieldLocknsEnumInaccessible RegisterPage18lock1FieldLock_nsEnumType = 0x3

	RegisterPage18lock1FieldLocknsShift = 2
	RegisterPage18lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage18lock1Type) GetLockns() RegisterPage18lock1FieldLock_nsEnumType {
	return RegisterPage18lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage18lock1FieldLocknsMask) >> RegisterPage18lock1FieldLocknsShift)
}

type RegisterPage18lock1FieldLock_blEnumType uint8

const (
	// RegisterPage18lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage18lock1FieldLockblEnumRead_write RegisterPage18lock1FieldLock_blEnumType = 0x0

	// RegisterPage18lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage18lock1FieldLockblEnumRead_only RegisterPage18lock1FieldLock_blEnumType = 0x1

	// RegisterPage18lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage18lock1FieldLockblEnumReserved RegisterPage18lock1FieldLock_blEnumType = 0x2

	// RegisterPage18lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage18lock1FieldLockblEnumInaccessible RegisterPage18lock1FieldLock_blEnumType = 0x3

	RegisterPage18lock1FieldLockblShift = 4
	RegisterPage18lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage18lock1Type) GetLockbl() RegisterPage18lock1FieldLock_blEnumType {
	return RegisterPage18lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage18lock1FieldLockblMask) >> RegisterPage18lock1FieldLockblShift)
}

const (
	RegisterPage18lock1FieldR1Shift = 8
	RegisterPage18lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage18lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage18lock1FieldR1Mask) >> RegisterPage18lock1FieldR1Shift)
}

const (
	RegisterPage18lock1FieldR2Shift = 16
	RegisterPage18lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage18lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage18lock1FieldR2Mask) >> RegisterPage18lock1FieldR2Shift)
}

// RegisterPage19lock0Type Lock configuration LSBs for page 19 (rows 0x4c0 through 0x4ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage19lock0Type uint32

func (r *RegisterPage19lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage19lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage19lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage19lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage19lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage19lock0FieldKeywShift = 0
	RegisterPage19lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage19lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage19lock0FieldKeywMask) >> RegisterPage19lock0FieldKeywShift)
}

const (
	RegisterPage19lock0FieldKeyrShift = 3
	RegisterPage19lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage19lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage19lock0FieldKeyrMask) >> RegisterPage19lock0FieldKeyrShift)
}

type RegisterPage19lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage19lock0FieldNokeystateEnumRead_only    RegisterPage19lock0FieldNo_key_stateEnumType = false
	RegisterPage19lock0FieldNokeystateEnumInaccessible RegisterPage19lock0FieldNo_key_stateEnumType = true

	RegisterPage19lock0FieldNokeystateShift = 6
	RegisterPage19lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage19lock0Type) GetNokeystate() RegisterPage19lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage19lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage19lock0FieldR1Shift = 8
	RegisterPage19lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage19lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage19lock0FieldR1Mask) >> RegisterPage19lock0FieldR1Shift)
}

const (
	RegisterPage19lock0FieldR2Shift = 16
	RegisterPage19lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage19lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage19lock0FieldR2Mask) >> RegisterPage19lock0FieldR2Shift)
}

// RegisterPage19lock1Type Lock configuration MSBs for page 19 (rows 0x4c0 through 0x4ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage19lock1Type uint32

func (r *RegisterPage19lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage19lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage19lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage19lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage19lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage19lock1FieldLock_sEnumType uint8

const (
	// RegisterPage19lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage19lock1FieldLocksEnumRead_write RegisterPage19lock1FieldLock_sEnumType = 0x0

	// RegisterPage19lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage19lock1FieldLocksEnumRead_only RegisterPage19lock1FieldLock_sEnumType = 0x1

	// RegisterPage19lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage19lock1FieldLocksEnumReserved RegisterPage19lock1FieldLock_sEnumType = 0x2

	// RegisterPage19lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage19lock1FieldLocksEnumInaccessible RegisterPage19lock1FieldLock_sEnumType = 0x3

	RegisterPage19lock1FieldLocksShift = 0
	RegisterPage19lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage19lock1Type) GetLocks() RegisterPage19lock1FieldLock_sEnumType {
	return RegisterPage19lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage19lock1FieldLocksMask) >> RegisterPage19lock1FieldLocksShift)
}

type RegisterPage19lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage19lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage19lock1FieldLocknsEnumRead_write RegisterPage19lock1FieldLock_nsEnumType = 0x0

	// RegisterPage19lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage19lock1FieldLocknsEnumRead_only RegisterPage19lock1FieldLock_nsEnumType = 0x1

	// RegisterPage19lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage19lock1FieldLocknsEnumReserved RegisterPage19lock1FieldLock_nsEnumType = 0x2

	// RegisterPage19lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage19lock1FieldLocknsEnumInaccessible RegisterPage19lock1FieldLock_nsEnumType = 0x3

	RegisterPage19lock1FieldLocknsShift = 2
	RegisterPage19lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage19lock1Type) GetLockns() RegisterPage19lock1FieldLock_nsEnumType {
	return RegisterPage19lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage19lock1FieldLocknsMask) >> RegisterPage19lock1FieldLocknsShift)
}

type RegisterPage19lock1FieldLock_blEnumType uint8

const (
	// RegisterPage19lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage19lock1FieldLockblEnumRead_write RegisterPage19lock1FieldLock_blEnumType = 0x0

	// RegisterPage19lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage19lock1FieldLockblEnumRead_only RegisterPage19lock1FieldLock_blEnumType = 0x1

	// RegisterPage19lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage19lock1FieldLockblEnumReserved RegisterPage19lock1FieldLock_blEnumType = 0x2

	// RegisterPage19lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage19lock1FieldLockblEnumInaccessible RegisterPage19lock1FieldLock_blEnumType = 0x3

	RegisterPage19lock1FieldLockblShift = 4
	RegisterPage19lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage19lock1Type) GetLockbl() RegisterPage19lock1FieldLock_blEnumType {
	return RegisterPage19lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage19lock1FieldLockblMask) >> RegisterPage19lock1FieldLockblShift)
}

const (
	RegisterPage19lock1FieldR1Shift = 8
	RegisterPage19lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage19lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage19lock1FieldR1Mask) >> RegisterPage19lock1FieldR1Shift)
}

const (
	RegisterPage19lock1FieldR2Shift = 16
	RegisterPage19lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage19lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage19lock1FieldR2Mask) >> RegisterPage19lock1FieldR2Shift)
}

// RegisterPage20lock0Type Lock configuration LSBs for page 20 (rows 0x500 through 0x53f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage20lock0Type uint32

func (r *RegisterPage20lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage20lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage20lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage20lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage20lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage20lock0FieldKeywShift = 0
	RegisterPage20lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage20lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage20lock0FieldKeywMask) >> RegisterPage20lock0FieldKeywShift)
}

const (
	RegisterPage20lock0FieldKeyrShift = 3
	RegisterPage20lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage20lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage20lock0FieldKeyrMask) >> RegisterPage20lock0FieldKeyrShift)
}

type RegisterPage20lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage20lock0FieldNokeystateEnumRead_only    RegisterPage20lock0FieldNo_key_stateEnumType = false
	RegisterPage20lock0FieldNokeystateEnumInaccessible RegisterPage20lock0FieldNo_key_stateEnumType = true

	RegisterPage20lock0FieldNokeystateShift = 6
	RegisterPage20lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage20lock0Type) GetNokeystate() RegisterPage20lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage20lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage20lock0FieldR1Shift = 8
	RegisterPage20lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage20lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage20lock0FieldR1Mask) >> RegisterPage20lock0FieldR1Shift)
}

const (
	RegisterPage20lock0FieldR2Shift = 16
	RegisterPage20lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage20lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage20lock0FieldR2Mask) >> RegisterPage20lock0FieldR2Shift)
}

// RegisterPage20lock1Type Lock configuration MSBs for page 20 (rows 0x500 through 0x53f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage20lock1Type uint32

func (r *RegisterPage20lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage20lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage20lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage20lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage20lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage20lock1FieldLock_sEnumType uint8

const (
	// RegisterPage20lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage20lock1FieldLocksEnumRead_write RegisterPage20lock1FieldLock_sEnumType = 0x0

	// RegisterPage20lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage20lock1FieldLocksEnumRead_only RegisterPage20lock1FieldLock_sEnumType = 0x1

	// RegisterPage20lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage20lock1FieldLocksEnumReserved RegisterPage20lock1FieldLock_sEnumType = 0x2

	// RegisterPage20lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage20lock1FieldLocksEnumInaccessible RegisterPage20lock1FieldLock_sEnumType = 0x3

	RegisterPage20lock1FieldLocksShift = 0
	RegisterPage20lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage20lock1Type) GetLocks() RegisterPage20lock1FieldLock_sEnumType {
	return RegisterPage20lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage20lock1FieldLocksMask) >> RegisterPage20lock1FieldLocksShift)
}

type RegisterPage20lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage20lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage20lock1FieldLocknsEnumRead_write RegisterPage20lock1FieldLock_nsEnumType = 0x0

	// RegisterPage20lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage20lock1FieldLocknsEnumRead_only RegisterPage20lock1FieldLock_nsEnumType = 0x1

	// RegisterPage20lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage20lock1FieldLocknsEnumReserved RegisterPage20lock1FieldLock_nsEnumType = 0x2

	// RegisterPage20lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage20lock1FieldLocknsEnumInaccessible RegisterPage20lock1FieldLock_nsEnumType = 0x3

	RegisterPage20lock1FieldLocknsShift = 2
	RegisterPage20lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage20lock1Type) GetLockns() RegisterPage20lock1FieldLock_nsEnumType {
	return RegisterPage20lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage20lock1FieldLocknsMask) >> RegisterPage20lock1FieldLocknsShift)
}

type RegisterPage20lock1FieldLock_blEnumType uint8

const (
	// RegisterPage20lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage20lock1FieldLockblEnumRead_write RegisterPage20lock1FieldLock_blEnumType = 0x0

	// RegisterPage20lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage20lock1FieldLockblEnumRead_only RegisterPage20lock1FieldLock_blEnumType = 0x1

	// RegisterPage20lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage20lock1FieldLockblEnumReserved RegisterPage20lock1FieldLock_blEnumType = 0x2

	// RegisterPage20lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage20lock1FieldLockblEnumInaccessible RegisterPage20lock1FieldLock_blEnumType = 0x3

	RegisterPage20lock1FieldLockblShift = 4
	RegisterPage20lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage20lock1Type) GetLockbl() RegisterPage20lock1FieldLock_blEnumType {
	return RegisterPage20lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage20lock1FieldLockblMask) >> RegisterPage20lock1FieldLockblShift)
}

const (
	RegisterPage20lock1FieldR1Shift = 8
	RegisterPage20lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage20lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage20lock1FieldR1Mask) >> RegisterPage20lock1FieldR1Shift)
}

const (
	RegisterPage20lock1FieldR2Shift = 16
	RegisterPage20lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage20lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage20lock1FieldR2Mask) >> RegisterPage20lock1FieldR2Shift)
}

// RegisterPage21lock0Type Lock configuration LSBs for page 21 (rows 0x540 through 0x57f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage21lock0Type uint32

func (r *RegisterPage21lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage21lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage21lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage21lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage21lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage21lock0FieldKeywShift = 0
	RegisterPage21lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage21lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage21lock0FieldKeywMask) >> RegisterPage21lock0FieldKeywShift)
}

const (
	RegisterPage21lock0FieldKeyrShift = 3
	RegisterPage21lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage21lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage21lock0FieldKeyrMask) >> RegisterPage21lock0FieldKeyrShift)
}

type RegisterPage21lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage21lock0FieldNokeystateEnumRead_only    RegisterPage21lock0FieldNo_key_stateEnumType = false
	RegisterPage21lock0FieldNokeystateEnumInaccessible RegisterPage21lock0FieldNo_key_stateEnumType = true

	RegisterPage21lock0FieldNokeystateShift = 6
	RegisterPage21lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage21lock0Type) GetNokeystate() RegisterPage21lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage21lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage21lock0FieldR1Shift = 8
	RegisterPage21lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage21lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage21lock0FieldR1Mask) >> RegisterPage21lock0FieldR1Shift)
}

const (
	RegisterPage21lock0FieldR2Shift = 16
	RegisterPage21lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage21lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage21lock0FieldR2Mask) >> RegisterPage21lock0FieldR2Shift)
}

// RegisterPage21lock1Type Lock configuration MSBs for page 21 (rows 0x540 through 0x57f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage21lock1Type uint32

func (r *RegisterPage21lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage21lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage21lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage21lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage21lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage21lock1FieldLock_sEnumType uint8

const (
	// RegisterPage21lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage21lock1FieldLocksEnumRead_write RegisterPage21lock1FieldLock_sEnumType = 0x0

	// RegisterPage21lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage21lock1FieldLocksEnumRead_only RegisterPage21lock1FieldLock_sEnumType = 0x1

	// RegisterPage21lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage21lock1FieldLocksEnumReserved RegisterPage21lock1FieldLock_sEnumType = 0x2

	// RegisterPage21lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage21lock1FieldLocksEnumInaccessible RegisterPage21lock1FieldLock_sEnumType = 0x3

	RegisterPage21lock1FieldLocksShift = 0
	RegisterPage21lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage21lock1Type) GetLocks() RegisterPage21lock1FieldLock_sEnumType {
	return RegisterPage21lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage21lock1FieldLocksMask) >> RegisterPage21lock1FieldLocksShift)
}

type RegisterPage21lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage21lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage21lock1FieldLocknsEnumRead_write RegisterPage21lock1FieldLock_nsEnumType = 0x0

	// RegisterPage21lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage21lock1FieldLocknsEnumRead_only RegisterPage21lock1FieldLock_nsEnumType = 0x1

	// RegisterPage21lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage21lock1FieldLocknsEnumReserved RegisterPage21lock1FieldLock_nsEnumType = 0x2

	// RegisterPage21lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage21lock1FieldLocknsEnumInaccessible RegisterPage21lock1FieldLock_nsEnumType = 0x3

	RegisterPage21lock1FieldLocknsShift = 2
	RegisterPage21lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage21lock1Type) GetLockns() RegisterPage21lock1FieldLock_nsEnumType {
	return RegisterPage21lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage21lock1FieldLocknsMask) >> RegisterPage21lock1FieldLocknsShift)
}

type RegisterPage21lock1FieldLock_blEnumType uint8

const (
	// RegisterPage21lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage21lock1FieldLockblEnumRead_write RegisterPage21lock1FieldLock_blEnumType = 0x0

	// RegisterPage21lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage21lock1FieldLockblEnumRead_only RegisterPage21lock1FieldLock_blEnumType = 0x1

	// RegisterPage21lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage21lock1FieldLockblEnumReserved RegisterPage21lock1FieldLock_blEnumType = 0x2

	// RegisterPage21lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage21lock1FieldLockblEnumInaccessible RegisterPage21lock1FieldLock_blEnumType = 0x3

	RegisterPage21lock1FieldLockblShift = 4
	RegisterPage21lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage21lock1Type) GetLockbl() RegisterPage21lock1FieldLock_blEnumType {
	return RegisterPage21lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage21lock1FieldLockblMask) >> RegisterPage21lock1FieldLockblShift)
}

const (
	RegisterPage21lock1FieldR1Shift = 8
	RegisterPage21lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage21lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage21lock1FieldR1Mask) >> RegisterPage21lock1FieldR1Shift)
}

const (
	RegisterPage21lock1FieldR2Shift = 16
	RegisterPage21lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage21lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage21lock1FieldR2Mask) >> RegisterPage21lock1FieldR2Shift)
}

// RegisterPage22lock0Type Lock configuration LSBs for page 22 (rows 0x580 through 0x5bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage22lock0Type uint32

func (r *RegisterPage22lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage22lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage22lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage22lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage22lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage22lock0FieldKeywShift = 0
	RegisterPage22lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage22lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage22lock0FieldKeywMask) >> RegisterPage22lock0FieldKeywShift)
}

const (
	RegisterPage22lock0FieldKeyrShift = 3
	RegisterPage22lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage22lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage22lock0FieldKeyrMask) >> RegisterPage22lock0FieldKeyrShift)
}

type RegisterPage22lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage22lock0FieldNokeystateEnumRead_only    RegisterPage22lock0FieldNo_key_stateEnumType = false
	RegisterPage22lock0FieldNokeystateEnumInaccessible RegisterPage22lock0FieldNo_key_stateEnumType = true

	RegisterPage22lock0FieldNokeystateShift = 6
	RegisterPage22lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage22lock0Type) GetNokeystate() RegisterPage22lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage22lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage22lock0FieldR1Shift = 8
	RegisterPage22lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage22lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage22lock0FieldR1Mask) >> RegisterPage22lock0FieldR1Shift)
}

const (
	RegisterPage22lock0FieldR2Shift = 16
	RegisterPage22lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage22lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage22lock0FieldR2Mask) >> RegisterPage22lock0FieldR2Shift)
}

// RegisterPage22lock1Type Lock configuration MSBs for page 22 (rows 0x580 through 0x5bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage22lock1Type uint32

func (r *RegisterPage22lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage22lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage22lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage22lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage22lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage22lock1FieldLock_sEnumType uint8

const (
	// RegisterPage22lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage22lock1FieldLocksEnumRead_write RegisterPage22lock1FieldLock_sEnumType = 0x0

	// RegisterPage22lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage22lock1FieldLocksEnumRead_only RegisterPage22lock1FieldLock_sEnumType = 0x1

	// RegisterPage22lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage22lock1FieldLocksEnumReserved RegisterPage22lock1FieldLock_sEnumType = 0x2

	// RegisterPage22lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage22lock1FieldLocksEnumInaccessible RegisterPage22lock1FieldLock_sEnumType = 0x3

	RegisterPage22lock1FieldLocksShift = 0
	RegisterPage22lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage22lock1Type) GetLocks() RegisterPage22lock1FieldLock_sEnumType {
	return RegisterPage22lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage22lock1FieldLocksMask) >> RegisterPage22lock1FieldLocksShift)
}

type RegisterPage22lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage22lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage22lock1FieldLocknsEnumRead_write RegisterPage22lock1FieldLock_nsEnumType = 0x0

	// RegisterPage22lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage22lock1FieldLocknsEnumRead_only RegisterPage22lock1FieldLock_nsEnumType = 0x1

	// RegisterPage22lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage22lock1FieldLocknsEnumReserved RegisterPage22lock1FieldLock_nsEnumType = 0x2

	// RegisterPage22lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage22lock1FieldLocknsEnumInaccessible RegisterPage22lock1FieldLock_nsEnumType = 0x3

	RegisterPage22lock1FieldLocknsShift = 2
	RegisterPage22lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage22lock1Type) GetLockns() RegisterPage22lock1FieldLock_nsEnumType {
	return RegisterPage22lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage22lock1FieldLocknsMask) >> RegisterPage22lock1FieldLocknsShift)
}

type RegisterPage22lock1FieldLock_blEnumType uint8

const (
	// RegisterPage22lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage22lock1FieldLockblEnumRead_write RegisterPage22lock1FieldLock_blEnumType = 0x0

	// RegisterPage22lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage22lock1FieldLockblEnumRead_only RegisterPage22lock1FieldLock_blEnumType = 0x1

	// RegisterPage22lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage22lock1FieldLockblEnumReserved RegisterPage22lock1FieldLock_blEnumType = 0x2

	// RegisterPage22lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage22lock1FieldLockblEnumInaccessible RegisterPage22lock1FieldLock_blEnumType = 0x3

	RegisterPage22lock1FieldLockblShift = 4
	RegisterPage22lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage22lock1Type) GetLockbl() RegisterPage22lock1FieldLock_blEnumType {
	return RegisterPage22lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage22lock1FieldLockblMask) >> RegisterPage22lock1FieldLockblShift)
}

const (
	RegisterPage22lock1FieldR1Shift = 8
	RegisterPage22lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage22lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage22lock1FieldR1Mask) >> RegisterPage22lock1FieldR1Shift)
}

const (
	RegisterPage22lock1FieldR2Shift = 16
	RegisterPage22lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage22lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage22lock1FieldR2Mask) >> RegisterPage22lock1FieldR2Shift)
}

// RegisterPage23lock0Type Lock configuration LSBs for page 23 (rows 0x5c0 through 0x5ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage23lock0Type uint32

func (r *RegisterPage23lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage23lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage23lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage23lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage23lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage23lock0FieldKeywShift = 0
	RegisterPage23lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage23lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage23lock0FieldKeywMask) >> RegisterPage23lock0FieldKeywShift)
}

const (
	RegisterPage23lock0FieldKeyrShift = 3
	RegisterPage23lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage23lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage23lock0FieldKeyrMask) >> RegisterPage23lock0FieldKeyrShift)
}

type RegisterPage23lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage23lock0FieldNokeystateEnumRead_only    RegisterPage23lock0FieldNo_key_stateEnumType = false
	RegisterPage23lock0FieldNokeystateEnumInaccessible RegisterPage23lock0FieldNo_key_stateEnumType = true

	RegisterPage23lock0FieldNokeystateShift = 6
	RegisterPage23lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage23lock0Type) GetNokeystate() RegisterPage23lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage23lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage23lock0FieldR1Shift = 8
	RegisterPage23lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage23lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage23lock0FieldR1Mask) >> RegisterPage23lock0FieldR1Shift)
}

const (
	RegisterPage23lock0FieldR2Shift = 16
	RegisterPage23lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage23lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage23lock0FieldR2Mask) >> RegisterPage23lock0FieldR2Shift)
}

// RegisterPage23lock1Type Lock configuration MSBs for page 23 (rows 0x5c0 through 0x5ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage23lock1Type uint32

func (r *RegisterPage23lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage23lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage23lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage23lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage23lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage23lock1FieldLock_sEnumType uint8

const (
	// RegisterPage23lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage23lock1FieldLocksEnumRead_write RegisterPage23lock1FieldLock_sEnumType = 0x0

	// RegisterPage23lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage23lock1FieldLocksEnumRead_only RegisterPage23lock1FieldLock_sEnumType = 0x1

	// RegisterPage23lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage23lock1FieldLocksEnumReserved RegisterPage23lock1FieldLock_sEnumType = 0x2

	// RegisterPage23lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage23lock1FieldLocksEnumInaccessible RegisterPage23lock1FieldLock_sEnumType = 0x3

	RegisterPage23lock1FieldLocksShift = 0
	RegisterPage23lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage23lock1Type) GetLocks() RegisterPage23lock1FieldLock_sEnumType {
	return RegisterPage23lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage23lock1FieldLocksMask) >> RegisterPage23lock1FieldLocksShift)
}

type RegisterPage23lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage23lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage23lock1FieldLocknsEnumRead_write RegisterPage23lock1FieldLock_nsEnumType = 0x0

	// RegisterPage23lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage23lock1FieldLocknsEnumRead_only RegisterPage23lock1FieldLock_nsEnumType = 0x1

	// RegisterPage23lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage23lock1FieldLocknsEnumReserved RegisterPage23lock1FieldLock_nsEnumType = 0x2

	// RegisterPage23lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage23lock1FieldLocknsEnumInaccessible RegisterPage23lock1FieldLock_nsEnumType = 0x3

	RegisterPage23lock1FieldLocknsShift = 2
	RegisterPage23lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage23lock1Type) GetLockns() RegisterPage23lock1FieldLock_nsEnumType {
	return RegisterPage23lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage23lock1FieldLocknsMask) >> RegisterPage23lock1FieldLocknsShift)
}

type RegisterPage23lock1FieldLock_blEnumType uint8

const (
	// RegisterPage23lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage23lock1FieldLockblEnumRead_write RegisterPage23lock1FieldLock_blEnumType = 0x0

	// RegisterPage23lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage23lock1FieldLockblEnumRead_only RegisterPage23lock1FieldLock_blEnumType = 0x1

	// RegisterPage23lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage23lock1FieldLockblEnumReserved RegisterPage23lock1FieldLock_blEnumType = 0x2

	// RegisterPage23lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage23lock1FieldLockblEnumInaccessible RegisterPage23lock1FieldLock_blEnumType = 0x3

	RegisterPage23lock1FieldLockblShift = 4
	RegisterPage23lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage23lock1Type) GetLockbl() RegisterPage23lock1FieldLock_blEnumType {
	return RegisterPage23lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage23lock1FieldLockblMask) >> RegisterPage23lock1FieldLockblShift)
}

const (
	RegisterPage23lock1FieldR1Shift = 8
	RegisterPage23lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage23lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage23lock1FieldR1Mask) >> RegisterPage23lock1FieldR1Shift)
}

const (
	RegisterPage23lock1FieldR2Shift = 16
	RegisterPage23lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage23lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage23lock1FieldR2Mask) >> RegisterPage23lock1FieldR2Shift)
}

// RegisterPage24lock0Type Lock configuration LSBs for page 24 (rows 0x600 through 0x63f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage24lock0Type uint32

func (r *RegisterPage24lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage24lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage24lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage24lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage24lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage24lock0FieldKeywShift = 0
	RegisterPage24lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage24lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage24lock0FieldKeywMask) >> RegisterPage24lock0FieldKeywShift)
}

const (
	RegisterPage24lock0FieldKeyrShift = 3
	RegisterPage24lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage24lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage24lock0FieldKeyrMask) >> RegisterPage24lock0FieldKeyrShift)
}

type RegisterPage24lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage24lock0FieldNokeystateEnumRead_only    RegisterPage24lock0FieldNo_key_stateEnumType = false
	RegisterPage24lock0FieldNokeystateEnumInaccessible RegisterPage24lock0FieldNo_key_stateEnumType = true

	RegisterPage24lock0FieldNokeystateShift = 6
	RegisterPage24lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage24lock0Type) GetNokeystate() RegisterPage24lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage24lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage24lock0FieldR1Shift = 8
	RegisterPage24lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage24lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage24lock0FieldR1Mask) >> RegisterPage24lock0FieldR1Shift)
}

const (
	RegisterPage24lock0FieldR2Shift = 16
	RegisterPage24lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage24lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage24lock0FieldR2Mask) >> RegisterPage24lock0FieldR2Shift)
}

// RegisterPage24lock1Type Lock configuration MSBs for page 24 (rows 0x600 through 0x63f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage24lock1Type uint32

func (r *RegisterPage24lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage24lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage24lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage24lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage24lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage24lock1FieldLock_sEnumType uint8

const (
	// RegisterPage24lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage24lock1FieldLocksEnumRead_write RegisterPage24lock1FieldLock_sEnumType = 0x0

	// RegisterPage24lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage24lock1FieldLocksEnumRead_only RegisterPage24lock1FieldLock_sEnumType = 0x1

	// RegisterPage24lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage24lock1FieldLocksEnumReserved RegisterPage24lock1FieldLock_sEnumType = 0x2

	// RegisterPage24lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage24lock1FieldLocksEnumInaccessible RegisterPage24lock1FieldLock_sEnumType = 0x3

	RegisterPage24lock1FieldLocksShift = 0
	RegisterPage24lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage24lock1Type) GetLocks() RegisterPage24lock1FieldLock_sEnumType {
	return RegisterPage24lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage24lock1FieldLocksMask) >> RegisterPage24lock1FieldLocksShift)
}

type RegisterPage24lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage24lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage24lock1FieldLocknsEnumRead_write RegisterPage24lock1FieldLock_nsEnumType = 0x0

	// RegisterPage24lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage24lock1FieldLocknsEnumRead_only RegisterPage24lock1FieldLock_nsEnumType = 0x1

	// RegisterPage24lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage24lock1FieldLocknsEnumReserved RegisterPage24lock1FieldLock_nsEnumType = 0x2

	// RegisterPage24lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage24lock1FieldLocknsEnumInaccessible RegisterPage24lock1FieldLock_nsEnumType = 0x3

	RegisterPage24lock1FieldLocknsShift = 2
	RegisterPage24lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage24lock1Type) GetLockns() RegisterPage24lock1FieldLock_nsEnumType {
	return RegisterPage24lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage24lock1FieldLocknsMask) >> RegisterPage24lock1FieldLocknsShift)
}

type RegisterPage24lock1FieldLock_blEnumType uint8

const (
	// RegisterPage24lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage24lock1FieldLockblEnumRead_write RegisterPage24lock1FieldLock_blEnumType = 0x0

	// RegisterPage24lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage24lock1FieldLockblEnumRead_only RegisterPage24lock1FieldLock_blEnumType = 0x1

	// RegisterPage24lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage24lock1FieldLockblEnumReserved RegisterPage24lock1FieldLock_blEnumType = 0x2

	// RegisterPage24lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage24lock1FieldLockblEnumInaccessible RegisterPage24lock1FieldLock_blEnumType = 0x3

	RegisterPage24lock1FieldLockblShift = 4
	RegisterPage24lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage24lock1Type) GetLockbl() RegisterPage24lock1FieldLock_blEnumType {
	return RegisterPage24lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage24lock1FieldLockblMask) >> RegisterPage24lock1FieldLockblShift)
}

const (
	RegisterPage24lock1FieldR1Shift = 8
	RegisterPage24lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage24lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage24lock1FieldR1Mask) >> RegisterPage24lock1FieldR1Shift)
}

const (
	RegisterPage24lock1FieldR2Shift = 16
	RegisterPage24lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage24lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage24lock1FieldR2Mask) >> RegisterPage24lock1FieldR2Shift)
}

// RegisterPage25lock0Type Lock configuration LSBs for page 25 (rows 0x640 through 0x67f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage25lock0Type uint32

func (r *RegisterPage25lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage25lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage25lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage25lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage25lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage25lock0FieldKeywShift = 0
	RegisterPage25lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage25lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage25lock0FieldKeywMask) >> RegisterPage25lock0FieldKeywShift)
}

const (
	RegisterPage25lock0FieldKeyrShift = 3
	RegisterPage25lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage25lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage25lock0FieldKeyrMask) >> RegisterPage25lock0FieldKeyrShift)
}

type RegisterPage25lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage25lock0FieldNokeystateEnumRead_only    RegisterPage25lock0FieldNo_key_stateEnumType = false
	RegisterPage25lock0FieldNokeystateEnumInaccessible RegisterPage25lock0FieldNo_key_stateEnumType = true

	RegisterPage25lock0FieldNokeystateShift = 6
	RegisterPage25lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage25lock0Type) GetNokeystate() RegisterPage25lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage25lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage25lock0FieldR1Shift = 8
	RegisterPage25lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage25lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage25lock0FieldR1Mask) >> RegisterPage25lock0FieldR1Shift)
}

const (
	RegisterPage25lock0FieldR2Shift = 16
	RegisterPage25lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage25lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage25lock0FieldR2Mask) >> RegisterPage25lock0FieldR2Shift)
}

// RegisterPage25lock1Type Lock configuration MSBs for page 25 (rows 0x640 through 0x67f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage25lock1Type uint32

func (r *RegisterPage25lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage25lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage25lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage25lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage25lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage25lock1FieldLock_sEnumType uint8

const (
	// RegisterPage25lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage25lock1FieldLocksEnumRead_write RegisterPage25lock1FieldLock_sEnumType = 0x0

	// RegisterPage25lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage25lock1FieldLocksEnumRead_only RegisterPage25lock1FieldLock_sEnumType = 0x1

	// RegisterPage25lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage25lock1FieldLocksEnumReserved RegisterPage25lock1FieldLock_sEnumType = 0x2

	// RegisterPage25lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage25lock1FieldLocksEnumInaccessible RegisterPage25lock1FieldLock_sEnumType = 0x3

	RegisterPage25lock1FieldLocksShift = 0
	RegisterPage25lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage25lock1Type) GetLocks() RegisterPage25lock1FieldLock_sEnumType {
	return RegisterPage25lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage25lock1FieldLocksMask) >> RegisterPage25lock1FieldLocksShift)
}

type RegisterPage25lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage25lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage25lock1FieldLocknsEnumRead_write RegisterPage25lock1FieldLock_nsEnumType = 0x0

	// RegisterPage25lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage25lock1FieldLocknsEnumRead_only RegisterPage25lock1FieldLock_nsEnumType = 0x1

	// RegisterPage25lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage25lock1FieldLocknsEnumReserved RegisterPage25lock1FieldLock_nsEnumType = 0x2

	// RegisterPage25lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage25lock1FieldLocknsEnumInaccessible RegisterPage25lock1FieldLock_nsEnumType = 0x3

	RegisterPage25lock1FieldLocknsShift = 2
	RegisterPage25lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage25lock1Type) GetLockns() RegisterPage25lock1FieldLock_nsEnumType {
	return RegisterPage25lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage25lock1FieldLocknsMask) >> RegisterPage25lock1FieldLocknsShift)
}

type RegisterPage25lock1FieldLock_blEnumType uint8

const (
	// RegisterPage25lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage25lock1FieldLockblEnumRead_write RegisterPage25lock1FieldLock_blEnumType = 0x0

	// RegisterPage25lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage25lock1FieldLockblEnumRead_only RegisterPage25lock1FieldLock_blEnumType = 0x1

	// RegisterPage25lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage25lock1FieldLockblEnumReserved RegisterPage25lock1FieldLock_blEnumType = 0x2

	// RegisterPage25lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage25lock1FieldLockblEnumInaccessible RegisterPage25lock1FieldLock_blEnumType = 0x3

	RegisterPage25lock1FieldLockblShift = 4
	RegisterPage25lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage25lock1Type) GetLockbl() RegisterPage25lock1FieldLock_blEnumType {
	return RegisterPage25lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage25lock1FieldLockblMask) >> RegisterPage25lock1FieldLockblShift)
}

const (
	RegisterPage25lock1FieldR1Shift = 8
	RegisterPage25lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage25lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage25lock1FieldR1Mask) >> RegisterPage25lock1FieldR1Shift)
}

const (
	RegisterPage25lock1FieldR2Shift = 16
	RegisterPage25lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage25lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage25lock1FieldR2Mask) >> RegisterPage25lock1FieldR2Shift)
}

// RegisterPage26lock0Type Lock configuration LSBs for page 26 (rows 0x680 through 0x6bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage26lock0Type uint32

func (r *RegisterPage26lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage26lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage26lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage26lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage26lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage26lock0FieldKeywShift = 0
	RegisterPage26lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage26lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage26lock0FieldKeywMask) >> RegisterPage26lock0FieldKeywShift)
}

const (
	RegisterPage26lock0FieldKeyrShift = 3
	RegisterPage26lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage26lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage26lock0FieldKeyrMask) >> RegisterPage26lock0FieldKeyrShift)
}

type RegisterPage26lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage26lock0FieldNokeystateEnumRead_only    RegisterPage26lock0FieldNo_key_stateEnumType = false
	RegisterPage26lock0FieldNokeystateEnumInaccessible RegisterPage26lock0FieldNo_key_stateEnumType = true

	RegisterPage26lock0FieldNokeystateShift = 6
	RegisterPage26lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage26lock0Type) GetNokeystate() RegisterPage26lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage26lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage26lock0FieldR1Shift = 8
	RegisterPage26lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage26lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage26lock0FieldR1Mask) >> RegisterPage26lock0FieldR1Shift)
}

const (
	RegisterPage26lock0FieldR2Shift = 16
	RegisterPage26lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage26lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage26lock0FieldR2Mask) >> RegisterPage26lock0FieldR2Shift)
}

// RegisterPage26lock1Type Lock configuration MSBs for page 26 (rows 0x680 through 0x6bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage26lock1Type uint32

func (r *RegisterPage26lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage26lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage26lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage26lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage26lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage26lock1FieldLock_sEnumType uint8

const (
	// RegisterPage26lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage26lock1FieldLocksEnumRead_write RegisterPage26lock1FieldLock_sEnumType = 0x0

	// RegisterPage26lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage26lock1FieldLocksEnumRead_only RegisterPage26lock1FieldLock_sEnumType = 0x1

	// RegisterPage26lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage26lock1FieldLocksEnumReserved RegisterPage26lock1FieldLock_sEnumType = 0x2

	// RegisterPage26lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage26lock1FieldLocksEnumInaccessible RegisterPage26lock1FieldLock_sEnumType = 0x3

	RegisterPage26lock1FieldLocksShift = 0
	RegisterPage26lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage26lock1Type) GetLocks() RegisterPage26lock1FieldLock_sEnumType {
	return RegisterPage26lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage26lock1FieldLocksMask) >> RegisterPage26lock1FieldLocksShift)
}

type RegisterPage26lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage26lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage26lock1FieldLocknsEnumRead_write RegisterPage26lock1FieldLock_nsEnumType = 0x0

	// RegisterPage26lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage26lock1FieldLocknsEnumRead_only RegisterPage26lock1FieldLock_nsEnumType = 0x1

	// RegisterPage26lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage26lock1FieldLocknsEnumReserved RegisterPage26lock1FieldLock_nsEnumType = 0x2

	// RegisterPage26lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage26lock1FieldLocknsEnumInaccessible RegisterPage26lock1FieldLock_nsEnumType = 0x3

	RegisterPage26lock1FieldLocknsShift = 2
	RegisterPage26lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage26lock1Type) GetLockns() RegisterPage26lock1FieldLock_nsEnumType {
	return RegisterPage26lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage26lock1FieldLocknsMask) >> RegisterPage26lock1FieldLocknsShift)
}

type RegisterPage26lock1FieldLock_blEnumType uint8

const (
	// RegisterPage26lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage26lock1FieldLockblEnumRead_write RegisterPage26lock1FieldLock_blEnumType = 0x0

	// RegisterPage26lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage26lock1FieldLockblEnumRead_only RegisterPage26lock1FieldLock_blEnumType = 0x1

	// RegisterPage26lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage26lock1FieldLockblEnumReserved RegisterPage26lock1FieldLock_blEnumType = 0x2

	// RegisterPage26lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage26lock1FieldLockblEnumInaccessible RegisterPage26lock1FieldLock_blEnumType = 0x3

	RegisterPage26lock1FieldLockblShift = 4
	RegisterPage26lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage26lock1Type) GetLockbl() RegisterPage26lock1FieldLock_blEnumType {
	return RegisterPage26lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage26lock1FieldLockblMask) >> RegisterPage26lock1FieldLockblShift)
}

const (
	RegisterPage26lock1FieldR1Shift = 8
	RegisterPage26lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage26lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage26lock1FieldR1Mask) >> RegisterPage26lock1FieldR1Shift)
}

const (
	RegisterPage26lock1FieldR2Shift = 16
	RegisterPage26lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage26lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage26lock1FieldR2Mask) >> RegisterPage26lock1FieldR2Shift)
}

// RegisterPage27lock0Type Lock configuration LSBs for page 27 (rows 0x6c0 through 0x6ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage27lock0Type uint32

func (r *RegisterPage27lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage27lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage27lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage27lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage27lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage27lock0FieldKeywShift = 0
	RegisterPage27lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage27lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage27lock0FieldKeywMask) >> RegisterPage27lock0FieldKeywShift)
}

const (
	RegisterPage27lock0FieldKeyrShift = 3
	RegisterPage27lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage27lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage27lock0FieldKeyrMask) >> RegisterPage27lock0FieldKeyrShift)
}

type RegisterPage27lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage27lock0FieldNokeystateEnumRead_only    RegisterPage27lock0FieldNo_key_stateEnumType = false
	RegisterPage27lock0FieldNokeystateEnumInaccessible RegisterPage27lock0FieldNo_key_stateEnumType = true

	RegisterPage27lock0FieldNokeystateShift = 6
	RegisterPage27lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage27lock0Type) GetNokeystate() RegisterPage27lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage27lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage27lock0FieldR1Shift = 8
	RegisterPage27lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage27lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage27lock0FieldR1Mask) >> RegisterPage27lock0FieldR1Shift)
}

const (
	RegisterPage27lock0FieldR2Shift = 16
	RegisterPage27lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage27lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage27lock0FieldR2Mask) >> RegisterPage27lock0FieldR2Shift)
}

// RegisterPage27lock1Type Lock configuration MSBs for page 27 (rows 0x6c0 through 0x6ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage27lock1Type uint32

func (r *RegisterPage27lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage27lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage27lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage27lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage27lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage27lock1FieldLock_sEnumType uint8

const (
	// RegisterPage27lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage27lock1FieldLocksEnumRead_write RegisterPage27lock1FieldLock_sEnumType = 0x0

	// RegisterPage27lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage27lock1FieldLocksEnumRead_only RegisterPage27lock1FieldLock_sEnumType = 0x1

	// RegisterPage27lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage27lock1FieldLocksEnumReserved RegisterPage27lock1FieldLock_sEnumType = 0x2

	// RegisterPage27lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage27lock1FieldLocksEnumInaccessible RegisterPage27lock1FieldLock_sEnumType = 0x3

	RegisterPage27lock1FieldLocksShift = 0
	RegisterPage27lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage27lock1Type) GetLocks() RegisterPage27lock1FieldLock_sEnumType {
	return RegisterPage27lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage27lock1FieldLocksMask) >> RegisterPage27lock1FieldLocksShift)
}

type RegisterPage27lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage27lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage27lock1FieldLocknsEnumRead_write RegisterPage27lock1FieldLock_nsEnumType = 0x0

	// RegisterPage27lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage27lock1FieldLocknsEnumRead_only RegisterPage27lock1FieldLock_nsEnumType = 0x1

	// RegisterPage27lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage27lock1FieldLocknsEnumReserved RegisterPage27lock1FieldLock_nsEnumType = 0x2

	// RegisterPage27lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage27lock1FieldLocknsEnumInaccessible RegisterPage27lock1FieldLock_nsEnumType = 0x3

	RegisterPage27lock1FieldLocknsShift = 2
	RegisterPage27lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage27lock1Type) GetLockns() RegisterPage27lock1FieldLock_nsEnumType {
	return RegisterPage27lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage27lock1FieldLocknsMask) >> RegisterPage27lock1FieldLocknsShift)
}

type RegisterPage27lock1FieldLock_blEnumType uint8

const (
	// RegisterPage27lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage27lock1FieldLockblEnumRead_write RegisterPage27lock1FieldLock_blEnumType = 0x0

	// RegisterPage27lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage27lock1FieldLockblEnumRead_only RegisterPage27lock1FieldLock_blEnumType = 0x1

	// RegisterPage27lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage27lock1FieldLockblEnumReserved RegisterPage27lock1FieldLock_blEnumType = 0x2

	// RegisterPage27lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage27lock1FieldLockblEnumInaccessible RegisterPage27lock1FieldLock_blEnumType = 0x3

	RegisterPage27lock1FieldLockblShift = 4
	RegisterPage27lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage27lock1Type) GetLockbl() RegisterPage27lock1FieldLock_blEnumType {
	return RegisterPage27lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage27lock1FieldLockblMask) >> RegisterPage27lock1FieldLockblShift)
}

const (
	RegisterPage27lock1FieldR1Shift = 8
	RegisterPage27lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage27lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage27lock1FieldR1Mask) >> RegisterPage27lock1FieldR1Shift)
}

const (
	RegisterPage27lock1FieldR2Shift = 16
	RegisterPage27lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage27lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage27lock1FieldR2Mask) >> RegisterPage27lock1FieldR2Shift)
}

// RegisterPage28lock0Type Lock configuration LSBs for page 28 (rows 0x700 through 0x73f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage28lock0Type uint32

func (r *RegisterPage28lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage28lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage28lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage28lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage28lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage28lock0FieldKeywShift = 0
	RegisterPage28lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage28lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage28lock0FieldKeywMask) >> RegisterPage28lock0FieldKeywShift)
}

const (
	RegisterPage28lock0FieldKeyrShift = 3
	RegisterPage28lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage28lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage28lock0FieldKeyrMask) >> RegisterPage28lock0FieldKeyrShift)
}

type RegisterPage28lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage28lock0FieldNokeystateEnumRead_only    RegisterPage28lock0FieldNo_key_stateEnumType = false
	RegisterPage28lock0FieldNokeystateEnumInaccessible RegisterPage28lock0FieldNo_key_stateEnumType = true

	RegisterPage28lock0FieldNokeystateShift = 6
	RegisterPage28lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage28lock0Type) GetNokeystate() RegisterPage28lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage28lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage28lock0FieldR1Shift = 8
	RegisterPage28lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage28lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage28lock0FieldR1Mask) >> RegisterPage28lock0FieldR1Shift)
}

const (
	RegisterPage28lock0FieldR2Shift = 16
	RegisterPage28lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage28lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage28lock0FieldR2Mask) >> RegisterPage28lock0FieldR2Shift)
}

// RegisterPage28lock1Type Lock configuration MSBs for page 28 (rows 0x700 through 0x73f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage28lock1Type uint32

func (r *RegisterPage28lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage28lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage28lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage28lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage28lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage28lock1FieldLock_sEnumType uint8

const (
	// RegisterPage28lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage28lock1FieldLocksEnumRead_write RegisterPage28lock1FieldLock_sEnumType = 0x0

	// RegisterPage28lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage28lock1FieldLocksEnumRead_only RegisterPage28lock1FieldLock_sEnumType = 0x1

	// RegisterPage28lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage28lock1FieldLocksEnumReserved RegisterPage28lock1FieldLock_sEnumType = 0x2

	// RegisterPage28lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage28lock1FieldLocksEnumInaccessible RegisterPage28lock1FieldLock_sEnumType = 0x3

	RegisterPage28lock1FieldLocksShift = 0
	RegisterPage28lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage28lock1Type) GetLocks() RegisterPage28lock1FieldLock_sEnumType {
	return RegisterPage28lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage28lock1FieldLocksMask) >> RegisterPage28lock1FieldLocksShift)
}

type RegisterPage28lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage28lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage28lock1FieldLocknsEnumRead_write RegisterPage28lock1FieldLock_nsEnumType = 0x0

	// RegisterPage28lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage28lock1FieldLocknsEnumRead_only RegisterPage28lock1FieldLock_nsEnumType = 0x1

	// RegisterPage28lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage28lock1FieldLocknsEnumReserved RegisterPage28lock1FieldLock_nsEnumType = 0x2

	// RegisterPage28lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage28lock1FieldLocknsEnumInaccessible RegisterPage28lock1FieldLock_nsEnumType = 0x3

	RegisterPage28lock1FieldLocknsShift = 2
	RegisterPage28lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage28lock1Type) GetLockns() RegisterPage28lock1FieldLock_nsEnumType {
	return RegisterPage28lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage28lock1FieldLocknsMask) >> RegisterPage28lock1FieldLocknsShift)
}

type RegisterPage28lock1FieldLock_blEnumType uint8

const (
	// RegisterPage28lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage28lock1FieldLockblEnumRead_write RegisterPage28lock1FieldLock_blEnumType = 0x0

	// RegisterPage28lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage28lock1FieldLockblEnumRead_only RegisterPage28lock1FieldLock_blEnumType = 0x1

	// RegisterPage28lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage28lock1FieldLockblEnumReserved RegisterPage28lock1FieldLock_blEnumType = 0x2

	// RegisterPage28lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage28lock1FieldLockblEnumInaccessible RegisterPage28lock1FieldLock_blEnumType = 0x3

	RegisterPage28lock1FieldLockblShift = 4
	RegisterPage28lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage28lock1Type) GetLockbl() RegisterPage28lock1FieldLock_blEnumType {
	return RegisterPage28lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage28lock1FieldLockblMask) >> RegisterPage28lock1FieldLockblShift)
}

const (
	RegisterPage28lock1FieldR1Shift = 8
	RegisterPage28lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage28lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage28lock1FieldR1Mask) >> RegisterPage28lock1FieldR1Shift)
}

const (
	RegisterPage28lock1FieldR2Shift = 16
	RegisterPage28lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage28lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage28lock1FieldR2Mask) >> RegisterPage28lock1FieldR2Shift)
}

// RegisterPage29lock0Type Lock configuration LSBs for page 29 (rows 0x740 through 0x77f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage29lock0Type uint32

func (r *RegisterPage29lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage29lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage29lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage29lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage29lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage29lock0FieldKeywShift = 0
	RegisterPage29lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage29lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage29lock0FieldKeywMask) >> RegisterPage29lock0FieldKeywShift)
}

const (
	RegisterPage29lock0FieldKeyrShift = 3
	RegisterPage29lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage29lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage29lock0FieldKeyrMask) >> RegisterPage29lock0FieldKeyrShift)
}

type RegisterPage29lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage29lock0FieldNokeystateEnumRead_only    RegisterPage29lock0FieldNo_key_stateEnumType = false
	RegisterPage29lock0FieldNokeystateEnumInaccessible RegisterPage29lock0FieldNo_key_stateEnumType = true

	RegisterPage29lock0FieldNokeystateShift = 6
	RegisterPage29lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage29lock0Type) GetNokeystate() RegisterPage29lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage29lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage29lock0FieldR1Shift = 8
	RegisterPage29lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage29lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage29lock0FieldR1Mask) >> RegisterPage29lock0FieldR1Shift)
}

const (
	RegisterPage29lock0FieldR2Shift = 16
	RegisterPage29lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage29lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage29lock0FieldR2Mask) >> RegisterPage29lock0FieldR2Shift)
}

// RegisterPage29lock1Type Lock configuration MSBs for page 29 (rows 0x740 through 0x77f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage29lock1Type uint32

func (r *RegisterPage29lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage29lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage29lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage29lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage29lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage29lock1FieldLock_sEnumType uint8

const (
	// RegisterPage29lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage29lock1FieldLocksEnumRead_write RegisterPage29lock1FieldLock_sEnumType = 0x0

	// RegisterPage29lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage29lock1FieldLocksEnumRead_only RegisterPage29lock1FieldLock_sEnumType = 0x1

	// RegisterPage29lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage29lock1FieldLocksEnumReserved RegisterPage29lock1FieldLock_sEnumType = 0x2

	// RegisterPage29lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage29lock1FieldLocksEnumInaccessible RegisterPage29lock1FieldLock_sEnumType = 0x3

	RegisterPage29lock1FieldLocksShift = 0
	RegisterPage29lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage29lock1Type) GetLocks() RegisterPage29lock1FieldLock_sEnumType {
	return RegisterPage29lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage29lock1FieldLocksMask) >> RegisterPage29lock1FieldLocksShift)
}

type RegisterPage29lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage29lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage29lock1FieldLocknsEnumRead_write RegisterPage29lock1FieldLock_nsEnumType = 0x0

	// RegisterPage29lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage29lock1FieldLocknsEnumRead_only RegisterPage29lock1FieldLock_nsEnumType = 0x1

	// RegisterPage29lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage29lock1FieldLocknsEnumReserved RegisterPage29lock1FieldLock_nsEnumType = 0x2

	// RegisterPage29lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage29lock1FieldLocknsEnumInaccessible RegisterPage29lock1FieldLock_nsEnumType = 0x3

	RegisterPage29lock1FieldLocknsShift = 2
	RegisterPage29lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage29lock1Type) GetLockns() RegisterPage29lock1FieldLock_nsEnumType {
	return RegisterPage29lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage29lock1FieldLocknsMask) >> RegisterPage29lock1FieldLocknsShift)
}

type RegisterPage29lock1FieldLock_blEnumType uint8

const (
	// RegisterPage29lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage29lock1FieldLockblEnumRead_write RegisterPage29lock1FieldLock_blEnumType = 0x0

	// RegisterPage29lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage29lock1FieldLockblEnumRead_only RegisterPage29lock1FieldLock_blEnumType = 0x1

	// RegisterPage29lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage29lock1FieldLockblEnumReserved RegisterPage29lock1FieldLock_blEnumType = 0x2

	// RegisterPage29lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage29lock1FieldLockblEnumInaccessible RegisterPage29lock1FieldLock_blEnumType = 0x3

	RegisterPage29lock1FieldLockblShift = 4
	RegisterPage29lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage29lock1Type) GetLockbl() RegisterPage29lock1FieldLock_blEnumType {
	return RegisterPage29lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage29lock1FieldLockblMask) >> RegisterPage29lock1FieldLockblShift)
}

const (
	RegisterPage29lock1FieldR1Shift = 8
	RegisterPage29lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage29lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage29lock1FieldR1Mask) >> RegisterPage29lock1FieldR1Shift)
}

const (
	RegisterPage29lock1FieldR2Shift = 16
	RegisterPage29lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage29lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage29lock1FieldR2Mask) >> RegisterPage29lock1FieldR2Shift)
}

// RegisterPage30lock0Type Lock configuration LSBs for page 30 (rows 0x780 through 0x7bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage30lock0Type uint32

func (r *RegisterPage30lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage30lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage30lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage30lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage30lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage30lock0FieldKeywShift = 0
	RegisterPage30lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage30lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage30lock0FieldKeywMask) >> RegisterPage30lock0FieldKeywShift)
}

const (
	RegisterPage30lock0FieldKeyrShift = 3
	RegisterPage30lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage30lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage30lock0FieldKeyrMask) >> RegisterPage30lock0FieldKeyrShift)
}

type RegisterPage30lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage30lock0FieldNokeystateEnumRead_only    RegisterPage30lock0FieldNo_key_stateEnumType = false
	RegisterPage30lock0FieldNokeystateEnumInaccessible RegisterPage30lock0FieldNo_key_stateEnumType = true

	RegisterPage30lock0FieldNokeystateShift = 6
	RegisterPage30lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage30lock0Type) GetNokeystate() RegisterPage30lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage30lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage30lock0FieldR1Shift = 8
	RegisterPage30lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage30lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage30lock0FieldR1Mask) >> RegisterPage30lock0FieldR1Shift)
}

const (
	RegisterPage30lock0FieldR2Shift = 16
	RegisterPage30lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage30lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage30lock0FieldR2Mask) >> RegisterPage30lock0FieldR2Shift)
}

// RegisterPage30lock1Type Lock configuration MSBs for page 30 (rows 0x780 through 0x7bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage30lock1Type uint32

func (r *RegisterPage30lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage30lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage30lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage30lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage30lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage30lock1FieldLock_sEnumType uint8

const (
	// RegisterPage30lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage30lock1FieldLocksEnumRead_write RegisterPage30lock1FieldLock_sEnumType = 0x0

	// RegisterPage30lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage30lock1FieldLocksEnumRead_only RegisterPage30lock1FieldLock_sEnumType = 0x1

	// RegisterPage30lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage30lock1FieldLocksEnumReserved RegisterPage30lock1FieldLock_sEnumType = 0x2

	// RegisterPage30lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage30lock1FieldLocksEnumInaccessible RegisterPage30lock1FieldLock_sEnumType = 0x3

	RegisterPage30lock1FieldLocksShift = 0
	RegisterPage30lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage30lock1Type) GetLocks() RegisterPage30lock1FieldLock_sEnumType {
	return RegisterPage30lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage30lock1FieldLocksMask) >> RegisterPage30lock1FieldLocksShift)
}

type RegisterPage30lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage30lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage30lock1FieldLocknsEnumRead_write RegisterPage30lock1FieldLock_nsEnumType = 0x0

	// RegisterPage30lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage30lock1FieldLocknsEnumRead_only RegisterPage30lock1FieldLock_nsEnumType = 0x1

	// RegisterPage30lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage30lock1FieldLocknsEnumReserved RegisterPage30lock1FieldLock_nsEnumType = 0x2

	// RegisterPage30lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage30lock1FieldLocknsEnumInaccessible RegisterPage30lock1FieldLock_nsEnumType = 0x3

	RegisterPage30lock1FieldLocknsShift = 2
	RegisterPage30lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage30lock1Type) GetLockns() RegisterPage30lock1FieldLock_nsEnumType {
	return RegisterPage30lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage30lock1FieldLocknsMask) >> RegisterPage30lock1FieldLocknsShift)
}

type RegisterPage30lock1FieldLock_blEnumType uint8

const (
	// RegisterPage30lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage30lock1FieldLockblEnumRead_write RegisterPage30lock1FieldLock_blEnumType = 0x0

	// RegisterPage30lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage30lock1FieldLockblEnumRead_only RegisterPage30lock1FieldLock_blEnumType = 0x1

	// RegisterPage30lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage30lock1FieldLockblEnumReserved RegisterPage30lock1FieldLock_blEnumType = 0x2

	// RegisterPage30lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage30lock1FieldLockblEnumInaccessible RegisterPage30lock1FieldLock_blEnumType = 0x3

	RegisterPage30lock1FieldLockblShift = 4
	RegisterPage30lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage30lock1Type) GetLockbl() RegisterPage30lock1FieldLock_blEnumType {
	return RegisterPage30lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage30lock1FieldLockblMask) >> RegisterPage30lock1FieldLockblShift)
}

const (
	RegisterPage30lock1FieldR1Shift = 8
	RegisterPage30lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage30lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage30lock1FieldR1Mask) >> RegisterPage30lock1FieldR1Shift)
}

const (
	RegisterPage30lock1FieldR2Shift = 16
	RegisterPage30lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage30lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage30lock1FieldR2Mask) >> RegisterPage30lock1FieldR2Shift)
}

// RegisterPage31lock0Type Lock configuration LSBs for page 31 (rows 0x7c0 through 0x7ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage31lock0Type uint32

func (r *RegisterPage31lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage31lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage31lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage31lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage31lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage31lock0FieldKeywShift = 0
	RegisterPage31lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage31lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage31lock0FieldKeywMask) >> RegisterPage31lock0FieldKeywShift)
}

const (
	RegisterPage31lock0FieldKeyrShift = 3
	RegisterPage31lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage31lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage31lock0FieldKeyrMask) >> RegisterPage31lock0FieldKeyrShift)
}

type RegisterPage31lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage31lock0FieldNokeystateEnumRead_only    RegisterPage31lock0FieldNo_key_stateEnumType = false
	RegisterPage31lock0FieldNokeystateEnumInaccessible RegisterPage31lock0FieldNo_key_stateEnumType = true

	RegisterPage31lock0FieldNokeystateShift = 6
	RegisterPage31lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage31lock0Type) GetNokeystate() RegisterPage31lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage31lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage31lock0FieldR1Shift = 8
	RegisterPage31lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage31lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage31lock0FieldR1Mask) >> RegisterPage31lock0FieldR1Shift)
}

const (
	RegisterPage31lock0FieldR2Shift = 16
	RegisterPage31lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage31lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage31lock0FieldR2Mask) >> RegisterPage31lock0FieldR2Shift)
}

// RegisterPage31lock1Type Lock configuration MSBs for page 31 (rows 0x7c0 through 0x7ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage31lock1Type uint32

func (r *RegisterPage31lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage31lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage31lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage31lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage31lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage31lock1FieldLock_sEnumType uint8

const (
	// RegisterPage31lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage31lock1FieldLocksEnumRead_write RegisterPage31lock1FieldLock_sEnumType = 0x0

	// RegisterPage31lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage31lock1FieldLocksEnumRead_only RegisterPage31lock1FieldLock_sEnumType = 0x1

	// RegisterPage31lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage31lock1FieldLocksEnumReserved RegisterPage31lock1FieldLock_sEnumType = 0x2

	// RegisterPage31lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage31lock1FieldLocksEnumInaccessible RegisterPage31lock1FieldLock_sEnumType = 0x3

	RegisterPage31lock1FieldLocksShift = 0
	RegisterPage31lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage31lock1Type) GetLocks() RegisterPage31lock1FieldLock_sEnumType {
	return RegisterPage31lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage31lock1FieldLocksMask) >> RegisterPage31lock1FieldLocksShift)
}

type RegisterPage31lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage31lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage31lock1FieldLocknsEnumRead_write RegisterPage31lock1FieldLock_nsEnumType = 0x0

	// RegisterPage31lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage31lock1FieldLocknsEnumRead_only RegisterPage31lock1FieldLock_nsEnumType = 0x1

	// RegisterPage31lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage31lock1FieldLocknsEnumReserved RegisterPage31lock1FieldLock_nsEnumType = 0x2

	// RegisterPage31lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage31lock1FieldLocknsEnumInaccessible RegisterPage31lock1FieldLock_nsEnumType = 0x3

	RegisterPage31lock1FieldLocknsShift = 2
	RegisterPage31lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage31lock1Type) GetLockns() RegisterPage31lock1FieldLock_nsEnumType {
	return RegisterPage31lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage31lock1FieldLocknsMask) >> RegisterPage31lock1FieldLocknsShift)
}

type RegisterPage31lock1FieldLock_blEnumType uint8

const (
	// RegisterPage31lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage31lock1FieldLockblEnumRead_write RegisterPage31lock1FieldLock_blEnumType = 0x0

	// RegisterPage31lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage31lock1FieldLockblEnumRead_only RegisterPage31lock1FieldLock_blEnumType = 0x1

	// RegisterPage31lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage31lock1FieldLockblEnumReserved RegisterPage31lock1FieldLock_blEnumType = 0x2

	// RegisterPage31lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage31lock1FieldLockblEnumInaccessible RegisterPage31lock1FieldLock_blEnumType = 0x3

	RegisterPage31lock1FieldLockblShift = 4
	RegisterPage31lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage31lock1Type) GetLockbl() RegisterPage31lock1FieldLock_blEnumType {
	return RegisterPage31lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage31lock1FieldLockblMask) >> RegisterPage31lock1FieldLockblShift)
}

const (
	RegisterPage31lock1FieldR1Shift = 8
	RegisterPage31lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage31lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage31lock1FieldR1Mask) >> RegisterPage31lock1FieldR1Shift)
}

const (
	RegisterPage31lock1FieldR2Shift = 16
	RegisterPage31lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage31lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage31lock1FieldR2Mask) >> RegisterPage31lock1FieldR2Shift)
}

// RegisterPage32lock0Type Lock configuration LSBs for page 32 (rows 0x800 through 0x83f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage32lock0Type uint32

func (r *RegisterPage32lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage32lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage32lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage32lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage32lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage32lock0FieldKeywShift = 0
	RegisterPage32lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage32lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage32lock0FieldKeywMask) >> RegisterPage32lock0FieldKeywShift)
}

const (
	RegisterPage32lock0FieldKeyrShift = 3
	RegisterPage32lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage32lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage32lock0FieldKeyrMask) >> RegisterPage32lock0FieldKeyrShift)
}

type RegisterPage32lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage32lock0FieldNokeystateEnumRead_only    RegisterPage32lock0FieldNo_key_stateEnumType = false
	RegisterPage32lock0FieldNokeystateEnumInaccessible RegisterPage32lock0FieldNo_key_stateEnumType = true

	RegisterPage32lock0FieldNokeystateShift = 6
	RegisterPage32lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage32lock0Type) GetNokeystate() RegisterPage32lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage32lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage32lock0FieldR1Shift = 8
	RegisterPage32lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage32lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage32lock0FieldR1Mask) >> RegisterPage32lock0FieldR1Shift)
}

const (
	RegisterPage32lock0FieldR2Shift = 16
	RegisterPage32lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage32lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage32lock0FieldR2Mask) >> RegisterPage32lock0FieldR2Shift)
}

// RegisterPage32lock1Type Lock configuration MSBs for page 32 (rows 0x800 through 0x83f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage32lock1Type uint32

func (r *RegisterPage32lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage32lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage32lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage32lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage32lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage32lock1FieldLock_sEnumType uint8

const (
	// RegisterPage32lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage32lock1FieldLocksEnumRead_write RegisterPage32lock1FieldLock_sEnumType = 0x0

	// RegisterPage32lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage32lock1FieldLocksEnumRead_only RegisterPage32lock1FieldLock_sEnumType = 0x1

	// RegisterPage32lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage32lock1FieldLocksEnumReserved RegisterPage32lock1FieldLock_sEnumType = 0x2

	// RegisterPage32lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage32lock1FieldLocksEnumInaccessible RegisterPage32lock1FieldLock_sEnumType = 0x3

	RegisterPage32lock1FieldLocksShift = 0
	RegisterPage32lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage32lock1Type) GetLocks() RegisterPage32lock1FieldLock_sEnumType {
	return RegisterPage32lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage32lock1FieldLocksMask) >> RegisterPage32lock1FieldLocksShift)
}

type RegisterPage32lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage32lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage32lock1FieldLocknsEnumRead_write RegisterPage32lock1FieldLock_nsEnumType = 0x0

	// RegisterPage32lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage32lock1FieldLocknsEnumRead_only RegisterPage32lock1FieldLock_nsEnumType = 0x1

	// RegisterPage32lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage32lock1FieldLocknsEnumReserved RegisterPage32lock1FieldLock_nsEnumType = 0x2

	// RegisterPage32lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage32lock1FieldLocknsEnumInaccessible RegisterPage32lock1FieldLock_nsEnumType = 0x3

	RegisterPage32lock1FieldLocknsShift = 2
	RegisterPage32lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage32lock1Type) GetLockns() RegisterPage32lock1FieldLock_nsEnumType {
	return RegisterPage32lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage32lock1FieldLocknsMask) >> RegisterPage32lock1FieldLocknsShift)
}

type RegisterPage32lock1FieldLock_blEnumType uint8

const (
	// RegisterPage32lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage32lock1FieldLockblEnumRead_write RegisterPage32lock1FieldLock_blEnumType = 0x0

	// RegisterPage32lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage32lock1FieldLockblEnumRead_only RegisterPage32lock1FieldLock_blEnumType = 0x1

	// RegisterPage32lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage32lock1FieldLockblEnumReserved RegisterPage32lock1FieldLock_blEnumType = 0x2

	// RegisterPage32lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage32lock1FieldLockblEnumInaccessible RegisterPage32lock1FieldLock_blEnumType = 0x3

	RegisterPage32lock1FieldLockblShift = 4
	RegisterPage32lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage32lock1Type) GetLockbl() RegisterPage32lock1FieldLock_blEnumType {
	return RegisterPage32lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage32lock1FieldLockblMask) >> RegisterPage32lock1FieldLockblShift)
}

const (
	RegisterPage32lock1FieldR1Shift = 8
	RegisterPage32lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage32lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage32lock1FieldR1Mask) >> RegisterPage32lock1FieldR1Shift)
}

const (
	RegisterPage32lock1FieldR2Shift = 16
	RegisterPage32lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage32lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage32lock1FieldR2Mask) >> RegisterPage32lock1FieldR2Shift)
}

// RegisterPage33lock0Type Lock configuration LSBs for page 33 (rows 0x840 through 0x87f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage33lock0Type uint32

func (r *RegisterPage33lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage33lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage33lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage33lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage33lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage33lock0FieldKeywShift = 0
	RegisterPage33lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage33lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage33lock0FieldKeywMask) >> RegisterPage33lock0FieldKeywShift)
}

const (
	RegisterPage33lock0FieldKeyrShift = 3
	RegisterPage33lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage33lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage33lock0FieldKeyrMask) >> RegisterPage33lock0FieldKeyrShift)
}

type RegisterPage33lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage33lock0FieldNokeystateEnumRead_only    RegisterPage33lock0FieldNo_key_stateEnumType = false
	RegisterPage33lock0FieldNokeystateEnumInaccessible RegisterPage33lock0FieldNo_key_stateEnumType = true

	RegisterPage33lock0FieldNokeystateShift = 6
	RegisterPage33lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage33lock0Type) GetNokeystate() RegisterPage33lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage33lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage33lock0FieldR1Shift = 8
	RegisterPage33lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage33lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage33lock0FieldR1Mask) >> RegisterPage33lock0FieldR1Shift)
}

const (
	RegisterPage33lock0FieldR2Shift = 16
	RegisterPage33lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage33lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage33lock0FieldR2Mask) >> RegisterPage33lock0FieldR2Shift)
}

// RegisterPage33lock1Type Lock configuration MSBs for page 33 (rows 0x840 through 0x87f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage33lock1Type uint32

func (r *RegisterPage33lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage33lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage33lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage33lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage33lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage33lock1FieldLock_sEnumType uint8

const (
	// RegisterPage33lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage33lock1FieldLocksEnumRead_write RegisterPage33lock1FieldLock_sEnumType = 0x0

	// RegisterPage33lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage33lock1FieldLocksEnumRead_only RegisterPage33lock1FieldLock_sEnumType = 0x1

	// RegisterPage33lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage33lock1FieldLocksEnumReserved RegisterPage33lock1FieldLock_sEnumType = 0x2

	// RegisterPage33lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage33lock1FieldLocksEnumInaccessible RegisterPage33lock1FieldLock_sEnumType = 0x3

	RegisterPage33lock1FieldLocksShift = 0
	RegisterPage33lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage33lock1Type) GetLocks() RegisterPage33lock1FieldLock_sEnumType {
	return RegisterPage33lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage33lock1FieldLocksMask) >> RegisterPage33lock1FieldLocksShift)
}

type RegisterPage33lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage33lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage33lock1FieldLocknsEnumRead_write RegisterPage33lock1FieldLock_nsEnumType = 0x0

	// RegisterPage33lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage33lock1FieldLocknsEnumRead_only RegisterPage33lock1FieldLock_nsEnumType = 0x1

	// RegisterPage33lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage33lock1FieldLocknsEnumReserved RegisterPage33lock1FieldLock_nsEnumType = 0x2

	// RegisterPage33lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage33lock1FieldLocknsEnumInaccessible RegisterPage33lock1FieldLock_nsEnumType = 0x3

	RegisterPage33lock1FieldLocknsShift = 2
	RegisterPage33lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage33lock1Type) GetLockns() RegisterPage33lock1FieldLock_nsEnumType {
	return RegisterPage33lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage33lock1FieldLocknsMask) >> RegisterPage33lock1FieldLocknsShift)
}

type RegisterPage33lock1FieldLock_blEnumType uint8

const (
	// RegisterPage33lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage33lock1FieldLockblEnumRead_write RegisterPage33lock1FieldLock_blEnumType = 0x0

	// RegisterPage33lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage33lock1FieldLockblEnumRead_only RegisterPage33lock1FieldLock_blEnumType = 0x1

	// RegisterPage33lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage33lock1FieldLockblEnumReserved RegisterPage33lock1FieldLock_blEnumType = 0x2

	// RegisterPage33lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage33lock1FieldLockblEnumInaccessible RegisterPage33lock1FieldLock_blEnumType = 0x3

	RegisterPage33lock1FieldLockblShift = 4
	RegisterPage33lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage33lock1Type) GetLockbl() RegisterPage33lock1FieldLock_blEnumType {
	return RegisterPage33lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage33lock1FieldLockblMask) >> RegisterPage33lock1FieldLockblShift)
}

const (
	RegisterPage33lock1FieldR1Shift = 8
	RegisterPage33lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage33lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage33lock1FieldR1Mask) >> RegisterPage33lock1FieldR1Shift)
}

const (
	RegisterPage33lock1FieldR2Shift = 16
	RegisterPage33lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage33lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage33lock1FieldR2Mask) >> RegisterPage33lock1FieldR2Shift)
}

// RegisterPage34lock0Type Lock configuration LSBs for page 34 (rows 0x880 through 0x8bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage34lock0Type uint32

func (r *RegisterPage34lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage34lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage34lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage34lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage34lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage34lock0FieldKeywShift = 0
	RegisterPage34lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage34lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage34lock0FieldKeywMask) >> RegisterPage34lock0FieldKeywShift)
}

const (
	RegisterPage34lock0FieldKeyrShift = 3
	RegisterPage34lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage34lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage34lock0FieldKeyrMask) >> RegisterPage34lock0FieldKeyrShift)
}

type RegisterPage34lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage34lock0FieldNokeystateEnumRead_only    RegisterPage34lock0FieldNo_key_stateEnumType = false
	RegisterPage34lock0FieldNokeystateEnumInaccessible RegisterPage34lock0FieldNo_key_stateEnumType = true

	RegisterPage34lock0FieldNokeystateShift = 6
	RegisterPage34lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage34lock0Type) GetNokeystate() RegisterPage34lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage34lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage34lock0FieldR1Shift = 8
	RegisterPage34lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage34lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage34lock0FieldR1Mask) >> RegisterPage34lock0FieldR1Shift)
}

const (
	RegisterPage34lock0FieldR2Shift = 16
	RegisterPage34lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage34lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage34lock0FieldR2Mask) >> RegisterPage34lock0FieldR2Shift)
}

// RegisterPage34lock1Type Lock configuration MSBs for page 34 (rows 0x880 through 0x8bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage34lock1Type uint32

func (r *RegisterPage34lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage34lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage34lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage34lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage34lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage34lock1FieldLock_sEnumType uint8

const (
	// RegisterPage34lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage34lock1FieldLocksEnumRead_write RegisterPage34lock1FieldLock_sEnumType = 0x0

	// RegisterPage34lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage34lock1FieldLocksEnumRead_only RegisterPage34lock1FieldLock_sEnumType = 0x1

	// RegisterPage34lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage34lock1FieldLocksEnumReserved RegisterPage34lock1FieldLock_sEnumType = 0x2

	// RegisterPage34lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage34lock1FieldLocksEnumInaccessible RegisterPage34lock1FieldLock_sEnumType = 0x3

	RegisterPage34lock1FieldLocksShift = 0
	RegisterPage34lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage34lock1Type) GetLocks() RegisterPage34lock1FieldLock_sEnumType {
	return RegisterPage34lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage34lock1FieldLocksMask) >> RegisterPage34lock1FieldLocksShift)
}

type RegisterPage34lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage34lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage34lock1FieldLocknsEnumRead_write RegisterPage34lock1FieldLock_nsEnumType = 0x0

	// RegisterPage34lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage34lock1FieldLocknsEnumRead_only RegisterPage34lock1FieldLock_nsEnumType = 0x1

	// RegisterPage34lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage34lock1FieldLocknsEnumReserved RegisterPage34lock1FieldLock_nsEnumType = 0x2

	// RegisterPage34lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage34lock1FieldLocknsEnumInaccessible RegisterPage34lock1FieldLock_nsEnumType = 0x3

	RegisterPage34lock1FieldLocknsShift = 2
	RegisterPage34lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage34lock1Type) GetLockns() RegisterPage34lock1FieldLock_nsEnumType {
	return RegisterPage34lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage34lock1FieldLocknsMask) >> RegisterPage34lock1FieldLocknsShift)
}

type RegisterPage34lock1FieldLock_blEnumType uint8

const (
	// RegisterPage34lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage34lock1FieldLockblEnumRead_write RegisterPage34lock1FieldLock_blEnumType = 0x0

	// RegisterPage34lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage34lock1FieldLockblEnumRead_only RegisterPage34lock1FieldLock_blEnumType = 0x1

	// RegisterPage34lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage34lock1FieldLockblEnumReserved RegisterPage34lock1FieldLock_blEnumType = 0x2

	// RegisterPage34lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage34lock1FieldLockblEnumInaccessible RegisterPage34lock1FieldLock_blEnumType = 0x3

	RegisterPage34lock1FieldLockblShift = 4
	RegisterPage34lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage34lock1Type) GetLockbl() RegisterPage34lock1FieldLock_blEnumType {
	return RegisterPage34lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage34lock1FieldLockblMask) >> RegisterPage34lock1FieldLockblShift)
}

const (
	RegisterPage34lock1FieldR1Shift = 8
	RegisterPage34lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage34lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage34lock1FieldR1Mask) >> RegisterPage34lock1FieldR1Shift)
}

const (
	RegisterPage34lock1FieldR2Shift = 16
	RegisterPage34lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage34lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage34lock1FieldR2Mask) >> RegisterPage34lock1FieldR2Shift)
}

// RegisterPage35lock0Type Lock configuration LSBs for page 35 (rows 0x8c0 through 0x8ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage35lock0Type uint32

func (r *RegisterPage35lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage35lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage35lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage35lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage35lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage35lock0FieldKeywShift = 0
	RegisterPage35lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage35lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage35lock0FieldKeywMask) >> RegisterPage35lock0FieldKeywShift)
}

const (
	RegisterPage35lock0FieldKeyrShift = 3
	RegisterPage35lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage35lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage35lock0FieldKeyrMask) >> RegisterPage35lock0FieldKeyrShift)
}

type RegisterPage35lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage35lock0FieldNokeystateEnumRead_only    RegisterPage35lock0FieldNo_key_stateEnumType = false
	RegisterPage35lock0FieldNokeystateEnumInaccessible RegisterPage35lock0FieldNo_key_stateEnumType = true

	RegisterPage35lock0FieldNokeystateShift = 6
	RegisterPage35lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage35lock0Type) GetNokeystate() RegisterPage35lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage35lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage35lock0FieldR1Shift = 8
	RegisterPage35lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage35lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage35lock0FieldR1Mask) >> RegisterPage35lock0FieldR1Shift)
}

const (
	RegisterPage35lock0FieldR2Shift = 16
	RegisterPage35lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage35lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage35lock0FieldR2Mask) >> RegisterPage35lock0FieldR2Shift)
}

// RegisterPage35lock1Type Lock configuration MSBs for page 35 (rows 0x8c0 through 0x8ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage35lock1Type uint32

func (r *RegisterPage35lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage35lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage35lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage35lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage35lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage35lock1FieldLock_sEnumType uint8

const (
	// RegisterPage35lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage35lock1FieldLocksEnumRead_write RegisterPage35lock1FieldLock_sEnumType = 0x0

	// RegisterPage35lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage35lock1FieldLocksEnumRead_only RegisterPage35lock1FieldLock_sEnumType = 0x1

	// RegisterPage35lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage35lock1FieldLocksEnumReserved RegisterPage35lock1FieldLock_sEnumType = 0x2

	// RegisterPage35lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage35lock1FieldLocksEnumInaccessible RegisterPage35lock1FieldLock_sEnumType = 0x3

	RegisterPage35lock1FieldLocksShift = 0
	RegisterPage35lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage35lock1Type) GetLocks() RegisterPage35lock1FieldLock_sEnumType {
	return RegisterPage35lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage35lock1FieldLocksMask) >> RegisterPage35lock1FieldLocksShift)
}

type RegisterPage35lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage35lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage35lock1FieldLocknsEnumRead_write RegisterPage35lock1FieldLock_nsEnumType = 0x0

	// RegisterPage35lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage35lock1FieldLocknsEnumRead_only RegisterPage35lock1FieldLock_nsEnumType = 0x1

	// RegisterPage35lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage35lock1FieldLocknsEnumReserved RegisterPage35lock1FieldLock_nsEnumType = 0x2

	// RegisterPage35lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage35lock1FieldLocknsEnumInaccessible RegisterPage35lock1FieldLock_nsEnumType = 0x3

	RegisterPage35lock1FieldLocknsShift = 2
	RegisterPage35lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage35lock1Type) GetLockns() RegisterPage35lock1FieldLock_nsEnumType {
	return RegisterPage35lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage35lock1FieldLocknsMask) >> RegisterPage35lock1FieldLocknsShift)
}

type RegisterPage35lock1FieldLock_blEnumType uint8

const (
	// RegisterPage35lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage35lock1FieldLockblEnumRead_write RegisterPage35lock1FieldLock_blEnumType = 0x0

	// RegisterPage35lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage35lock1FieldLockblEnumRead_only RegisterPage35lock1FieldLock_blEnumType = 0x1

	// RegisterPage35lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage35lock1FieldLockblEnumReserved RegisterPage35lock1FieldLock_blEnumType = 0x2

	// RegisterPage35lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage35lock1FieldLockblEnumInaccessible RegisterPage35lock1FieldLock_blEnumType = 0x3

	RegisterPage35lock1FieldLockblShift = 4
	RegisterPage35lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage35lock1Type) GetLockbl() RegisterPage35lock1FieldLock_blEnumType {
	return RegisterPage35lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage35lock1FieldLockblMask) >> RegisterPage35lock1FieldLockblShift)
}

const (
	RegisterPage35lock1FieldR1Shift = 8
	RegisterPage35lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage35lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage35lock1FieldR1Mask) >> RegisterPage35lock1FieldR1Shift)
}

const (
	RegisterPage35lock1FieldR2Shift = 16
	RegisterPage35lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage35lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage35lock1FieldR2Mask) >> RegisterPage35lock1FieldR2Shift)
}

// RegisterPage36lock0Type Lock configuration LSBs for page 36 (rows 0x900 through 0x93f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage36lock0Type uint32

func (r *RegisterPage36lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage36lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage36lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage36lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage36lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage36lock0FieldKeywShift = 0
	RegisterPage36lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage36lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage36lock0FieldKeywMask) >> RegisterPage36lock0FieldKeywShift)
}

const (
	RegisterPage36lock0FieldKeyrShift = 3
	RegisterPage36lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage36lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage36lock0FieldKeyrMask) >> RegisterPage36lock0FieldKeyrShift)
}

type RegisterPage36lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage36lock0FieldNokeystateEnumRead_only    RegisterPage36lock0FieldNo_key_stateEnumType = false
	RegisterPage36lock0FieldNokeystateEnumInaccessible RegisterPage36lock0FieldNo_key_stateEnumType = true

	RegisterPage36lock0FieldNokeystateShift = 6
	RegisterPage36lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage36lock0Type) GetNokeystate() RegisterPage36lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage36lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage36lock0FieldR1Shift = 8
	RegisterPage36lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage36lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage36lock0FieldR1Mask) >> RegisterPage36lock0FieldR1Shift)
}

const (
	RegisterPage36lock0FieldR2Shift = 16
	RegisterPage36lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage36lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage36lock0FieldR2Mask) >> RegisterPage36lock0FieldR2Shift)
}

// RegisterPage36lock1Type Lock configuration MSBs for page 36 (rows 0x900 through 0x93f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage36lock1Type uint32

func (r *RegisterPage36lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage36lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage36lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage36lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage36lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage36lock1FieldLock_sEnumType uint8

const (
	// RegisterPage36lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage36lock1FieldLocksEnumRead_write RegisterPage36lock1FieldLock_sEnumType = 0x0

	// RegisterPage36lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage36lock1FieldLocksEnumRead_only RegisterPage36lock1FieldLock_sEnumType = 0x1

	// RegisterPage36lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage36lock1FieldLocksEnumReserved RegisterPage36lock1FieldLock_sEnumType = 0x2

	// RegisterPage36lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage36lock1FieldLocksEnumInaccessible RegisterPage36lock1FieldLock_sEnumType = 0x3

	RegisterPage36lock1FieldLocksShift = 0
	RegisterPage36lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage36lock1Type) GetLocks() RegisterPage36lock1FieldLock_sEnumType {
	return RegisterPage36lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage36lock1FieldLocksMask) >> RegisterPage36lock1FieldLocksShift)
}

type RegisterPage36lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage36lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage36lock1FieldLocknsEnumRead_write RegisterPage36lock1FieldLock_nsEnumType = 0x0

	// RegisterPage36lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage36lock1FieldLocknsEnumRead_only RegisterPage36lock1FieldLock_nsEnumType = 0x1

	// RegisterPage36lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage36lock1FieldLocknsEnumReserved RegisterPage36lock1FieldLock_nsEnumType = 0x2

	// RegisterPage36lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage36lock1FieldLocknsEnumInaccessible RegisterPage36lock1FieldLock_nsEnumType = 0x3

	RegisterPage36lock1FieldLocknsShift = 2
	RegisterPage36lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage36lock1Type) GetLockns() RegisterPage36lock1FieldLock_nsEnumType {
	return RegisterPage36lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage36lock1FieldLocknsMask) >> RegisterPage36lock1FieldLocknsShift)
}

type RegisterPage36lock1FieldLock_blEnumType uint8

const (
	// RegisterPage36lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage36lock1FieldLockblEnumRead_write RegisterPage36lock1FieldLock_blEnumType = 0x0

	// RegisterPage36lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage36lock1FieldLockblEnumRead_only RegisterPage36lock1FieldLock_blEnumType = 0x1

	// RegisterPage36lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage36lock1FieldLockblEnumReserved RegisterPage36lock1FieldLock_blEnumType = 0x2

	// RegisterPage36lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage36lock1FieldLockblEnumInaccessible RegisterPage36lock1FieldLock_blEnumType = 0x3

	RegisterPage36lock1FieldLockblShift = 4
	RegisterPage36lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage36lock1Type) GetLockbl() RegisterPage36lock1FieldLock_blEnumType {
	return RegisterPage36lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage36lock1FieldLockblMask) >> RegisterPage36lock1FieldLockblShift)
}

const (
	RegisterPage36lock1FieldR1Shift = 8
	RegisterPage36lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage36lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage36lock1FieldR1Mask) >> RegisterPage36lock1FieldR1Shift)
}

const (
	RegisterPage36lock1FieldR2Shift = 16
	RegisterPage36lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage36lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage36lock1FieldR2Mask) >> RegisterPage36lock1FieldR2Shift)
}

// RegisterPage37lock0Type Lock configuration LSBs for page 37 (rows 0x940 through 0x97f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage37lock0Type uint32

func (r *RegisterPage37lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage37lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage37lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage37lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage37lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage37lock0FieldKeywShift = 0
	RegisterPage37lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage37lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage37lock0FieldKeywMask) >> RegisterPage37lock0FieldKeywShift)
}

const (
	RegisterPage37lock0FieldKeyrShift = 3
	RegisterPage37lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage37lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage37lock0FieldKeyrMask) >> RegisterPage37lock0FieldKeyrShift)
}

type RegisterPage37lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage37lock0FieldNokeystateEnumRead_only    RegisterPage37lock0FieldNo_key_stateEnumType = false
	RegisterPage37lock0FieldNokeystateEnumInaccessible RegisterPage37lock0FieldNo_key_stateEnumType = true

	RegisterPage37lock0FieldNokeystateShift = 6
	RegisterPage37lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage37lock0Type) GetNokeystate() RegisterPage37lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage37lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage37lock0FieldR1Shift = 8
	RegisterPage37lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage37lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage37lock0FieldR1Mask) >> RegisterPage37lock0FieldR1Shift)
}

const (
	RegisterPage37lock0FieldR2Shift = 16
	RegisterPage37lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage37lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage37lock0FieldR2Mask) >> RegisterPage37lock0FieldR2Shift)
}

// RegisterPage37lock1Type Lock configuration MSBs for page 37 (rows 0x940 through 0x97f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage37lock1Type uint32

func (r *RegisterPage37lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage37lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage37lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage37lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage37lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage37lock1FieldLock_sEnumType uint8

const (
	// RegisterPage37lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage37lock1FieldLocksEnumRead_write RegisterPage37lock1FieldLock_sEnumType = 0x0

	// RegisterPage37lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage37lock1FieldLocksEnumRead_only RegisterPage37lock1FieldLock_sEnumType = 0x1

	// RegisterPage37lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage37lock1FieldLocksEnumReserved RegisterPage37lock1FieldLock_sEnumType = 0x2

	// RegisterPage37lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage37lock1FieldLocksEnumInaccessible RegisterPage37lock1FieldLock_sEnumType = 0x3

	RegisterPage37lock1FieldLocksShift = 0
	RegisterPage37lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage37lock1Type) GetLocks() RegisterPage37lock1FieldLock_sEnumType {
	return RegisterPage37lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage37lock1FieldLocksMask) >> RegisterPage37lock1FieldLocksShift)
}

type RegisterPage37lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage37lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage37lock1FieldLocknsEnumRead_write RegisterPage37lock1FieldLock_nsEnumType = 0x0

	// RegisterPage37lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage37lock1FieldLocknsEnumRead_only RegisterPage37lock1FieldLock_nsEnumType = 0x1

	// RegisterPage37lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage37lock1FieldLocknsEnumReserved RegisterPage37lock1FieldLock_nsEnumType = 0x2

	// RegisterPage37lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage37lock1FieldLocknsEnumInaccessible RegisterPage37lock1FieldLock_nsEnumType = 0x3

	RegisterPage37lock1FieldLocknsShift = 2
	RegisterPage37lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage37lock1Type) GetLockns() RegisterPage37lock1FieldLock_nsEnumType {
	return RegisterPage37lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage37lock1FieldLocknsMask) >> RegisterPage37lock1FieldLocknsShift)
}

type RegisterPage37lock1FieldLock_blEnumType uint8

const (
	// RegisterPage37lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage37lock1FieldLockblEnumRead_write RegisterPage37lock1FieldLock_blEnumType = 0x0

	// RegisterPage37lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage37lock1FieldLockblEnumRead_only RegisterPage37lock1FieldLock_blEnumType = 0x1

	// RegisterPage37lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage37lock1FieldLockblEnumReserved RegisterPage37lock1FieldLock_blEnumType = 0x2

	// RegisterPage37lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage37lock1FieldLockblEnumInaccessible RegisterPage37lock1FieldLock_blEnumType = 0x3

	RegisterPage37lock1FieldLockblShift = 4
	RegisterPage37lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage37lock1Type) GetLockbl() RegisterPage37lock1FieldLock_blEnumType {
	return RegisterPage37lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage37lock1FieldLockblMask) >> RegisterPage37lock1FieldLockblShift)
}

const (
	RegisterPage37lock1FieldR1Shift = 8
	RegisterPage37lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage37lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage37lock1FieldR1Mask) >> RegisterPage37lock1FieldR1Shift)
}

const (
	RegisterPage37lock1FieldR2Shift = 16
	RegisterPage37lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage37lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage37lock1FieldR2Mask) >> RegisterPage37lock1FieldR2Shift)
}

// RegisterPage38lock0Type Lock configuration LSBs for page 38 (rows 0x980 through 0x9bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage38lock0Type uint32

func (r *RegisterPage38lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage38lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage38lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage38lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage38lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage38lock0FieldKeywShift = 0
	RegisterPage38lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage38lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage38lock0FieldKeywMask) >> RegisterPage38lock0FieldKeywShift)
}

const (
	RegisterPage38lock0FieldKeyrShift = 3
	RegisterPage38lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage38lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage38lock0FieldKeyrMask) >> RegisterPage38lock0FieldKeyrShift)
}

type RegisterPage38lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage38lock0FieldNokeystateEnumRead_only    RegisterPage38lock0FieldNo_key_stateEnumType = false
	RegisterPage38lock0FieldNokeystateEnumInaccessible RegisterPage38lock0FieldNo_key_stateEnumType = true

	RegisterPage38lock0FieldNokeystateShift = 6
	RegisterPage38lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage38lock0Type) GetNokeystate() RegisterPage38lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage38lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage38lock0FieldR1Shift = 8
	RegisterPage38lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage38lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage38lock0FieldR1Mask) >> RegisterPage38lock0FieldR1Shift)
}

const (
	RegisterPage38lock0FieldR2Shift = 16
	RegisterPage38lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage38lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage38lock0FieldR2Mask) >> RegisterPage38lock0FieldR2Shift)
}

// RegisterPage38lock1Type Lock configuration MSBs for page 38 (rows 0x980 through 0x9bf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage38lock1Type uint32

func (r *RegisterPage38lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage38lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage38lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage38lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage38lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage38lock1FieldLock_sEnumType uint8

const (
	// RegisterPage38lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage38lock1FieldLocksEnumRead_write RegisterPage38lock1FieldLock_sEnumType = 0x0

	// RegisterPage38lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage38lock1FieldLocksEnumRead_only RegisterPage38lock1FieldLock_sEnumType = 0x1

	// RegisterPage38lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage38lock1FieldLocksEnumReserved RegisterPage38lock1FieldLock_sEnumType = 0x2

	// RegisterPage38lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage38lock1FieldLocksEnumInaccessible RegisterPage38lock1FieldLock_sEnumType = 0x3

	RegisterPage38lock1FieldLocksShift = 0
	RegisterPage38lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage38lock1Type) GetLocks() RegisterPage38lock1FieldLock_sEnumType {
	return RegisterPage38lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage38lock1FieldLocksMask) >> RegisterPage38lock1FieldLocksShift)
}

type RegisterPage38lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage38lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage38lock1FieldLocknsEnumRead_write RegisterPage38lock1FieldLock_nsEnumType = 0x0

	// RegisterPage38lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage38lock1FieldLocknsEnumRead_only RegisterPage38lock1FieldLock_nsEnumType = 0x1

	// RegisterPage38lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage38lock1FieldLocknsEnumReserved RegisterPage38lock1FieldLock_nsEnumType = 0x2

	// RegisterPage38lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage38lock1FieldLocknsEnumInaccessible RegisterPage38lock1FieldLock_nsEnumType = 0x3

	RegisterPage38lock1FieldLocknsShift = 2
	RegisterPage38lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage38lock1Type) GetLockns() RegisterPage38lock1FieldLock_nsEnumType {
	return RegisterPage38lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage38lock1FieldLocknsMask) >> RegisterPage38lock1FieldLocknsShift)
}

type RegisterPage38lock1FieldLock_blEnumType uint8

const (
	// RegisterPage38lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage38lock1FieldLockblEnumRead_write RegisterPage38lock1FieldLock_blEnumType = 0x0

	// RegisterPage38lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage38lock1FieldLockblEnumRead_only RegisterPage38lock1FieldLock_blEnumType = 0x1

	// RegisterPage38lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage38lock1FieldLockblEnumReserved RegisterPage38lock1FieldLock_blEnumType = 0x2

	// RegisterPage38lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage38lock1FieldLockblEnumInaccessible RegisterPage38lock1FieldLock_blEnumType = 0x3

	RegisterPage38lock1FieldLockblShift = 4
	RegisterPage38lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage38lock1Type) GetLockbl() RegisterPage38lock1FieldLock_blEnumType {
	return RegisterPage38lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage38lock1FieldLockblMask) >> RegisterPage38lock1FieldLockblShift)
}

const (
	RegisterPage38lock1FieldR1Shift = 8
	RegisterPage38lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage38lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage38lock1FieldR1Mask) >> RegisterPage38lock1FieldR1Shift)
}

const (
	RegisterPage38lock1FieldR2Shift = 16
	RegisterPage38lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage38lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage38lock1FieldR2Mask) >> RegisterPage38lock1FieldR2Shift)
}

// RegisterPage39lock0Type Lock configuration LSBs for page 39 (rows 0x9c0 through 0x9ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage39lock0Type uint32

func (r *RegisterPage39lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage39lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage39lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage39lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage39lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage39lock0FieldKeywShift = 0
	RegisterPage39lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage39lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage39lock0FieldKeywMask) >> RegisterPage39lock0FieldKeywShift)
}

const (
	RegisterPage39lock0FieldKeyrShift = 3
	RegisterPage39lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage39lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage39lock0FieldKeyrMask) >> RegisterPage39lock0FieldKeyrShift)
}

type RegisterPage39lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage39lock0FieldNokeystateEnumRead_only    RegisterPage39lock0FieldNo_key_stateEnumType = false
	RegisterPage39lock0FieldNokeystateEnumInaccessible RegisterPage39lock0FieldNo_key_stateEnumType = true

	RegisterPage39lock0FieldNokeystateShift = 6
	RegisterPage39lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage39lock0Type) GetNokeystate() RegisterPage39lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage39lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage39lock0FieldR1Shift = 8
	RegisterPage39lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage39lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage39lock0FieldR1Mask) >> RegisterPage39lock0FieldR1Shift)
}

const (
	RegisterPage39lock0FieldR2Shift = 16
	RegisterPage39lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage39lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage39lock0FieldR2Mask) >> RegisterPage39lock0FieldR2Shift)
}

// RegisterPage39lock1Type Lock configuration MSBs for page 39 (rows 0x9c0 through 0x9ff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage39lock1Type uint32

func (r *RegisterPage39lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage39lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage39lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage39lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage39lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage39lock1FieldLock_sEnumType uint8

const (
	// RegisterPage39lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage39lock1FieldLocksEnumRead_write RegisterPage39lock1FieldLock_sEnumType = 0x0

	// RegisterPage39lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage39lock1FieldLocksEnumRead_only RegisterPage39lock1FieldLock_sEnumType = 0x1

	// RegisterPage39lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage39lock1FieldLocksEnumReserved RegisterPage39lock1FieldLock_sEnumType = 0x2

	// RegisterPage39lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage39lock1FieldLocksEnumInaccessible RegisterPage39lock1FieldLock_sEnumType = 0x3

	RegisterPage39lock1FieldLocksShift = 0
	RegisterPage39lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage39lock1Type) GetLocks() RegisterPage39lock1FieldLock_sEnumType {
	return RegisterPage39lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage39lock1FieldLocksMask) >> RegisterPage39lock1FieldLocksShift)
}

type RegisterPage39lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage39lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage39lock1FieldLocknsEnumRead_write RegisterPage39lock1FieldLock_nsEnumType = 0x0

	// RegisterPage39lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage39lock1FieldLocknsEnumRead_only RegisterPage39lock1FieldLock_nsEnumType = 0x1

	// RegisterPage39lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage39lock1FieldLocknsEnumReserved RegisterPage39lock1FieldLock_nsEnumType = 0x2

	// RegisterPage39lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage39lock1FieldLocknsEnumInaccessible RegisterPage39lock1FieldLock_nsEnumType = 0x3

	RegisterPage39lock1FieldLocknsShift = 2
	RegisterPage39lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage39lock1Type) GetLockns() RegisterPage39lock1FieldLock_nsEnumType {
	return RegisterPage39lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage39lock1FieldLocknsMask) >> RegisterPage39lock1FieldLocknsShift)
}

type RegisterPage39lock1FieldLock_blEnumType uint8

const (
	// RegisterPage39lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage39lock1FieldLockblEnumRead_write RegisterPage39lock1FieldLock_blEnumType = 0x0

	// RegisterPage39lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage39lock1FieldLockblEnumRead_only RegisterPage39lock1FieldLock_blEnumType = 0x1

	// RegisterPage39lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage39lock1FieldLockblEnumReserved RegisterPage39lock1FieldLock_blEnumType = 0x2

	// RegisterPage39lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage39lock1FieldLockblEnumInaccessible RegisterPage39lock1FieldLock_blEnumType = 0x3

	RegisterPage39lock1FieldLockblShift = 4
	RegisterPage39lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage39lock1Type) GetLockbl() RegisterPage39lock1FieldLock_blEnumType {
	return RegisterPage39lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage39lock1FieldLockblMask) >> RegisterPage39lock1FieldLockblShift)
}

const (
	RegisterPage39lock1FieldR1Shift = 8
	RegisterPage39lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage39lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage39lock1FieldR1Mask) >> RegisterPage39lock1FieldR1Shift)
}

const (
	RegisterPage39lock1FieldR2Shift = 16
	RegisterPage39lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage39lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage39lock1FieldR2Mask) >> RegisterPage39lock1FieldR2Shift)
}

// RegisterPage40lock0Type Lock configuration LSBs for page 40 (rows 0xa00 through 0xa3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage40lock0Type uint32

func (r *RegisterPage40lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage40lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage40lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage40lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage40lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage40lock0FieldKeywShift = 0
	RegisterPage40lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage40lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage40lock0FieldKeywMask) >> RegisterPage40lock0FieldKeywShift)
}

const (
	RegisterPage40lock0FieldKeyrShift = 3
	RegisterPage40lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage40lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage40lock0FieldKeyrMask) >> RegisterPage40lock0FieldKeyrShift)
}

type RegisterPage40lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage40lock0FieldNokeystateEnumRead_only    RegisterPage40lock0FieldNo_key_stateEnumType = false
	RegisterPage40lock0FieldNokeystateEnumInaccessible RegisterPage40lock0FieldNo_key_stateEnumType = true

	RegisterPage40lock0FieldNokeystateShift = 6
	RegisterPage40lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage40lock0Type) GetNokeystate() RegisterPage40lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage40lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage40lock0FieldR1Shift = 8
	RegisterPage40lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage40lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage40lock0FieldR1Mask) >> RegisterPage40lock0FieldR1Shift)
}

const (
	RegisterPage40lock0FieldR2Shift = 16
	RegisterPage40lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage40lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage40lock0FieldR2Mask) >> RegisterPage40lock0FieldR2Shift)
}

// RegisterPage40lock1Type Lock configuration MSBs for page 40 (rows 0xa00 through 0xa3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage40lock1Type uint32

func (r *RegisterPage40lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage40lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage40lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage40lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage40lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage40lock1FieldLock_sEnumType uint8

const (
	// RegisterPage40lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage40lock1FieldLocksEnumRead_write RegisterPage40lock1FieldLock_sEnumType = 0x0

	// RegisterPage40lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage40lock1FieldLocksEnumRead_only RegisterPage40lock1FieldLock_sEnumType = 0x1

	// RegisterPage40lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage40lock1FieldLocksEnumReserved RegisterPage40lock1FieldLock_sEnumType = 0x2

	// RegisterPage40lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage40lock1FieldLocksEnumInaccessible RegisterPage40lock1FieldLock_sEnumType = 0x3

	RegisterPage40lock1FieldLocksShift = 0
	RegisterPage40lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage40lock1Type) GetLocks() RegisterPage40lock1FieldLock_sEnumType {
	return RegisterPage40lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage40lock1FieldLocksMask) >> RegisterPage40lock1FieldLocksShift)
}

type RegisterPage40lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage40lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage40lock1FieldLocknsEnumRead_write RegisterPage40lock1FieldLock_nsEnumType = 0x0

	// RegisterPage40lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage40lock1FieldLocknsEnumRead_only RegisterPage40lock1FieldLock_nsEnumType = 0x1

	// RegisterPage40lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage40lock1FieldLocknsEnumReserved RegisterPage40lock1FieldLock_nsEnumType = 0x2

	// RegisterPage40lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage40lock1FieldLocknsEnumInaccessible RegisterPage40lock1FieldLock_nsEnumType = 0x3

	RegisterPage40lock1FieldLocknsShift = 2
	RegisterPage40lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage40lock1Type) GetLockns() RegisterPage40lock1FieldLock_nsEnumType {
	return RegisterPage40lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage40lock1FieldLocknsMask) >> RegisterPage40lock1FieldLocknsShift)
}

type RegisterPage40lock1FieldLock_blEnumType uint8

const (
	// RegisterPage40lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage40lock1FieldLockblEnumRead_write RegisterPage40lock1FieldLock_blEnumType = 0x0

	// RegisterPage40lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage40lock1FieldLockblEnumRead_only RegisterPage40lock1FieldLock_blEnumType = 0x1

	// RegisterPage40lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage40lock1FieldLockblEnumReserved RegisterPage40lock1FieldLock_blEnumType = 0x2

	// RegisterPage40lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage40lock1FieldLockblEnumInaccessible RegisterPage40lock1FieldLock_blEnumType = 0x3

	RegisterPage40lock1FieldLockblShift = 4
	RegisterPage40lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage40lock1Type) GetLockbl() RegisterPage40lock1FieldLock_blEnumType {
	return RegisterPage40lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage40lock1FieldLockblMask) >> RegisterPage40lock1FieldLockblShift)
}

const (
	RegisterPage40lock1FieldR1Shift = 8
	RegisterPage40lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage40lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage40lock1FieldR1Mask) >> RegisterPage40lock1FieldR1Shift)
}

const (
	RegisterPage40lock1FieldR2Shift = 16
	RegisterPage40lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage40lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage40lock1FieldR2Mask) >> RegisterPage40lock1FieldR2Shift)
}

// RegisterPage41lock0Type Lock configuration LSBs for page 41 (rows 0xa40 through 0xa7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage41lock0Type uint32

func (r *RegisterPage41lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage41lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage41lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage41lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage41lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage41lock0FieldKeywShift = 0
	RegisterPage41lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage41lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage41lock0FieldKeywMask) >> RegisterPage41lock0FieldKeywShift)
}

const (
	RegisterPage41lock0FieldKeyrShift = 3
	RegisterPage41lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage41lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage41lock0FieldKeyrMask) >> RegisterPage41lock0FieldKeyrShift)
}

type RegisterPage41lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage41lock0FieldNokeystateEnumRead_only    RegisterPage41lock0FieldNo_key_stateEnumType = false
	RegisterPage41lock0FieldNokeystateEnumInaccessible RegisterPage41lock0FieldNo_key_stateEnumType = true

	RegisterPage41lock0FieldNokeystateShift = 6
	RegisterPage41lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage41lock0Type) GetNokeystate() RegisterPage41lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage41lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage41lock0FieldR1Shift = 8
	RegisterPage41lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage41lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage41lock0FieldR1Mask) >> RegisterPage41lock0FieldR1Shift)
}

const (
	RegisterPage41lock0FieldR2Shift = 16
	RegisterPage41lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage41lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage41lock0FieldR2Mask) >> RegisterPage41lock0FieldR2Shift)
}

// RegisterPage41lock1Type Lock configuration MSBs for page 41 (rows 0xa40 through 0xa7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage41lock1Type uint32

func (r *RegisterPage41lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage41lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage41lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage41lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage41lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage41lock1FieldLock_sEnumType uint8

const (
	// RegisterPage41lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage41lock1FieldLocksEnumRead_write RegisterPage41lock1FieldLock_sEnumType = 0x0

	// RegisterPage41lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage41lock1FieldLocksEnumRead_only RegisterPage41lock1FieldLock_sEnumType = 0x1

	// RegisterPage41lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage41lock1FieldLocksEnumReserved RegisterPage41lock1FieldLock_sEnumType = 0x2

	// RegisterPage41lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage41lock1FieldLocksEnumInaccessible RegisterPage41lock1FieldLock_sEnumType = 0x3

	RegisterPage41lock1FieldLocksShift = 0
	RegisterPage41lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage41lock1Type) GetLocks() RegisterPage41lock1FieldLock_sEnumType {
	return RegisterPage41lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage41lock1FieldLocksMask) >> RegisterPage41lock1FieldLocksShift)
}

type RegisterPage41lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage41lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage41lock1FieldLocknsEnumRead_write RegisterPage41lock1FieldLock_nsEnumType = 0x0

	// RegisterPage41lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage41lock1FieldLocknsEnumRead_only RegisterPage41lock1FieldLock_nsEnumType = 0x1

	// RegisterPage41lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage41lock1FieldLocknsEnumReserved RegisterPage41lock1FieldLock_nsEnumType = 0x2

	// RegisterPage41lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage41lock1FieldLocknsEnumInaccessible RegisterPage41lock1FieldLock_nsEnumType = 0x3

	RegisterPage41lock1FieldLocknsShift = 2
	RegisterPage41lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage41lock1Type) GetLockns() RegisterPage41lock1FieldLock_nsEnumType {
	return RegisterPage41lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage41lock1FieldLocknsMask) >> RegisterPage41lock1FieldLocknsShift)
}

type RegisterPage41lock1FieldLock_blEnumType uint8

const (
	// RegisterPage41lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage41lock1FieldLockblEnumRead_write RegisterPage41lock1FieldLock_blEnumType = 0x0

	// RegisterPage41lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage41lock1FieldLockblEnumRead_only RegisterPage41lock1FieldLock_blEnumType = 0x1

	// RegisterPage41lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage41lock1FieldLockblEnumReserved RegisterPage41lock1FieldLock_blEnumType = 0x2

	// RegisterPage41lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage41lock1FieldLockblEnumInaccessible RegisterPage41lock1FieldLock_blEnumType = 0x3

	RegisterPage41lock1FieldLockblShift = 4
	RegisterPage41lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage41lock1Type) GetLockbl() RegisterPage41lock1FieldLock_blEnumType {
	return RegisterPage41lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage41lock1FieldLockblMask) >> RegisterPage41lock1FieldLockblShift)
}

const (
	RegisterPage41lock1FieldR1Shift = 8
	RegisterPage41lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage41lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage41lock1FieldR1Mask) >> RegisterPage41lock1FieldR1Shift)
}

const (
	RegisterPage41lock1FieldR2Shift = 16
	RegisterPage41lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage41lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage41lock1FieldR2Mask) >> RegisterPage41lock1FieldR2Shift)
}

// RegisterPage42lock0Type Lock configuration LSBs for page 42 (rows 0xa80 through 0xabf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage42lock0Type uint32

func (r *RegisterPage42lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage42lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage42lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage42lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage42lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage42lock0FieldKeywShift = 0
	RegisterPage42lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage42lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage42lock0FieldKeywMask) >> RegisterPage42lock0FieldKeywShift)
}

const (
	RegisterPage42lock0FieldKeyrShift = 3
	RegisterPage42lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage42lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage42lock0FieldKeyrMask) >> RegisterPage42lock0FieldKeyrShift)
}

type RegisterPage42lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage42lock0FieldNokeystateEnumRead_only    RegisterPage42lock0FieldNo_key_stateEnumType = false
	RegisterPage42lock0FieldNokeystateEnumInaccessible RegisterPage42lock0FieldNo_key_stateEnumType = true

	RegisterPage42lock0FieldNokeystateShift = 6
	RegisterPage42lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage42lock0Type) GetNokeystate() RegisterPage42lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage42lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage42lock0FieldR1Shift = 8
	RegisterPage42lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage42lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage42lock0FieldR1Mask) >> RegisterPage42lock0FieldR1Shift)
}

const (
	RegisterPage42lock0FieldR2Shift = 16
	RegisterPage42lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage42lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage42lock0FieldR2Mask) >> RegisterPage42lock0FieldR2Shift)
}

// RegisterPage42lock1Type Lock configuration MSBs for page 42 (rows 0xa80 through 0xabf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage42lock1Type uint32

func (r *RegisterPage42lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage42lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage42lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage42lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage42lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage42lock1FieldLock_sEnumType uint8

const (
	// RegisterPage42lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage42lock1FieldLocksEnumRead_write RegisterPage42lock1FieldLock_sEnumType = 0x0

	// RegisterPage42lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage42lock1FieldLocksEnumRead_only RegisterPage42lock1FieldLock_sEnumType = 0x1

	// RegisterPage42lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage42lock1FieldLocksEnumReserved RegisterPage42lock1FieldLock_sEnumType = 0x2

	// RegisterPage42lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage42lock1FieldLocksEnumInaccessible RegisterPage42lock1FieldLock_sEnumType = 0x3

	RegisterPage42lock1FieldLocksShift = 0
	RegisterPage42lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage42lock1Type) GetLocks() RegisterPage42lock1FieldLock_sEnumType {
	return RegisterPage42lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage42lock1FieldLocksMask) >> RegisterPage42lock1FieldLocksShift)
}

type RegisterPage42lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage42lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage42lock1FieldLocknsEnumRead_write RegisterPage42lock1FieldLock_nsEnumType = 0x0

	// RegisterPage42lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage42lock1FieldLocknsEnumRead_only RegisterPage42lock1FieldLock_nsEnumType = 0x1

	// RegisterPage42lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage42lock1FieldLocknsEnumReserved RegisterPage42lock1FieldLock_nsEnumType = 0x2

	// RegisterPage42lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage42lock1FieldLocknsEnumInaccessible RegisterPage42lock1FieldLock_nsEnumType = 0x3

	RegisterPage42lock1FieldLocknsShift = 2
	RegisterPage42lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage42lock1Type) GetLockns() RegisterPage42lock1FieldLock_nsEnumType {
	return RegisterPage42lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage42lock1FieldLocknsMask) >> RegisterPage42lock1FieldLocknsShift)
}

type RegisterPage42lock1FieldLock_blEnumType uint8

const (
	// RegisterPage42lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage42lock1FieldLockblEnumRead_write RegisterPage42lock1FieldLock_blEnumType = 0x0

	// RegisterPage42lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage42lock1FieldLockblEnumRead_only RegisterPage42lock1FieldLock_blEnumType = 0x1

	// RegisterPage42lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage42lock1FieldLockblEnumReserved RegisterPage42lock1FieldLock_blEnumType = 0x2

	// RegisterPage42lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage42lock1FieldLockblEnumInaccessible RegisterPage42lock1FieldLock_blEnumType = 0x3

	RegisterPage42lock1FieldLockblShift = 4
	RegisterPage42lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage42lock1Type) GetLockbl() RegisterPage42lock1FieldLock_blEnumType {
	return RegisterPage42lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage42lock1FieldLockblMask) >> RegisterPage42lock1FieldLockblShift)
}

const (
	RegisterPage42lock1FieldR1Shift = 8
	RegisterPage42lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage42lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage42lock1FieldR1Mask) >> RegisterPage42lock1FieldR1Shift)
}

const (
	RegisterPage42lock1FieldR2Shift = 16
	RegisterPage42lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage42lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage42lock1FieldR2Mask) >> RegisterPage42lock1FieldR2Shift)
}

// RegisterPage43lock0Type Lock configuration LSBs for page 43 (rows 0xac0 through 0xaff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage43lock0Type uint32

func (r *RegisterPage43lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage43lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage43lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage43lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage43lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage43lock0FieldKeywShift = 0
	RegisterPage43lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage43lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage43lock0FieldKeywMask) >> RegisterPage43lock0FieldKeywShift)
}

const (
	RegisterPage43lock0FieldKeyrShift = 3
	RegisterPage43lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage43lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage43lock0FieldKeyrMask) >> RegisterPage43lock0FieldKeyrShift)
}

type RegisterPage43lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage43lock0FieldNokeystateEnumRead_only    RegisterPage43lock0FieldNo_key_stateEnumType = false
	RegisterPage43lock0FieldNokeystateEnumInaccessible RegisterPage43lock0FieldNo_key_stateEnumType = true

	RegisterPage43lock0FieldNokeystateShift = 6
	RegisterPage43lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage43lock0Type) GetNokeystate() RegisterPage43lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage43lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage43lock0FieldR1Shift = 8
	RegisterPage43lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage43lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage43lock0FieldR1Mask) >> RegisterPage43lock0FieldR1Shift)
}

const (
	RegisterPage43lock0FieldR2Shift = 16
	RegisterPage43lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage43lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage43lock0FieldR2Mask) >> RegisterPage43lock0FieldR2Shift)
}

// RegisterPage43lock1Type Lock configuration MSBs for page 43 (rows 0xac0 through 0xaff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage43lock1Type uint32

func (r *RegisterPage43lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage43lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage43lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage43lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage43lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage43lock1FieldLock_sEnumType uint8

const (
	// RegisterPage43lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage43lock1FieldLocksEnumRead_write RegisterPage43lock1FieldLock_sEnumType = 0x0

	// RegisterPage43lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage43lock1FieldLocksEnumRead_only RegisterPage43lock1FieldLock_sEnumType = 0x1

	// RegisterPage43lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage43lock1FieldLocksEnumReserved RegisterPage43lock1FieldLock_sEnumType = 0x2

	// RegisterPage43lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage43lock1FieldLocksEnumInaccessible RegisterPage43lock1FieldLock_sEnumType = 0x3

	RegisterPage43lock1FieldLocksShift = 0
	RegisterPage43lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage43lock1Type) GetLocks() RegisterPage43lock1FieldLock_sEnumType {
	return RegisterPage43lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage43lock1FieldLocksMask) >> RegisterPage43lock1FieldLocksShift)
}

type RegisterPage43lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage43lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage43lock1FieldLocknsEnumRead_write RegisterPage43lock1FieldLock_nsEnumType = 0x0

	// RegisterPage43lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage43lock1FieldLocknsEnumRead_only RegisterPage43lock1FieldLock_nsEnumType = 0x1

	// RegisterPage43lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage43lock1FieldLocknsEnumReserved RegisterPage43lock1FieldLock_nsEnumType = 0x2

	// RegisterPage43lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage43lock1FieldLocknsEnumInaccessible RegisterPage43lock1FieldLock_nsEnumType = 0x3

	RegisterPage43lock1FieldLocknsShift = 2
	RegisterPage43lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage43lock1Type) GetLockns() RegisterPage43lock1FieldLock_nsEnumType {
	return RegisterPage43lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage43lock1FieldLocknsMask) >> RegisterPage43lock1FieldLocknsShift)
}

type RegisterPage43lock1FieldLock_blEnumType uint8

const (
	// RegisterPage43lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage43lock1FieldLockblEnumRead_write RegisterPage43lock1FieldLock_blEnumType = 0x0

	// RegisterPage43lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage43lock1FieldLockblEnumRead_only RegisterPage43lock1FieldLock_blEnumType = 0x1

	// RegisterPage43lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage43lock1FieldLockblEnumReserved RegisterPage43lock1FieldLock_blEnumType = 0x2

	// RegisterPage43lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage43lock1FieldLockblEnumInaccessible RegisterPage43lock1FieldLock_blEnumType = 0x3

	RegisterPage43lock1FieldLockblShift = 4
	RegisterPage43lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage43lock1Type) GetLockbl() RegisterPage43lock1FieldLock_blEnumType {
	return RegisterPage43lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage43lock1FieldLockblMask) >> RegisterPage43lock1FieldLockblShift)
}

const (
	RegisterPage43lock1FieldR1Shift = 8
	RegisterPage43lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage43lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage43lock1FieldR1Mask) >> RegisterPage43lock1FieldR1Shift)
}

const (
	RegisterPage43lock1FieldR2Shift = 16
	RegisterPage43lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage43lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage43lock1FieldR2Mask) >> RegisterPage43lock1FieldR2Shift)
}

// RegisterPage44lock0Type Lock configuration LSBs for page 44 (rows 0xb00 through 0xb3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage44lock0Type uint32

func (r *RegisterPage44lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage44lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage44lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage44lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage44lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage44lock0FieldKeywShift = 0
	RegisterPage44lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage44lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage44lock0FieldKeywMask) >> RegisterPage44lock0FieldKeywShift)
}

const (
	RegisterPage44lock0FieldKeyrShift = 3
	RegisterPage44lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage44lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage44lock0FieldKeyrMask) >> RegisterPage44lock0FieldKeyrShift)
}

type RegisterPage44lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage44lock0FieldNokeystateEnumRead_only    RegisterPage44lock0FieldNo_key_stateEnumType = false
	RegisterPage44lock0FieldNokeystateEnumInaccessible RegisterPage44lock0FieldNo_key_stateEnumType = true

	RegisterPage44lock0FieldNokeystateShift = 6
	RegisterPage44lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage44lock0Type) GetNokeystate() RegisterPage44lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage44lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage44lock0FieldR1Shift = 8
	RegisterPage44lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage44lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage44lock0FieldR1Mask) >> RegisterPage44lock0FieldR1Shift)
}

const (
	RegisterPage44lock0FieldR2Shift = 16
	RegisterPage44lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage44lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage44lock0FieldR2Mask) >> RegisterPage44lock0FieldR2Shift)
}

// RegisterPage44lock1Type Lock configuration MSBs for page 44 (rows 0xb00 through 0xb3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage44lock1Type uint32

func (r *RegisterPage44lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage44lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage44lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage44lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage44lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage44lock1FieldLock_sEnumType uint8

const (
	// RegisterPage44lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage44lock1FieldLocksEnumRead_write RegisterPage44lock1FieldLock_sEnumType = 0x0

	// RegisterPage44lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage44lock1FieldLocksEnumRead_only RegisterPage44lock1FieldLock_sEnumType = 0x1

	// RegisterPage44lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage44lock1FieldLocksEnumReserved RegisterPage44lock1FieldLock_sEnumType = 0x2

	// RegisterPage44lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage44lock1FieldLocksEnumInaccessible RegisterPage44lock1FieldLock_sEnumType = 0x3

	RegisterPage44lock1FieldLocksShift = 0
	RegisterPage44lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage44lock1Type) GetLocks() RegisterPage44lock1FieldLock_sEnumType {
	return RegisterPage44lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage44lock1FieldLocksMask) >> RegisterPage44lock1FieldLocksShift)
}

type RegisterPage44lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage44lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage44lock1FieldLocknsEnumRead_write RegisterPage44lock1FieldLock_nsEnumType = 0x0

	// RegisterPage44lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage44lock1FieldLocknsEnumRead_only RegisterPage44lock1FieldLock_nsEnumType = 0x1

	// RegisterPage44lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage44lock1FieldLocknsEnumReserved RegisterPage44lock1FieldLock_nsEnumType = 0x2

	// RegisterPage44lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage44lock1FieldLocknsEnumInaccessible RegisterPage44lock1FieldLock_nsEnumType = 0x3

	RegisterPage44lock1FieldLocknsShift = 2
	RegisterPage44lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage44lock1Type) GetLockns() RegisterPage44lock1FieldLock_nsEnumType {
	return RegisterPage44lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage44lock1FieldLocknsMask) >> RegisterPage44lock1FieldLocknsShift)
}

type RegisterPage44lock1FieldLock_blEnumType uint8

const (
	// RegisterPage44lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage44lock1FieldLockblEnumRead_write RegisterPage44lock1FieldLock_blEnumType = 0x0

	// RegisterPage44lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage44lock1FieldLockblEnumRead_only RegisterPage44lock1FieldLock_blEnumType = 0x1

	// RegisterPage44lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage44lock1FieldLockblEnumReserved RegisterPage44lock1FieldLock_blEnumType = 0x2

	// RegisterPage44lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage44lock1FieldLockblEnumInaccessible RegisterPage44lock1FieldLock_blEnumType = 0x3

	RegisterPage44lock1FieldLockblShift = 4
	RegisterPage44lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage44lock1Type) GetLockbl() RegisterPage44lock1FieldLock_blEnumType {
	return RegisterPage44lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage44lock1FieldLockblMask) >> RegisterPage44lock1FieldLockblShift)
}

const (
	RegisterPage44lock1FieldR1Shift = 8
	RegisterPage44lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage44lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage44lock1FieldR1Mask) >> RegisterPage44lock1FieldR1Shift)
}

const (
	RegisterPage44lock1FieldR2Shift = 16
	RegisterPage44lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage44lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage44lock1FieldR2Mask) >> RegisterPage44lock1FieldR2Shift)
}

// RegisterPage45lock0Type Lock configuration LSBs for page 45 (rows 0xb40 through 0xb7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage45lock0Type uint32

func (r *RegisterPage45lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage45lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage45lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage45lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage45lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage45lock0FieldKeywShift = 0
	RegisterPage45lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage45lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage45lock0FieldKeywMask) >> RegisterPage45lock0FieldKeywShift)
}

const (
	RegisterPage45lock0FieldKeyrShift = 3
	RegisterPage45lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage45lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage45lock0FieldKeyrMask) >> RegisterPage45lock0FieldKeyrShift)
}

type RegisterPage45lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage45lock0FieldNokeystateEnumRead_only    RegisterPage45lock0FieldNo_key_stateEnumType = false
	RegisterPage45lock0FieldNokeystateEnumInaccessible RegisterPage45lock0FieldNo_key_stateEnumType = true

	RegisterPage45lock0FieldNokeystateShift = 6
	RegisterPage45lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage45lock0Type) GetNokeystate() RegisterPage45lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage45lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage45lock0FieldR1Shift = 8
	RegisterPage45lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage45lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage45lock0FieldR1Mask) >> RegisterPage45lock0FieldR1Shift)
}

const (
	RegisterPage45lock0FieldR2Shift = 16
	RegisterPage45lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage45lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage45lock0FieldR2Mask) >> RegisterPage45lock0FieldR2Shift)
}

// RegisterPage45lock1Type Lock configuration MSBs for page 45 (rows 0xb40 through 0xb7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage45lock1Type uint32

func (r *RegisterPage45lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage45lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage45lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage45lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage45lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage45lock1FieldLock_sEnumType uint8

const (
	// RegisterPage45lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage45lock1FieldLocksEnumRead_write RegisterPage45lock1FieldLock_sEnumType = 0x0

	// RegisterPage45lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage45lock1FieldLocksEnumRead_only RegisterPage45lock1FieldLock_sEnumType = 0x1

	// RegisterPage45lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage45lock1FieldLocksEnumReserved RegisterPage45lock1FieldLock_sEnumType = 0x2

	// RegisterPage45lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage45lock1FieldLocksEnumInaccessible RegisterPage45lock1FieldLock_sEnumType = 0x3

	RegisterPage45lock1FieldLocksShift = 0
	RegisterPage45lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage45lock1Type) GetLocks() RegisterPage45lock1FieldLock_sEnumType {
	return RegisterPage45lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage45lock1FieldLocksMask) >> RegisterPage45lock1FieldLocksShift)
}

type RegisterPage45lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage45lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage45lock1FieldLocknsEnumRead_write RegisterPage45lock1FieldLock_nsEnumType = 0x0

	// RegisterPage45lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage45lock1FieldLocknsEnumRead_only RegisterPage45lock1FieldLock_nsEnumType = 0x1

	// RegisterPage45lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage45lock1FieldLocknsEnumReserved RegisterPage45lock1FieldLock_nsEnumType = 0x2

	// RegisterPage45lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage45lock1FieldLocknsEnumInaccessible RegisterPage45lock1FieldLock_nsEnumType = 0x3

	RegisterPage45lock1FieldLocknsShift = 2
	RegisterPage45lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage45lock1Type) GetLockns() RegisterPage45lock1FieldLock_nsEnumType {
	return RegisterPage45lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage45lock1FieldLocknsMask) >> RegisterPage45lock1FieldLocknsShift)
}

type RegisterPage45lock1FieldLock_blEnumType uint8

const (
	// RegisterPage45lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage45lock1FieldLockblEnumRead_write RegisterPage45lock1FieldLock_blEnumType = 0x0

	// RegisterPage45lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage45lock1FieldLockblEnumRead_only RegisterPage45lock1FieldLock_blEnumType = 0x1

	// RegisterPage45lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage45lock1FieldLockblEnumReserved RegisterPage45lock1FieldLock_blEnumType = 0x2

	// RegisterPage45lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage45lock1FieldLockblEnumInaccessible RegisterPage45lock1FieldLock_blEnumType = 0x3

	RegisterPage45lock1FieldLockblShift = 4
	RegisterPage45lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage45lock1Type) GetLockbl() RegisterPage45lock1FieldLock_blEnumType {
	return RegisterPage45lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage45lock1FieldLockblMask) >> RegisterPage45lock1FieldLockblShift)
}

const (
	RegisterPage45lock1FieldR1Shift = 8
	RegisterPage45lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage45lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage45lock1FieldR1Mask) >> RegisterPage45lock1FieldR1Shift)
}

const (
	RegisterPage45lock1FieldR2Shift = 16
	RegisterPage45lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage45lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage45lock1FieldR2Mask) >> RegisterPage45lock1FieldR2Shift)
}

// RegisterPage46lock0Type Lock configuration LSBs for page 46 (rows 0xb80 through 0xbbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage46lock0Type uint32

func (r *RegisterPage46lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage46lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage46lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage46lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage46lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage46lock0FieldKeywShift = 0
	RegisterPage46lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage46lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage46lock0FieldKeywMask) >> RegisterPage46lock0FieldKeywShift)
}

const (
	RegisterPage46lock0FieldKeyrShift = 3
	RegisterPage46lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage46lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage46lock0FieldKeyrMask) >> RegisterPage46lock0FieldKeyrShift)
}

type RegisterPage46lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage46lock0FieldNokeystateEnumRead_only    RegisterPage46lock0FieldNo_key_stateEnumType = false
	RegisterPage46lock0FieldNokeystateEnumInaccessible RegisterPage46lock0FieldNo_key_stateEnumType = true

	RegisterPage46lock0FieldNokeystateShift = 6
	RegisterPage46lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage46lock0Type) GetNokeystate() RegisterPage46lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage46lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage46lock0FieldR1Shift = 8
	RegisterPage46lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage46lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage46lock0FieldR1Mask) >> RegisterPage46lock0FieldR1Shift)
}

const (
	RegisterPage46lock0FieldR2Shift = 16
	RegisterPage46lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage46lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage46lock0FieldR2Mask) >> RegisterPage46lock0FieldR2Shift)
}

// RegisterPage46lock1Type Lock configuration MSBs for page 46 (rows 0xb80 through 0xbbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage46lock1Type uint32

func (r *RegisterPage46lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage46lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage46lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage46lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage46lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage46lock1FieldLock_sEnumType uint8

const (
	// RegisterPage46lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage46lock1FieldLocksEnumRead_write RegisterPage46lock1FieldLock_sEnumType = 0x0

	// RegisterPage46lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage46lock1FieldLocksEnumRead_only RegisterPage46lock1FieldLock_sEnumType = 0x1

	// RegisterPage46lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage46lock1FieldLocksEnumReserved RegisterPage46lock1FieldLock_sEnumType = 0x2

	// RegisterPage46lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage46lock1FieldLocksEnumInaccessible RegisterPage46lock1FieldLock_sEnumType = 0x3

	RegisterPage46lock1FieldLocksShift = 0
	RegisterPage46lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage46lock1Type) GetLocks() RegisterPage46lock1FieldLock_sEnumType {
	return RegisterPage46lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage46lock1FieldLocksMask) >> RegisterPage46lock1FieldLocksShift)
}

type RegisterPage46lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage46lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage46lock1FieldLocknsEnumRead_write RegisterPage46lock1FieldLock_nsEnumType = 0x0

	// RegisterPage46lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage46lock1FieldLocknsEnumRead_only RegisterPage46lock1FieldLock_nsEnumType = 0x1

	// RegisterPage46lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage46lock1FieldLocknsEnumReserved RegisterPage46lock1FieldLock_nsEnumType = 0x2

	// RegisterPage46lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage46lock1FieldLocknsEnumInaccessible RegisterPage46lock1FieldLock_nsEnumType = 0x3

	RegisterPage46lock1FieldLocknsShift = 2
	RegisterPage46lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage46lock1Type) GetLockns() RegisterPage46lock1FieldLock_nsEnumType {
	return RegisterPage46lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage46lock1FieldLocknsMask) >> RegisterPage46lock1FieldLocknsShift)
}

type RegisterPage46lock1FieldLock_blEnumType uint8

const (
	// RegisterPage46lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage46lock1FieldLockblEnumRead_write RegisterPage46lock1FieldLock_blEnumType = 0x0

	// RegisterPage46lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage46lock1FieldLockblEnumRead_only RegisterPage46lock1FieldLock_blEnumType = 0x1

	// RegisterPage46lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage46lock1FieldLockblEnumReserved RegisterPage46lock1FieldLock_blEnumType = 0x2

	// RegisterPage46lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage46lock1FieldLockblEnumInaccessible RegisterPage46lock1FieldLock_blEnumType = 0x3

	RegisterPage46lock1FieldLockblShift = 4
	RegisterPage46lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage46lock1Type) GetLockbl() RegisterPage46lock1FieldLock_blEnumType {
	return RegisterPage46lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage46lock1FieldLockblMask) >> RegisterPage46lock1FieldLockblShift)
}

const (
	RegisterPage46lock1FieldR1Shift = 8
	RegisterPage46lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage46lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage46lock1FieldR1Mask) >> RegisterPage46lock1FieldR1Shift)
}

const (
	RegisterPage46lock1FieldR2Shift = 16
	RegisterPage46lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage46lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage46lock1FieldR2Mask) >> RegisterPage46lock1FieldR2Shift)
}

// RegisterPage47lock0Type Lock configuration LSBs for page 47 (rows 0xbc0 through 0xbff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage47lock0Type uint32

func (r *RegisterPage47lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage47lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage47lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage47lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage47lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage47lock0FieldKeywShift = 0
	RegisterPage47lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage47lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage47lock0FieldKeywMask) >> RegisterPage47lock0FieldKeywShift)
}

const (
	RegisterPage47lock0FieldKeyrShift = 3
	RegisterPage47lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage47lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage47lock0FieldKeyrMask) >> RegisterPage47lock0FieldKeyrShift)
}

type RegisterPage47lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage47lock0FieldNokeystateEnumRead_only    RegisterPage47lock0FieldNo_key_stateEnumType = false
	RegisterPage47lock0FieldNokeystateEnumInaccessible RegisterPage47lock0FieldNo_key_stateEnumType = true

	RegisterPage47lock0FieldNokeystateShift = 6
	RegisterPage47lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage47lock0Type) GetNokeystate() RegisterPage47lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage47lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage47lock0FieldR1Shift = 8
	RegisterPage47lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage47lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage47lock0FieldR1Mask) >> RegisterPage47lock0FieldR1Shift)
}

const (
	RegisterPage47lock0FieldR2Shift = 16
	RegisterPage47lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage47lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage47lock0FieldR2Mask) >> RegisterPage47lock0FieldR2Shift)
}

// RegisterPage47lock1Type Lock configuration MSBs for page 47 (rows 0xbc0 through 0xbff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage47lock1Type uint32

func (r *RegisterPage47lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage47lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage47lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage47lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage47lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage47lock1FieldLock_sEnumType uint8

const (
	// RegisterPage47lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage47lock1FieldLocksEnumRead_write RegisterPage47lock1FieldLock_sEnumType = 0x0

	// RegisterPage47lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage47lock1FieldLocksEnumRead_only RegisterPage47lock1FieldLock_sEnumType = 0x1

	// RegisterPage47lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage47lock1FieldLocksEnumReserved RegisterPage47lock1FieldLock_sEnumType = 0x2

	// RegisterPage47lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage47lock1FieldLocksEnumInaccessible RegisterPage47lock1FieldLock_sEnumType = 0x3

	RegisterPage47lock1FieldLocksShift = 0
	RegisterPage47lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage47lock1Type) GetLocks() RegisterPage47lock1FieldLock_sEnumType {
	return RegisterPage47lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage47lock1FieldLocksMask) >> RegisterPage47lock1FieldLocksShift)
}

type RegisterPage47lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage47lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage47lock1FieldLocknsEnumRead_write RegisterPage47lock1FieldLock_nsEnumType = 0x0

	// RegisterPage47lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage47lock1FieldLocknsEnumRead_only RegisterPage47lock1FieldLock_nsEnumType = 0x1

	// RegisterPage47lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage47lock1FieldLocknsEnumReserved RegisterPage47lock1FieldLock_nsEnumType = 0x2

	// RegisterPage47lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage47lock1FieldLocknsEnumInaccessible RegisterPage47lock1FieldLock_nsEnumType = 0x3

	RegisterPage47lock1FieldLocknsShift = 2
	RegisterPage47lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage47lock1Type) GetLockns() RegisterPage47lock1FieldLock_nsEnumType {
	return RegisterPage47lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage47lock1FieldLocknsMask) >> RegisterPage47lock1FieldLocknsShift)
}

type RegisterPage47lock1FieldLock_blEnumType uint8

const (
	// RegisterPage47lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage47lock1FieldLockblEnumRead_write RegisterPage47lock1FieldLock_blEnumType = 0x0

	// RegisterPage47lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage47lock1FieldLockblEnumRead_only RegisterPage47lock1FieldLock_blEnumType = 0x1

	// RegisterPage47lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage47lock1FieldLockblEnumReserved RegisterPage47lock1FieldLock_blEnumType = 0x2

	// RegisterPage47lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage47lock1FieldLockblEnumInaccessible RegisterPage47lock1FieldLock_blEnumType = 0x3

	RegisterPage47lock1FieldLockblShift = 4
	RegisterPage47lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage47lock1Type) GetLockbl() RegisterPage47lock1FieldLock_blEnumType {
	return RegisterPage47lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage47lock1FieldLockblMask) >> RegisterPage47lock1FieldLockblShift)
}

const (
	RegisterPage47lock1FieldR1Shift = 8
	RegisterPage47lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage47lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage47lock1FieldR1Mask) >> RegisterPage47lock1FieldR1Shift)
}

const (
	RegisterPage47lock1FieldR2Shift = 16
	RegisterPage47lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage47lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage47lock1FieldR2Mask) >> RegisterPage47lock1FieldR2Shift)
}

// RegisterPage48lock0Type Lock configuration LSBs for page 48 (rows 0xc00 through 0xc3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage48lock0Type uint32

func (r *RegisterPage48lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage48lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage48lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage48lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage48lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage48lock0FieldKeywShift = 0
	RegisterPage48lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage48lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage48lock0FieldKeywMask) >> RegisterPage48lock0FieldKeywShift)
}

const (
	RegisterPage48lock0FieldKeyrShift = 3
	RegisterPage48lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage48lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage48lock0FieldKeyrMask) >> RegisterPage48lock0FieldKeyrShift)
}

type RegisterPage48lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage48lock0FieldNokeystateEnumRead_only    RegisterPage48lock0FieldNo_key_stateEnumType = false
	RegisterPage48lock0FieldNokeystateEnumInaccessible RegisterPage48lock0FieldNo_key_stateEnumType = true

	RegisterPage48lock0FieldNokeystateShift = 6
	RegisterPage48lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage48lock0Type) GetNokeystate() RegisterPage48lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage48lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage48lock0FieldR1Shift = 8
	RegisterPage48lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage48lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage48lock0FieldR1Mask) >> RegisterPage48lock0FieldR1Shift)
}

const (
	RegisterPage48lock0FieldR2Shift = 16
	RegisterPage48lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage48lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage48lock0FieldR2Mask) >> RegisterPage48lock0FieldR2Shift)
}

// RegisterPage48lock1Type Lock configuration MSBs for page 48 (rows 0xc00 through 0xc3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage48lock1Type uint32

func (r *RegisterPage48lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage48lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage48lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage48lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage48lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage48lock1FieldLock_sEnumType uint8

const (
	// RegisterPage48lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage48lock1FieldLocksEnumRead_write RegisterPage48lock1FieldLock_sEnumType = 0x0

	// RegisterPage48lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage48lock1FieldLocksEnumRead_only RegisterPage48lock1FieldLock_sEnumType = 0x1

	// RegisterPage48lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage48lock1FieldLocksEnumReserved RegisterPage48lock1FieldLock_sEnumType = 0x2

	// RegisterPage48lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage48lock1FieldLocksEnumInaccessible RegisterPage48lock1FieldLock_sEnumType = 0x3

	RegisterPage48lock1FieldLocksShift = 0
	RegisterPage48lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage48lock1Type) GetLocks() RegisterPage48lock1FieldLock_sEnumType {
	return RegisterPage48lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage48lock1FieldLocksMask) >> RegisterPage48lock1FieldLocksShift)
}

type RegisterPage48lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage48lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage48lock1FieldLocknsEnumRead_write RegisterPage48lock1FieldLock_nsEnumType = 0x0

	// RegisterPage48lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage48lock1FieldLocknsEnumRead_only RegisterPage48lock1FieldLock_nsEnumType = 0x1

	// RegisterPage48lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage48lock1FieldLocknsEnumReserved RegisterPage48lock1FieldLock_nsEnumType = 0x2

	// RegisterPage48lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage48lock1FieldLocknsEnumInaccessible RegisterPage48lock1FieldLock_nsEnumType = 0x3

	RegisterPage48lock1FieldLocknsShift = 2
	RegisterPage48lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage48lock1Type) GetLockns() RegisterPage48lock1FieldLock_nsEnumType {
	return RegisterPage48lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage48lock1FieldLocknsMask) >> RegisterPage48lock1FieldLocknsShift)
}

type RegisterPage48lock1FieldLock_blEnumType uint8

const (
	// RegisterPage48lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage48lock1FieldLockblEnumRead_write RegisterPage48lock1FieldLock_blEnumType = 0x0

	// RegisterPage48lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage48lock1FieldLockblEnumRead_only RegisterPage48lock1FieldLock_blEnumType = 0x1

	// RegisterPage48lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage48lock1FieldLockblEnumReserved RegisterPage48lock1FieldLock_blEnumType = 0x2

	// RegisterPage48lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage48lock1FieldLockblEnumInaccessible RegisterPage48lock1FieldLock_blEnumType = 0x3

	RegisterPage48lock1FieldLockblShift = 4
	RegisterPage48lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage48lock1Type) GetLockbl() RegisterPage48lock1FieldLock_blEnumType {
	return RegisterPage48lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage48lock1FieldLockblMask) >> RegisterPage48lock1FieldLockblShift)
}

const (
	RegisterPage48lock1FieldR1Shift = 8
	RegisterPage48lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage48lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage48lock1FieldR1Mask) >> RegisterPage48lock1FieldR1Shift)
}

const (
	RegisterPage48lock1FieldR2Shift = 16
	RegisterPage48lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage48lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage48lock1FieldR2Mask) >> RegisterPage48lock1FieldR2Shift)
}

// RegisterPage49lock0Type Lock configuration LSBs for page 49 (rows 0xc40 through 0xc7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage49lock0Type uint32

func (r *RegisterPage49lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage49lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage49lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage49lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage49lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage49lock0FieldKeywShift = 0
	RegisterPage49lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage49lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage49lock0FieldKeywMask) >> RegisterPage49lock0FieldKeywShift)
}

const (
	RegisterPage49lock0FieldKeyrShift = 3
	RegisterPage49lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage49lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage49lock0FieldKeyrMask) >> RegisterPage49lock0FieldKeyrShift)
}

type RegisterPage49lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage49lock0FieldNokeystateEnumRead_only    RegisterPage49lock0FieldNo_key_stateEnumType = false
	RegisterPage49lock0FieldNokeystateEnumInaccessible RegisterPage49lock0FieldNo_key_stateEnumType = true

	RegisterPage49lock0FieldNokeystateShift = 6
	RegisterPage49lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage49lock0Type) GetNokeystate() RegisterPage49lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage49lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage49lock0FieldR1Shift = 8
	RegisterPage49lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage49lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage49lock0FieldR1Mask) >> RegisterPage49lock0FieldR1Shift)
}

const (
	RegisterPage49lock0FieldR2Shift = 16
	RegisterPage49lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage49lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage49lock0FieldR2Mask) >> RegisterPage49lock0FieldR2Shift)
}

// RegisterPage49lock1Type Lock configuration MSBs for page 49 (rows 0xc40 through 0xc7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage49lock1Type uint32

func (r *RegisterPage49lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage49lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage49lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage49lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage49lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage49lock1FieldLock_sEnumType uint8

const (
	// RegisterPage49lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage49lock1FieldLocksEnumRead_write RegisterPage49lock1FieldLock_sEnumType = 0x0

	// RegisterPage49lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage49lock1FieldLocksEnumRead_only RegisterPage49lock1FieldLock_sEnumType = 0x1

	// RegisterPage49lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage49lock1FieldLocksEnumReserved RegisterPage49lock1FieldLock_sEnumType = 0x2

	// RegisterPage49lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage49lock1FieldLocksEnumInaccessible RegisterPage49lock1FieldLock_sEnumType = 0x3

	RegisterPage49lock1FieldLocksShift = 0
	RegisterPage49lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage49lock1Type) GetLocks() RegisterPage49lock1FieldLock_sEnumType {
	return RegisterPage49lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage49lock1FieldLocksMask) >> RegisterPage49lock1FieldLocksShift)
}

type RegisterPage49lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage49lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage49lock1FieldLocknsEnumRead_write RegisterPage49lock1FieldLock_nsEnumType = 0x0

	// RegisterPage49lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage49lock1FieldLocknsEnumRead_only RegisterPage49lock1FieldLock_nsEnumType = 0x1

	// RegisterPage49lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage49lock1FieldLocknsEnumReserved RegisterPage49lock1FieldLock_nsEnumType = 0x2

	// RegisterPage49lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage49lock1FieldLocknsEnumInaccessible RegisterPage49lock1FieldLock_nsEnumType = 0x3

	RegisterPage49lock1FieldLocknsShift = 2
	RegisterPage49lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage49lock1Type) GetLockns() RegisterPage49lock1FieldLock_nsEnumType {
	return RegisterPage49lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage49lock1FieldLocknsMask) >> RegisterPage49lock1FieldLocknsShift)
}

type RegisterPage49lock1FieldLock_blEnumType uint8

const (
	// RegisterPage49lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage49lock1FieldLockblEnumRead_write RegisterPage49lock1FieldLock_blEnumType = 0x0

	// RegisterPage49lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage49lock1FieldLockblEnumRead_only RegisterPage49lock1FieldLock_blEnumType = 0x1

	// RegisterPage49lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage49lock1FieldLockblEnumReserved RegisterPage49lock1FieldLock_blEnumType = 0x2

	// RegisterPage49lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage49lock1FieldLockblEnumInaccessible RegisterPage49lock1FieldLock_blEnumType = 0x3

	RegisterPage49lock1FieldLockblShift = 4
	RegisterPage49lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage49lock1Type) GetLockbl() RegisterPage49lock1FieldLock_blEnumType {
	return RegisterPage49lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage49lock1FieldLockblMask) >> RegisterPage49lock1FieldLockblShift)
}

const (
	RegisterPage49lock1FieldR1Shift = 8
	RegisterPage49lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage49lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage49lock1FieldR1Mask) >> RegisterPage49lock1FieldR1Shift)
}

const (
	RegisterPage49lock1FieldR2Shift = 16
	RegisterPage49lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage49lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage49lock1FieldR2Mask) >> RegisterPage49lock1FieldR2Shift)
}

// RegisterPage50lock0Type Lock configuration LSBs for page 50 (rows 0xc80 through 0xcbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage50lock0Type uint32

func (r *RegisterPage50lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage50lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage50lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage50lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage50lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage50lock0FieldKeywShift = 0
	RegisterPage50lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage50lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage50lock0FieldKeywMask) >> RegisterPage50lock0FieldKeywShift)
}

const (
	RegisterPage50lock0FieldKeyrShift = 3
	RegisterPage50lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage50lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage50lock0FieldKeyrMask) >> RegisterPage50lock0FieldKeyrShift)
}

type RegisterPage50lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage50lock0FieldNokeystateEnumRead_only    RegisterPage50lock0FieldNo_key_stateEnumType = false
	RegisterPage50lock0FieldNokeystateEnumInaccessible RegisterPage50lock0FieldNo_key_stateEnumType = true

	RegisterPage50lock0FieldNokeystateShift = 6
	RegisterPage50lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage50lock0Type) GetNokeystate() RegisterPage50lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage50lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage50lock0FieldR1Shift = 8
	RegisterPage50lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage50lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage50lock0FieldR1Mask) >> RegisterPage50lock0FieldR1Shift)
}

const (
	RegisterPage50lock0FieldR2Shift = 16
	RegisterPage50lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage50lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage50lock0FieldR2Mask) >> RegisterPage50lock0FieldR2Shift)
}

// RegisterPage50lock1Type Lock configuration MSBs for page 50 (rows 0xc80 through 0xcbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage50lock1Type uint32

func (r *RegisterPage50lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage50lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage50lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage50lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage50lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage50lock1FieldLock_sEnumType uint8

const (
	// RegisterPage50lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage50lock1FieldLocksEnumRead_write RegisterPage50lock1FieldLock_sEnumType = 0x0

	// RegisterPage50lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage50lock1FieldLocksEnumRead_only RegisterPage50lock1FieldLock_sEnumType = 0x1

	// RegisterPage50lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage50lock1FieldLocksEnumReserved RegisterPage50lock1FieldLock_sEnumType = 0x2

	// RegisterPage50lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage50lock1FieldLocksEnumInaccessible RegisterPage50lock1FieldLock_sEnumType = 0x3

	RegisterPage50lock1FieldLocksShift = 0
	RegisterPage50lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage50lock1Type) GetLocks() RegisterPage50lock1FieldLock_sEnumType {
	return RegisterPage50lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage50lock1FieldLocksMask) >> RegisterPage50lock1FieldLocksShift)
}

type RegisterPage50lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage50lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage50lock1FieldLocknsEnumRead_write RegisterPage50lock1FieldLock_nsEnumType = 0x0

	// RegisterPage50lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage50lock1FieldLocknsEnumRead_only RegisterPage50lock1FieldLock_nsEnumType = 0x1

	// RegisterPage50lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage50lock1FieldLocknsEnumReserved RegisterPage50lock1FieldLock_nsEnumType = 0x2

	// RegisterPage50lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage50lock1FieldLocknsEnumInaccessible RegisterPage50lock1FieldLock_nsEnumType = 0x3

	RegisterPage50lock1FieldLocknsShift = 2
	RegisterPage50lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage50lock1Type) GetLockns() RegisterPage50lock1FieldLock_nsEnumType {
	return RegisterPage50lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage50lock1FieldLocknsMask) >> RegisterPage50lock1FieldLocknsShift)
}

type RegisterPage50lock1FieldLock_blEnumType uint8

const (
	// RegisterPage50lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage50lock1FieldLockblEnumRead_write RegisterPage50lock1FieldLock_blEnumType = 0x0

	// RegisterPage50lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage50lock1FieldLockblEnumRead_only RegisterPage50lock1FieldLock_blEnumType = 0x1

	// RegisterPage50lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage50lock1FieldLockblEnumReserved RegisterPage50lock1FieldLock_blEnumType = 0x2

	// RegisterPage50lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage50lock1FieldLockblEnumInaccessible RegisterPage50lock1FieldLock_blEnumType = 0x3

	RegisterPage50lock1FieldLockblShift = 4
	RegisterPage50lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage50lock1Type) GetLockbl() RegisterPage50lock1FieldLock_blEnumType {
	return RegisterPage50lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage50lock1FieldLockblMask) >> RegisterPage50lock1FieldLockblShift)
}

const (
	RegisterPage50lock1FieldR1Shift = 8
	RegisterPage50lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage50lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage50lock1FieldR1Mask) >> RegisterPage50lock1FieldR1Shift)
}

const (
	RegisterPage50lock1FieldR2Shift = 16
	RegisterPage50lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage50lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage50lock1FieldR2Mask) >> RegisterPage50lock1FieldR2Shift)
}

// RegisterPage51lock0Type Lock configuration LSBs for page 51 (rows 0xcc0 through 0xcff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage51lock0Type uint32

func (r *RegisterPage51lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage51lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage51lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage51lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage51lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage51lock0FieldKeywShift = 0
	RegisterPage51lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage51lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage51lock0FieldKeywMask) >> RegisterPage51lock0FieldKeywShift)
}

const (
	RegisterPage51lock0FieldKeyrShift = 3
	RegisterPage51lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage51lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage51lock0FieldKeyrMask) >> RegisterPage51lock0FieldKeyrShift)
}

type RegisterPage51lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage51lock0FieldNokeystateEnumRead_only    RegisterPage51lock0FieldNo_key_stateEnumType = false
	RegisterPage51lock0FieldNokeystateEnumInaccessible RegisterPage51lock0FieldNo_key_stateEnumType = true

	RegisterPage51lock0FieldNokeystateShift = 6
	RegisterPage51lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage51lock0Type) GetNokeystate() RegisterPage51lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage51lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage51lock0FieldR1Shift = 8
	RegisterPage51lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage51lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage51lock0FieldR1Mask) >> RegisterPage51lock0FieldR1Shift)
}

const (
	RegisterPage51lock0FieldR2Shift = 16
	RegisterPage51lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage51lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage51lock0FieldR2Mask) >> RegisterPage51lock0FieldR2Shift)
}

// RegisterPage51lock1Type Lock configuration MSBs for page 51 (rows 0xcc0 through 0xcff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage51lock1Type uint32

func (r *RegisterPage51lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage51lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage51lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage51lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage51lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage51lock1FieldLock_sEnumType uint8

const (
	// RegisterPage51lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage51lock1FieldLocksEnumRead_write RegisterPage51lock1FieldLock_sEnumType = 0x0

	// RegisterPage51lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage51lock1FieldLocksEnumRead_only RegisterPage51lock1FieldLock_sEnumType = 0x1

	// RegisterPage51lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage51lock1FieldLocksEnumReserved RegisterPage51lock1FieldLock_sEnumType = 0x2

	// RegisterPage51lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage51lock1FieldLocksEnumInaccessible RegisterPage51lock1FieldLock_sEnumType = 0x3

	RegisterPage51lock1FieldLocksShift = 0
	RegisterPage51lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage51lock1Type) GetLocks() RegisterPage51lock1FieldLock_sEnumType {
	return RegisterPage51lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage51lock1FieldLocksMask) >> RegisterPage51lock1FieldLocksShift)
}

type RegisterPage51lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage51lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage51lock1FieldLocknsEnumRead_write RegisterPage51lock1FieldLock_nsEnumType = 0x0

	// RegisterPage51lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage51lock1FieldLocknsEnumRead_only RegisterPage51lock1FieldLock_nsEnumType = 0x1

	// RegisterPage51lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage51lock1FieldLocknsEnumReserved RegisterPage51lock1FieldLock_nsEnumType = 0x2

	// RegisterPage51lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage51lock1FieldLocknsEnumInaccessible RegisterPage51lock1FieldLock_nsEnumType = 0x3

	RegisterPage51lock1FieldLocknsShift = 2
	RegisterPage51lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage51lock1Type) GetLockns() RegisterPage51lock1FieldLock_nsEnumType {
	return RegisterPage51lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage51lock1FieldLocknsMask) >> RegisterPage51lock1FieldLocknsShift)
}

type RegisterPage51lock1FieldLock_blEnumType uint8

const (
	// RegisterPage51lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage51lock1FieldLockblEnumRead_write RegisterPage51lock1FieldLock_blEnumType = 0x0

	// RegisterPage51lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage51lock1FieldLockblEnumRead_only RegisterPage51lock1FieldLock_blEnumType = 0x1

	// RegisterPage51lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage51lock1FieldLockblEnumReserved RegisterPage51lock1FieldLock_blEnumType = 0x2

	// RegisterPage51lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage51lock1FieldLockblEnumInaccessible RegisterPage51lock1FieldLock_blEnumType = 0x3

	RegisterPage51lock1FieldLockblShift = 4
	RegisterPage51lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage51lock1Type) GetLockbl() RegisterPage51lock1FieldLock_blEnumType {
	return RegisterPage51lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage51lock1FieldLockblMask) >> RegisterPage51lock1FieldLockblShift)
}

const (
	RegisterPage51lock1FieldR1Shift = 8
	RegisterPage51lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage51lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage51lock1FieldR1Mask) >> RegisterPage51lock1FieldR1Shift)
}

const (
	RegisterPage51lock1FieldR2Shift = 16
	RegisterPage51lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage51lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage51lock1FieldR2Mask) >> RegisterPage51lock1FieldR2Shift)
}

// RegisterPage52lock0Type Lock configuration LSBs for page 52 (rows 0xd00 through 0xd3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage52lock0Type uint32

func (r *RegisterPage52lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage52lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage52lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage52lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage52lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage52lock0FieldKeywShift = 0
	RegisterPage52lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage52lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage52lock0FieldKeywMask) >> RegisterPage52lock0FieldKeywShift)
}

const (
	RegisterPage52lock0FieldKeyrShift = 3
	RegisterPage52lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage52lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage52lock0FieldKeyrMask) >> RegisterPage52lock0FieldKeyrShift)
}

type RegisterPage52lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage52lock0FieldNokeystateEnumRead_only    RegisterPage52lock0FieldNo_key_stateEnumType = false
	RegisterPage52lock0FieldNokeystateEnumInaccessible RegisterPage52lock0FieldNo_key_stateEnumType = true

	RegisterPage52lock0FieldNokeystateShift = 6
	RegisterPage52lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage52lock0Type) GetNokeystate() RegisterPage52lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage52lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage52lock0FieldR1Shift = 8
	RegisterPage52lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage52lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage52lock0FieldR1Mask) >> RegisterPage52lock0FieldR1Shift)
}

const (
	RegisterPage52lock0FieldR2Shift = 16
	RegisterPage52lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage52lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage52lock0FieldR2Mask) >> RegisterPage52lock0FieldR2Shift)
}

// RegisterPage52lock1Type Lock configuration MSBs for page 52 (rows 0xd00 through 0xd3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage52lock1Type uint32

func (r *RegisterPage52lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage52lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage52lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage52lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage52lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage52lock1FieldLock_sEnumType uint8

const (
	// RegisterPage52lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage52lock1FieldLocksEnumRead_write RegisterPage52lock1FieldLock_sEnumType = 0x0

	// RegisterPage52lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage52lock1FieldLocksEnumRead_only RegisterPage52lock1FieldLock_sEnumType = 0x1

	// RegisterPage52lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage52lock1FieldLocksEnumReserved RegisterPage52lock1FieldLock_sEnumType = 0x2

	// RegisterPage52lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage52lock1FieldLocksEnumInaccessible RegisterPage52lock1FieldLock_sEnumType = 0x3

	RegisterPage52lock1FieldLocksShift = 0
	RegisterPage52lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage52lock1Type) GetLocks() RegisterPage52lock1FieldLock_sEnumType {
	return RegisterPage52lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage52lock1FieldLocksMask) >> RegisterPage52lock1FieldLocksShift)
}

type RegisterPage52lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage52lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage52lock1FieldLocknsEnumRead_write RegisterPage52lock1FieldLock_nsEnumType = 0x0

	// RegisterPage52lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage52lock1FieldLocknsEnumRead_only RegisterPage52lock1FieldLock_nsEnumType = 0x1

	// RegisterPage52lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage52lock1FieldLocknsEnumReserved RegisterPage52lock1FieldLock_nsEnumType = 0x2

	// RegisterPage52lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage52lock1FieldLocknsEnumInaccessible RegisterPage52lock1FieldLock_nsEnumType = 0x3

	RegisterPage52lock1FieldLocknsShift = 2
	RegisterPage52lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage52lock1Type) GetLockns() RegisterPage52lock1FieldLock_nsEnumType {
	return RegisterPage52lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage52lock1FieldLocknsMask) >> RegisterPage52lock1FieldLocknsShift)
}

type RegisterPage52lock1FieldLock_blEnumType uint8

const (
	// RegisterPage52lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage52lock1FieldLockblEnumRead_write RegisterPage52lock1FieldLock_blEnumType = 0x0

	// RegisterPage52lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage52lock1FieldLockblEnumRead_only RegisterPage52lock1FieldLock_blEnumType = 0x1

	// RegisterPage52lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage52lock1FieldLockblEnumReserved RegisterPage52lock1FieldLock_blEnumType = 0x2

	// RegisterPage52lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage52lock1FieldLockblEnumInaccessible RegisterPage52lock1FieldLock_blEnumType = 0x3

	RegisterPage52lock1FieldLockblShift = 4
	RegisterPage52lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage52lock1Type) GetLockbl() RegisterPage52lock1FieldLock_blEnumType {
	return RegisterPage52lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage52lock1FieldLockblMask) >> RegisterPage52lock1FieldLockblShift)
}

const (
	RegisterPage52lock1FieldR1Shift = 8
	RegisterPage52lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage52lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage52lock1FieldR1Mask) >> RegisterPage52lock1FieldR1Shift)
}

const (
	RegisterPage52lock1FieldR2Shift = 16
	RegisterPage52lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage52lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage52lock1FieldR2Mask) >> RegisterPage52lock1FieldR2Shift)
}

// RegisterPage53lock0Type Lock configuration LSBs for page 53 (rows 0xd40 through 0xd7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage53lock0Type uint32

func (r *RegisterPage53lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage53lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage53lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage53lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage53lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage53lock0FieldKeywShift = 0
	RegisterPage53lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage53lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage53lock0FieldKeywMask) >> RegisterPage53lock0FieldKeywShift)
}

const (
	RegisterPage53lock0FieldKeyrShift = 3
	RegisterPage53lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage53lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage53lock0FieldKeyrMask) >> RegisterPage53lock0FieldKeyrShift)
}

type RegisterPage53lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage53lock0FieldNokeystateEnumRead_only    RegisterPage53lock0FieldNo_key_stateEnumType = false
	RegisterPage53lock0FieldNokeystateEnumInaccessible RegisterPage53lock0FieldNo_key_stateEnumType = true

	RegisterPage53lock0FieldNokeystateShift = 6
	RegisterPage53lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage53lock0Type) GetNokeystate() RegisterPage53lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage53lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage53lock0FieldR1Shift = 8
	RegisterPage53lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage53lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage53lock0FieldR1Mask) >> RegisterPage53lock0FieldR1Shift)
}

const (
	RegisterPage53lock0FieldR2Shift = 16
	RegisterPage53lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage53lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage53lock0FieldR2Mask) >> RegisterPage53lock0FieldR2Shift)
}

// RegisterPage53lock1Type Lock configuration MSBs for page 53 (rows 0xd40 through 0xd7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage53lock1Type uint32

func (r *RegisterPage53lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage53lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage53lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage53lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage53lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage53lock1FieldLock_sEnumType uint8

const (
	// RegisterPage53lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage53lock1FieldLocksEnumRead_write RegisterPage53lock1FieldLock_sEnumType = 0x0

	// RegisterPage53lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage53lock1FieldLocksEnumRead_only RegisterPage53lock1FieldLock_sEnumType = 0x1

	// RegisterPage53lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage53lock1FieldLocksEnumReserved RegisterPage53lock1FieldLock_sEnumType = 0x2

	// RegisterPage53lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage53lock1FieldLocksEnumInaccessible RegisterPage53lock1FieldLock_sEnumType = 0x3

	RegisterPage53lock1FieldLocksShift = 0
	RegisterPage53lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage53lock1Type) GetLocks() RegisterPage53lock1FieldLock_sEnumType {
	return RegisterPage53lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage53lock1FieldLocksMask) >> RegisterPage53lock1FieldLocksShift)
}

type RegisterPage53lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage53lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage53lock1FieldLocknsEnumRead_write RegisterPage53lock1FieldLock_nsEnumType = 0x0

	// RegisterPage53lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage53lock1FieldLocknsEnumRead_only RegisterPage53lock1FieldLock_nsEnumType = 0x1

	// RegisterPage53lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage53lock1FieldLocknsEnumReserved RegisterPage53lock1FieldLock_nsEnumType = 0x2

	// RegisterPage53lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage53lock1FieldLocknsEnumInaccessible RegisterPage53lock1FieldLock_nsEnumType = 0x3

	RegisterPage53lock1FieldLocknsShift = 2
	RegisterPage53lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage53lock1Type) GetLockns() RegisterPage53lock1FieldLock_nsEnumType {
	return RegisterPage53lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage53lock1FieldLocknsMask) >> RegisterPage53lock1FieldLocknsShift)
}

type RegisterPage53lock1FieldLock_blEnumType uint8

const (
	// RegisterPage53lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage53lock1FieldLockblEnumRead_write RegisterPage53lock1FieldLock_blEnumType = 0x0

	// RegisterPage53lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage53lock1FieldLockblEnumRead_only RegisterPage53lock1FieldLock_blEnumType = 0x1

	// RegisterPage53lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage53lock1FieldLockblEnumReserved RegisterPage53lock1FieldLock_blEnumType = 0x2

	// RegisterPage53lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage53lock1FieldLockblEnumInaccessible RegisterPage53lock1FieldLock_blEnumType = 0x3

	RegisterPage53lock1FieldLockblShift = 4
	RegisterPage53lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage53lock1Type) GetLockbl() RegisterPage53lock1FieldLock_blEnumType {
	return RegisterPage53lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage53lock1FieldLockblMask) >> RegisterPage53lock1FieldLockblShift)
}

const (
	RegisterPage53lock1FieldR1Shift = 8
	RegisterPage53lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage53lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage53lock1FieldR1Mask) >> RegisterPage53lock1FieldR1Shift)
}

const (
	RegisterPage53lock1FieldR2Shift = 16
	RegisterPage53lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage53lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage53lock1FieldR2Mask) >> RegisterPage53lock1FieldR2Shift)
}

// RegisterPage54lock0Type Lock configuration LSBs for page 54 (rows 0xd80 through 0xdbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage54lock0Type uint32

func (r *RegisterPage54lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage54lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage54lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage54lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage54lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage54lock0FieldKeywShift = 0
	RegisterPage54lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage54lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage54lock0FieldKeywMask) >> RegisterPage54lock0FieldKeywShift)
}

const (
	RegisterPage54lock0FieldKeyrShift = 3
	RegisterPage54lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage54lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage54lock0FieldKeyrMask) >> RegisterPage54lock0FieldKeyrShift)
}

type RegisterPage54lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage54lock0FieldNokeystateEnumRead_only    RegisterPage54lock0FieldNo_key_stateEnumType = false
	RegisterPage54lock0FieldNokeystateEnumInaccessible RegisterPage54lock0FieldNo_key_stateEnumType = true

	RegisterPage54lock0FieldNokeystateShift = 6
	RegisterPage54lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage54lock0Type) GetNokeystate() RegisterPage54lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage54lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage54lock0FieldR1Shift = 8
	RegisterPage54lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage54lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage54lock0FieldR1Mask) >> RegisterPage54lock0FieldR1Shift)
}

const (
	RegisterPage54lock0FieldR2Shift = 16
	RegisterPage54lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage54lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage54lock0FieldR2Mask) >> RegisterPage54lock0FieldR2Shift)
}

// RegisterPage54lock1Type Lock configuration MSBs for page 54 (rows 0xd80 through 0xdbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage54lock1Type uint32

func (r *RegisterPage54lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage54lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage54lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage54lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage54lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage54lock1FieldLock_sEnumType uint8

const (
	// RegisterPage54lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage54lock1FieldLocksEnumRead_write RegisterPage54lock1FieldLock_sEnumType = 0x0

	// RegisterPage54lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage54lock1FieldLocksEnumRead_only RegisterPage54lock1FieldLock_sEnumType = 0x1

	// RegisterPage54lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage54lock1FieldLocksEnumReserved RegisterPage54lock1FieldLock_sEnumType = 0x2

	// RegisterPage54lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage54lock1FieldLocksEnumInaccessible RegisterPage54lock1FieldLock_sEnumType = 0x3

	RegisterPage54lock1FieldLocksShift = 0
	RegisterPage54lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage54lock1Type) GetLocks() RegisterPage54lock1FieldLock_sEnumType {
	return RegisterPage54lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage54lock1FieldLocksMask) >> RegisterPage54lock1FieldLocksShift)
}

type RegisterPage54lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage54lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage54lock1FieldLocknsEnumRead_write RegisterPage54lock1FieldLock_nsEnumType = 0x0

	// RegisterPage54lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage54lock1FieldLocknsEnumRead_only RegisterPage54lock1FieldLock_nsEnumType = 0x1

	// RegisterPage54lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage54lock1FieldLocknsEnumReserved RegisterPage54lock1FieldLock_nsEnumType = 0x2

	// RegisterPage54lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage54lock1FieldLocknsEnumInaccessible RegisterPage54lock1FieldLock_nsEnumType = 0x3

	RegisterPage54lock1FieldLocknsShift = 2
	RegisterPage54lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage54lock1Type) GetLockns() RegisterPage54lock1FieldLock_nsEnumType {
	return RegisterPage54lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage54lock1FieldLocknsMask) >> RegisterPage54lock1FieldLocknsShift)
}

type RegisterPage54lock1FieldLock_blEnumType uint8

const (
	// RegisterPage54lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage54lock1FieldLockblEnumRead_write RegisterPage54lock1FieldLock_blEnumType = 0x0

	// RegisterPage54lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage54lock1FieldLockblEnumRead_only RegisterPage54lock1FieldLock_blEnumType = 0x1

	// RegisterPage54lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage54lock1FieldLockblEnumReserved RegisterPage54lock1FieldLock_blEnumType = 0x2

	// RegisterPage54lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage54lock1FieldLockblEnumInaccessible RegisterPage54lock1FieldLock_blEnumType = 0x3

	RegisterPage54lock1FieldLockblShift = 4
	RegisterPage54lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage54lock1Type) GetLockbl() RegisterPage54lock1FieldLock_blEnumType {
	return RegisterPage54lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage54lock1FieldLockblMask) >> RegisterPage54lock1FieldLockblShift)
}

const (
	RegisterPage54lock1FieldR1Shift = 8
	RegisterPage54lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage54lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage54lock1FieldR1Mask) >> RegisterPage54lock1FieldR1Shift)
}

const (
	RegisterPage54lock1FieldR2Shift = 16
	RegisterPage54lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage54lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage54lock1FieldR2Mask) >> RegisterPage54lock1FieldR2Shift)
}

// RegisterPage55lock0Type Lock configuration LSBs for page 55 (rows 0xdc0 through 0xdff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage55lock0Type uint32

func (r *RegisterPage55lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage55lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage55lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage55lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage55lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage55lock0FieldKeywShift = 0
	RegisterPage55lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage55lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage55lock0FieldKeywMask) >> RegisterPage55lock0FieldKeywShift)
}

const (
	RegisterPage55lock0FieldKeyrShift = 3
	RegisterPage55lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage55lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage55lock0FieldKeyrMask) >> RegisterPage55lock0FieldKeyrShift)
}

type RegisterPage55lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage55lock0FieldNokeystateEnumRead_only    RegisterPage55lock0FieldNo_key_stateEnumType = false
	RegisterPage55lock0FieldNokeystateEnumInaccessible RegisterPage55lock0FieldNo_key_stateEnumType = true

	RegisterPage55lock0FieldNokeystateShift = 6
	RegisterPage55lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage55lock0Type) GetNokeystate() RegisterPage55lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage55lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage55lock0FieldR1Shift = 8
	RegisterPage55lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage55lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage55lock0FieldR1Mask) >> RegisterPage55lock0FieldR1Shift)
}

const (
	RegisterPage55lock0FieldR2Shift = 16
	RegisterPage55lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage55lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage55lock0FieldR2Mask) >> RegisterPage55lock0FieldR2Shift)
}

// RegisterPage55lock1Type Lock configuration MSBs for page 55 (rows 0xdc0 through 0xdff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage55lock1Type uint32

func (r *RegisterPage55lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage55lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage55lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage55lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage55lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage55lock1FieldLock_sEnumType uint8

const (
	// RegisterPage55lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage55lock1FieldLocksEnumRead_write RegisterPage55lock1FieldLock_sEnumType = 0x0

	// RegisterPage55lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage55lock1FieldLocksEnumRead_only RegisterPage55lock1FieldLock_sEnumType = 0x1

	// RegisterPage55lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage55lock1FieldLocksEnumReserved RegisterPage55lock1FieldLock_sEnumType = 0x2

	// RegisterPage55lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage55lock1FieldLocksEnumInaccessible RegisterPage55lock1FieldLock_sEnumType = 0x3

	RegisterPage55lock1FieldLocksShift = 0
	RegisterPage55lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage55lock1Type) GetLocks() RegisterPage55lock1FieldLock_sEnumType {
	return RegisterPage55lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage55lock1FieldLocksMask) >> RegisterPage55lock1FieldLocksShift)
}

type RegisterPage55lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage55lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage55lock1FieldLocknsEnumRead_write RegisterPage55lock1FieldLock_nsEnumType = 0x0

	// RegisterPage55lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage55lock1FieldLocknsEnumRead_only RegisterPage55lock1FieldLock_nsEnumType = 0x1

	// RegisterPage55lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage55lock1FieldLocknsEnumReserved RegisterPage55lock1FieldLock_nsEnumType = 0x2

	// RegisterPage55lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage55lock1FieldLocknsEnumInaccessible RegisterPage55lock1FieldLock_nsEnumType = 0x3

	RegisterPage55lock1FieldLocknsShift = 2
	RegisterPage55lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage55lock1Type) GetLockns() RegisterPage55lock1FieldLock_nsEnumType {
	return RegisterPage55lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage55lock1FieldLocknsMask) >> RegisterPage55lock1FieldLocknsShift)
}

type RegisterPage55lock1FieldLock_blEnumType uint8

const (
	// RegisterPage55lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage55lock1FieldLockblEnumRead_write RegisterPage55lock1FieldLock_blEnumType = 0x0

	// RegisterPage55lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage55lock1FieldLockblEnumRead_only RegisterPage55lock1FieldLock_blEnumType = 0x1

	// RegisterPage55lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage55lock1FieldLockblEnumReserved RegisterPage55lock1FieldLock_blEnumType = 0x2

	// RegisterPage55lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage55lock1FieldLockblEnumInaccessible RegisterPage55lock1FieldLock_blEnumType = 0x3

	RegisterPage55lock1FieldLockblShift = 4
	RegisterPage55lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage55lock1Type) GetLockbl() RegisterPage55lock1FieldLock_blEnumType {
	return RegisterPage55lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage55lock1FieldLockblMask) >> RegisterPage55lock1FieldLockblShift)
}

const (
	RegisterPage55lock1FieldR1Shift = 8
	RegisterPage55lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage55lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage55lock1FieldR1Mask) >> RegisterPage55lock1FieldR1Shift)
}

const (
	RegisterPage55lock1FieldR2Shift = 16
	RegisterPage55lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage55lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage55lock1FieldR2Mask) >> RegisterPage55lock1FieldR2Shift)
}

// RegisterPage56lock0Type Lock configuration LSBs for page 56 (rows 0xe00 through 0xe3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage56lock0Type uint32

func (r *RegisterPage56lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage56lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage56lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage56lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage56lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage56lock0FieldKeywShift = 0
	RegisterPage56lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage56lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage56lock0FieldKeywMask) >> RegisterPage56lock0FieldKeywShift)
}

const (
	RegisterPage56lock0FieldKeyrShift = 3
	RegisterPage56lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage56lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage56lock0FieldKeyrMask) >> RegisterPage56lock0FieldKeyrShift)
}

type RegisterPage56lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage56lock0FieldNokeystateEnumRead_only    RegisterPage56lock0FieldNo_key_stateEnumType = false
	RegisterPage56lock0FieldNokeystateEnumInaccessible RegisterPage56lock0FieldNo_key_stateEnumType = true

	RegisterPage56lock0FieldNokeystateShift = 6
	RegisterPage56lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage56lock0Type) GetNokeystate() RegisterPage56lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage56lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage56lock0FieldR1Shift = 8
	RegisterPage56lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage56lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage56lock0FieldR1Mask) >> RegisterPage56lock0FieldR1Shift)
}

const (
	RegisterPage56lock0FieldR2Shift = 16
	RegisterPage56lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage56lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage56lock0FieldR2Mask) >> RegisterPage56lock0FieldR2Shift)
}

// RegisterPage56lock1Type Lock configuration MSBs for page 56 (rows 0xe00 through 0xe3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage56lock1Type uint32

func (r *RegisterPage56lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage56lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage56lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage56lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage56lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage56lock1FieldLock_sEnumType uint8

const (
	// RegisterPage56lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage56lock1FieldLocksEnumRead_write RegisterPage56lock1FieldLock_sEnumType = 0x0

	// RegisterPage56lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage56lock1FieldLocksEnumRead_only RegisterPage56lock1FieldLock_sEnumType = 0x1

	// RegisterPage56lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage56lock1FieldLocksEnumReserved RegisterPage56lock1FieldLock_sEnumType = 0x2

	// RegisterPage56lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage56lock1FieldLocksEnumInaccessible RegisterPage56lock1FieldLock_sEnumType = 0x3

	RegisterPage56lock1FieldLocksShift = 0
	RegisterPage56lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage56lock1Type) GetLocks() RegisterPage56lock1FieldLock_sEnumType {
	return RegisterPage56lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage56lock1FieldLocksMask) >> RegisterPage56lock1FieldLocksShift)
}

type RegisterPage56lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage56lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage56lock1FieldLocknsEnumRead_write RegisterPage56lock1FieldLock_nsEnumType = 0x0

	// RegisterPage56lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage56lock1FieldLocknsEnumRead_only RegisterPage56lock1FieldLock_nsEnumType = 0x1

	// RegisterPage56lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage56lock1FieldLocknsEnumReserved RegisterPage56lock1FieldLock_nsEnumType = 0x2

	// RegisterPage56lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage56lock1FieldLocknsEnumInaccessible RegisterPage56lock1FieldLock_nsEnumType = 0x3

	RegisterPage56lock1FieldLocknsShift = 2
	RegisterPage56lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage56lock1Type) GetLockns() RegisterPage56lock1FieldLock_nsEnumType {
	return RegisterPage56lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage56lock1FieldLocknsMask) >> RegisterPage56lock1FieldLocknsShift)
}

type RegisterPage56lock1FieldLock_blEnumType uint8

const (
	// RegisterPage56lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage56lock1FieldLockblEnumRead_write RegisterPage56lock1FieldLock_blEnumType = 0x0

	// RegisterPage56lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage56lock1FieldLockblEnumRead_only RegisterPage56lock1FieldLock_blEnumType = 0x1

	// RegisterPage56lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage56lock1FieldLockblEnumReserved RegisterPage56lock1FieldLock_blEnumType = 0x2

	// RegisterPage56lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage56lock1FieldLockblEnumInaccessible RegisterPage56lock1FieldLock_blEnumType = 0x3

	RegisterPage56lock1FieldLockblShift = 4
	RegisterPage56lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage56lock1Type) GetLockbl() RegisterPage56lock1FieldLock_blEnumType {
	return RegisterPage56lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage56lock1FieldLockblMask) >> RegisterPage56lock1FieldLockblShift)
}

const (
	RegisterPage56lock1FieldR1Shift = 8
	RegisterPage56lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage56lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage56lock1FieldR1Mask) >> RegisterPage56lock1FieldR1Shift)
}

const (
	RegisterPage56lock1FieldR2Shift = 16
	RegisterPage56lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage56lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage56lock1FieldR2Mask) >> RegisterPage56lock1FieldR2Shift)
}

// RegisterPage57lock0Type Lock configuration LSBs for page 57 (rows 0xe40 through 0xe7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage57lock0Type uint32

func (r *RegisterPage57lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage57lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage57lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage57lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage57lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage57lock0FieldKeywShift = 0
	RegisterPage57lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage57lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage57lock0FieldKeywMask) >> RegisterPage57lock0FieldKeywShift)
}

const (
	RegisterPage57lock0FieldKeyrShift = 3
	RegisterPage57lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage57lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage57lock0FieldKeyrMask) >> RegisterPage57lock0FieldKeyrShift)
}

type RegisterPage57lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage57lock0FieldNokeystateEnumRead_only    RegisterPage57lock0FieldNo_key_stateEnumType = false
	RegisterPage57lock0FieldNokeystateEnumInaccessible RegisterPage57lock0FieldNo_key_stateEnumType = true

	RegisterPage57lock0FieldNokeystateShift = 6
	RegisterPage57lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage57lock0Type) GetNokeystate() RegisterPage57lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage57lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage57lock0FieldR1Shift = 8
	RegisterPage57lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage57lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage57lock0FieldR1Mask) >> RegisterPage57lock0FieldR1Shift)
}

const (
	RegisterPage57lock0FieldR2Shift = 16
	RegisterPage57lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage57lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage57lock0FieldR2Mask) >> RegisterPage57lock0FieldR2Shift)
}

// RegisterPage57lock1Type Lock configuration MSBs for page 57 (rows 0xe40 through 0xe7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage57lock1Type uint32

func (r *RegisterPage57lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage57lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage57lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage57lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage57lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage57lock1FieldLock_sEnumType uint8

const (
	// RegisterPage57lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage57lock1FieldLocksEnumRead_write RegisterPage57lock1FieldLock_sEnumType = 0x0

	// RegisterPage57lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage57lock1FieldLocksEnumRead_only RegisterPage57lock1FieldLock_sEnumType = 0x1

	// RegisterPage57lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage57lock1FieldLocksEnumReserved RegisterPage57lock1FieldLock_sEnumType = 0x2

	// RegisterPage57lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage57lock1FieldLocksEnumInaccessible RegisterPage57lock1FieldLock_sEnumType = 0x3

	RegisterPage57lock1FieldLocksShift = 0
	RegisterPage57lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage57lock1Type) GetLocks() RegisterPage57lock1FieldLock_sEnumType {
	return RegisterPage57lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage57lock1FieldLocksMask) >> RegisterPage57lock1FieldLocksShift)
}

type RegisterPage57lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage57lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage57lock1FieldLocknsEnumRead_write RegisterPage57lock1FieldLock_nsEnumType = 0x0

	// RegisterPage57lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage57lock1FieldLocknsEnumRead_only RegisterPage57lock1FieldLock_nsEnumType = 0x1

	// RegisterPage57lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage57lock1FieldLocknsEnumReserved RegisterPage57lock1FieldLock_nsEnumType = 0x2

	// RegisterPage57lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage57lock1FieldLocknsEnumInaccessible RegisterPage57lock1FieldLock_nsEnumType = 0x3

	RegisterPage57lock1FieldLocknsShift = 2
	RegisterPage57lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage57lock1Type) GetLockns() RegisterPage57lock1FieldLock_nsEnumType {
	return RegisterPage57lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage57lock1FieldLocknsMask) >> RegisterPage57lock1FieldLocknsShift)
}

type RegisterPage57lock1FieldLock_blEnumType uint8

const (
	// RegisterPage57lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage57lock1FieldLockblEnumRead_write RegisterPage57lock1FieldLock_blEnumType = 0x0

	// RegisterPage57lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage57lock1FieldLockblEnumRead_only RegisterPage57lock1FieldLock_blEnumType = 0x1

	// RegisterPage57lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage57lock1FieldLockblEnumReserved RegisterPage57lock1FieldLock_blEnumType = 0x2

	// RegisterPage57lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage57lock1FieldLockblEnumInaccessible RegisterPage57lock1FieldLock_blEnumType = 0x3

	RegisterPage57lock1FieldLockblShift = 4
	RegisterPage57lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage57lock1Type) GetLockbl() RegisterPage57lock1FieldLock_blEnumType {
	return RegisterPage57lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage57lock1FieldLockblMask) >> RegisterPage57lock1FieldLockblShift)
}

const (
	RegisterPage57lock1FieldR1Shift = 8
	RegisterPage57lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage57lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage57lock1FieldR1Mask) >> RegisterPage57lock1FieldR1Shift)
}

const (
	RegisterPage57lock1FieldR2Shift = 16
	RegisterPage57lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage57lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage57lock1FieldR2Mask) >> RegisterPage57lock1FieldR2Shift)
}

// RegisterPage58lock0Type Lock configuration LSBs for page 58 (rows 0xe80 through 0xebf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage58lock0Type uint32

func (r *RegisterPage58lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage58lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage58lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage58lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage58lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage58lock0FieldKeywShift = 0
	RegisterPage58lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage58lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage58lock0FieldKeywMask) >> RegisterPage58lock0FieldKeywShift)
}

const (
	RegisterPage58lock0FieldKeyrShift = 3
	RegisterPage58lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage58lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage58lock0FieldKeyrMask) >> RegisterPage58lock0FieldKeyrShift)
}

type RegisterPage58lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage58lock0FieldNokeystateEnumRead_only    RegisterPage58lock0FieldNo_key_stateEnumType = false
	RegisterPage58lock0FieldNokeystateEnumInaccessible RegisterPage58lock0FieldNo_key_stateEnumType = true

	RegisterPage58lock0FieldNokeystateShift = 6
	RegisterPage58lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage58lock0Type) GetNokeystate() RegisterPage58lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage58lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage58lock0FieldR1Shift = 8
	RegisterPage58lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage58lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage58lock0FieldR1Mask) >> RegisterPage58lock0FieldR1Shift)
}

const (
	RegisterPage58lock0FieldR2Shift = 16
	RegisterPage58lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage58lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage58lock0FieldR2Mask) >> RegisterPage58lock0FieldR2Shift)
}

// RegisterPage58lock1Type Lock configuration MSBs for page 58 (rows 0xe80 through 0xebf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage58lock1Type uint32

func (r *RegisterPage58lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage58lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage58lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage58lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage58lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage58lock1FieldLock_sEnumType uint8

const (
	// RegisterPage58lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage58lock1FieldLocksEnumRead_write RegisterPage58lock1FieldLock_sEnumType = 0x0

	// RegisterPage58lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage58lock1FieldLocksEnumRead_only RegisterPage58lock1FieldLock_sEnumType = 0x1

	// RegisterPage58lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage58lock1FieldLocksEnumReserved RegisterPage58lock1FieldLock_sEnumType = 0x2

	// RegisterPage58lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage58lock1FieldLocksEnumInaccessible RegisterPage58lock1FieldLock_sEnumType = 0x3

	RegisterPage58lock1FieldLocksShift = 0
	RegisterPage58lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage58lock1Type) GetLocks() RegisterPage58lock1FieldLock_sEnumType {
	return RegisterPage58lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage58lock1FieldLocksMask) >> RegisterPage58lock1FieldLocksShift)
}

type RegisterPage58lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage58lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage58lock1FieldLocknsEnumRead_write RegisterPage58lock1FieldLock_nsEnumType = 0x0

	// RegisterPage58lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage58lock1FieldLocknsEnumRead_only RegisterPage58lock1FieldLock_nsEnumType = 0x1

	// RegisterPage58lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage58lock1FieldLocknsEnumReserved RegisterPage58lock1FieldLock_nsEnumType = 0x2

	// RegisterPage58lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage58lock1FieldLocknsEnumInaccessible RegisterPage58lock1FieldLock_nsEnumType = 0x3

	RegisterPage58lock1FieldLocknsShift = 2
	RegisterPage58lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage58lock1Type) GetLockns() RegisterPage58lock1FieldLock_nsEnumType {
	return RegisterPage58lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage58lock1FieldLocknsMask) >> RegisterPage58lock1FieldLocknsShift)
}

type RegisterPage58lock1FieldLock_blEnumType uint8

const (
	// RegisterPage58lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage58lock1FieldLockblEnumRead_write RegisterPage58lock1FieldLock_blEnumType = 0x0

	// RegisterPage58lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage58lock1FieldLockblEnumRead_only RegisterPage58lock1FieldLock_blEnumType = 0x1

	// RegisterPage58lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage58lock1FieldLockblEnumReserved RegisterPage58lock1FieldLock_blEnumType = 0x2

	// RegisterPage58lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage58lock1FieldLockblEnumInaccessible RegisterPage58lock1FieldLock_blEnumType = 0x3

	RegisterPage58lock1FieldLockblShift = 4
	RegisterPage58lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage58lock1Type) GetLockbl() RegisterPage58lock1FieldLock_blEnumType {
	return RegisterPage58lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage58lock1FieldLockblMask) >> RegisterPage58lock1FieldLockblShift)
}

const (
	RegisterPage58lock1FieldR1Shift = 8
	RegisterPage58lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage58lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage58lock1FieldR1Mask) >> RegisterPage58lock1FieldR1Shift)
}

const (
	RegisterPage58lock1FieldR2Shift = 16
	RegisterPage58lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage58lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage58lock1FieldR2Mask) >> RegisterPage58lock1FieldR2Shift)
}

// RegisterPage59lock0Type Lock configuration LSBs for page 59 (rows 0xec0 through 0xeff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage59lock0Type uint32

func (r *RegisterPage59lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage59lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage59lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage59lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage59lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage59lock0FieldKeywShift = 0
	RegisterPage59lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage59lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage59lock0FieldKeywMask) >> RegisterPage59lock0FieldKeywShift)
}

const (
	RegisterPage59lock0FieldKeyrShift = 3
	RegisterPage59lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage59lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage59lock0FieldKeyrMask) >> RegisterPage59lock0FieldKeyrShift)
}

type RegisterPage59lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage59lock0FieldNokeystateEnumRead_only    RegisterPage59lock0FieldNo_key_stateEnumType = false
	RegisterPage59lock0FieldNokeystateEnumInaccessible RegisterPage59lock0FieldNo_key_stateEnumType = true

	RegisterPage59lock0FieldNokeystateShift = 6
	RegisterPage59lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage59lock0Type) GetNokeystate() RegisterPage59lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage59lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage59lock0FieldR1Shift = 8
	RegisterPage59lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage59lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage59lock0FieldR1Mask) >> RegisterPage59lock0FieldR1Shift)
}

const (
	RegisterPage59lock0FieldR2Shift = 16
	RegisterPage59lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage59lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage59lock0FieldR2Mask) >> RegisterPage59lock0FieldR2Shift)
}

// RegisterPage59lock1Type Lock configuration MSBs for page 59 (rows 0xec0 through 0xeff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage59lock1Type uint32

func (r *RegisterPage59lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage59lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage59lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage59lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage59lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage59lock1FieldLock_sEnumType uint8

const (
	// RegisterPage59lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage59lock1FieldLocksEnumRead_write RegisterPage59lock1FieldLock_sEnumType = 0x0

	// RegisterPage59lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage59lock1FieldLocksEnumRead_only RegisterPage59lock1FieldLock_sEnumType = 0x1

	// RegisterPage59lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage59lock1FieldLocksEnumReserved RegisterPage59lock1FieldLock_sEnumType = 0x2

	// RegisterPage59lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage59lock1FieldLocksEnumInaccessible RegisterPage59lock1FieldLock_sEnumType = 0x3

	RegisterPage59lock1FieldLocksShift = 0
	RegisterPage59lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage59lock1Type) GetLocks() RegisterPage59lock1FieldLock_sEnumType {
	return RegisterPage59lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage59lock1FieldLocksMask) >> RegisterPage59lock1FieldLocksShift)
}

type RegisterPage59lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage59lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage59lock1FieldLocknsEnumRead_write RegisterPage59lock1FieldLock_nsEnumType = 0x0

	// RegisterPage59lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage59lock1FieldLocknsEnumRead_only RegisterPage59lock1FieldLock_nsEnumType = 0x1

	// RegisterPage59lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage59lock1FieldLocknsEnumReserved RegisterPage59lock1FieldLock_nsEnumType = 0x2

	// RegisterPage59lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage59lock1FieldLocknsEnumInaccessible RegisterPage59lock1FieldLock_nsEnumType = 0x3

	RegisterPage59lock1FieldLocknsShift = 2
	RegisterPage59lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage59lock1Type) GetLockns() RegisterPage59lock1FieldLock_nsEnumType {
	return RegisterPage59lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage59lock1FieldLocknsMask) >> RegisterPage59lock1FieldLocknsShift)
}

type RegisterPage59lock1FieldLock_blEnumType uint8

const (
	// RegisterPage59lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage59lock1FieldLockblEnumRead_write RegisterPage59lock1FieldLock_blEnumType = 0x0

	// RegisterPage59lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage59lock1FieldLockblEnumRead_only RegisterPage59lock1FieldLock_blEnumType = 0x1

	// RegisterPage59lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage59lock1FieldLockblEnumReserved RegisterPage59lock1FieldLock_blEnumType = 0x2

	// RegisterPage59lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage59lock1FieldLockblEnumInaccessible RegisterPage59lock1FieldLock_blEnumType = 0x3

	RegisterPage59lock1FieldLockblShift = 4
	RegisterPage59lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage59lock1Type) GetLockbl() RegisterPage59lock1FieldLock_blEnumType {
	return RegisterPage59lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage59lock1FieldLockblMask) >> RegisterPage59lock1FieldLockblShift)
}

const (
	RegisterPage59lock1FieldR1Shift = 8
	RegisterPage59lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage59lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage59lock1FieldR1Mask) >> RegisterPage59lock1FieldR1Shift)
}

const (
	RegisterPage59lock1FieldR2Shift = 16
	RegisterPage59lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage59lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage59lock1FieldR2Mask) >> RegisterPage59lock1FieldR2Shift)
}

// RegisterPage60lock0Type Lock configuration LSBs for page 60 (rows 0xf00 through 0xf3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage60lock0Type uint32

func (r *RegisterPage60lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage60lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage60lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage60lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage60lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage60lock0FieldKeywShift = 0
	RegisterPage60lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage60lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage60lock0FieldKeywMask) >> RegisterPage60lock0FieldKeywShift)
}

const (
	RegisterPage60lock0FieldKeyrShift = 3
	RegisterPage60lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage60lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage60lock0FieldKeyrMask) >> RegisterPage60lock0FieldKeyrShift)
}

type RegisterPage60lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage60lock0FieldNokeystateEnumRead_only    RegisterPage60lock0FieldNo_key_stateEnumType = false
	RegisterPage60lock0FieldNokeystateEnumInaccessible RegisterPage60lock0FieldNo_key_stateEnumType = true

	RegisterPage60lock0FieldNokeystateShift = 6
	RegisterPage60lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage60lock0Type) GetNokeystate() RegisterPage60lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage60lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage60lock0FieldR1Shift = 8
	RegisterPage60lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage60lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage60lock0FieldR1Mask) >> RegisterPage60lock0FieldR1Shift)
}

const (
	RegisterPage60lock0FieldR2Shift = 16
	RegisterPage60lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage60lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage60lock0FieldR2Mask) >> RegisterPage60lock0FieldR2Shift)
}

// RegisterPage60lock1Type Lock configuration MSBs for page 60 (rows 0xf00 through 0xf3f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage60lock1Type uint32

func (r *RegisterPage60lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage60lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage60lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage60lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage60lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage60lock1FieldLock_sEnumType uint8

const (
	// RegisterPage60lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage60lock1FieldLocksEnumRead_write RegisterPage60lock1FieldLock_sEnumType = 0x0

	// RegisterPage60lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage60lock1FieldLocksEnumRead_only RegisterPage60lock1FieldLock_sEnumType = 0x1

	// RegisterPage60lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage60lock1FieldLocksEnumReserved RegisterPage60lock1FieldLock_sEnumType = 0x2

	// RegisterPage60lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage60lock1FieldLocksEnumInaccessible RegisterPage60lock1FieldLock_sEnumType = 0x3

	RegisterPage60lock1FieldLocksShift = 0
	RegisterPage60lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage60lock1Type) GetLocks() RegisterPage60lock1FieldLock_sEnumType {
	return RegisterPage60lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage60lock1FieldLocksMask) >> RegisterPage60lock1FieldLocksShift)
}

type RegisterPage60lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage60lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage60lock1FieldLocknsEnumRead_write RegisterPage60lock1FieldLock_nsEnumType = 0x0

	// RegisterPage60lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage60lock1FieldLocknsEnumRead_only RegisterPage60lock1FieldLock_nsEnumType = 0x1

	// RegisterPage60lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage60lock1FieldLocknsEnumReserved RegisterPage60lock1FieldLock_nsEnumType = 0x2

	// RegisterPage60lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage60lock1FieldLocknsEnumInaccessible RegisterPage60lock1FieldLock_nsEnumType = 0x3

	RegisterPage60lock1FieldLocknsShift = 2
	RegisterPage60lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage60lock1Type) GetLockns() RegisterPage60lock1FieldLock_nsEnumType {
	return RegisterPage60lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage60lock1FieldLocknsMask) >> RegisterPage60lock1FieldLocknsShift)
}

type RegisterPage60lock1FieldLock_blEnumType uint8

const (
	// RegisterPage60lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage60lock1FieldLockblEnumRead_write RegisterPage60lock1FieldLock_blEnumType = 0x0

	// RegisterPage60lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage60lock1FieldLockblEnumRead_only RegisterPage60lock1FieldLock_blEnumType = 0x1

	// RegisterPage60lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage60lock1FieldLockblEnumReserved RegisterPage60lock1FieldLock_blEnumType = 0x2

	// RegisterPage60lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage60lock1FieldLockblEnumInaccessible RegisterPage60lock1FieldLock_blEnumType = 0x3

	RegisterPage60lock1FieldLockblShift = 4
	RegisterPage60lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage60lock1Type) GetLockbl() RegisterPage60lock1FieldLock_blEnumType {
	return RegisterPage60lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage60lock1FieldLockblMask) >> RegisterPage60lock1FieldLockblShift)
}

const (
	RegisterPage60lock1FieldR1Shift = 8
	RegisterPage60lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage60lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage60lock1FieldR1Mask) >> RegisterPage60lock1FieldR1Shift)
}

const (
	RegisterPage60lock1FieldR2Shift = 16
	RegisterPage60lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage60lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage60lock1FieldR2Mask) >> RegisterPage60lock1FieldR2Shift)
}

// RegisterPage61lock0Type Lock configuration LSBs for page 61 (rows 0xf40 through 0xf7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage61lock0Type uint32

func (r *RegisterPage61lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage61lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage61lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage61lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage61lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage61lock0FieldKeywShift = 0
	RegisterPage61lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage61lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage61lock0FieldKeywMask) >> RegisterPage61lock0FieldKeywShift)
}

const (
	RegisterPage61lock0FieldKeyrShift = 3
	RegisterPage61lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage61lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage61lock0FieldKeyrMask) >> RegisterPage61lock0FieldKeyrShift)
}

type RegisterPage61lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage61lock0FieldNokeystateEnumRead_only    RegisterPage61lock0FieldNo_key_stateEnumType = false
	RegisterPage61lock0FieldNokeystateEnumInaccessible RegisterPage61lock0FieldNo_key_stateEnumType = true

	RegisterPage61lock0FieldNokeystateShift = 6
	RegisterPage61lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage61lock0Type) GetNokeystate() RegisterPage61lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage61lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage61lock0FieldR1Shift = 8
	RegisterPage61lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage61lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage61lock0FieldR1Mask) >> RegisterPage61lock0FieldR1Shift)
}

const (
	RegisterPage61lock0FieldR2Shift = 16
	RegisterPage61lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage61lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage61lock0FieldR2Mask) >> RegisterPage61lock0FieldR2Shift)
}

// RegisterPage61lock1Type Lock configuration MSBs for page 61 (rows 0xf40 through 0xf7f). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage61lock1Type uint32

func (r *RegisterPage61lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage61lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage61lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage61lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage61lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage61lock1FieldLock_sEnumType uint8

const (
	// RegisterPage61lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage61lock1FieldLocksEnumRead_write RegisterPage61lock1FieldLock_sEnumType = 0x0

	// RegisterPage61lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage61lock1FieldLocksEnumRead_only RegisterPage61lock1FieldLock_sEnumType = 0x1

	// RegisterPage61lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage61lock1FieldLocksEnumReserved RegisterPage61lock1FieldLock_sEnumType = 0x2

	// RegisterPage61lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage61lock1FieldLocksEnumInaccessible RegisterPage61lock1FieldLock_sEnumType = 0x3

	RegisterPage61lock1FieldLocksShift = 0
	RegisterPage61lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage61lock1Type) GetLocks() RegisterPage61lock1FieldLock_sEnumType {
	return RegisterPage61lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage61lock1FieldLocksMask) >> RegisterPage61lock1FieldLocksShift)
}

type RegisterPage61lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage61lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage61lock1FieldLocknsEnumRead_write RegisterPage61lock1FieldLock_nsEnumType = 0x0

	// RegisterPage61lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage61lock1FieldLocknsEnumRead_only RegisterPage61lock1FieldLock_nsEnumType = 0x1

	// RegisterPage61lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage61lock1FieldLocknsEnumReserved RegisterPage61lock1FieldLock_nsEnumType = 0x2

	// RegisterPage61lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage61lock1FieldLocknsEnumInaccessible RegisterPage61lock1FieldLock_nsEnumType = 0x3

	RegisterPage61lock1FieldLocknsShift = 2
	RegisterPage61lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage61lock1Type) GetLockns() RegisterPage61lock1FieldLock_nsEnumType {
	return RegisterPage61lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage61lock1FieldLocknsMask) >> RegisterPage61lock1FieldLocknsShift)
}

type RegisterPage61lock1FieldLock_blEnumType uint8

const (
	// RegisterPage61lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage61lock1FieldLockblEnumRead_write RegisterPage61lock1FieldLock_blEnumType = 0x0

	// RegisterPage61lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage61lock1FieldLockblEnumRead_only RegisterPage61lock1FieldLock_blEnumType = 0x1

	// RegisterPage61lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage61lock1FieldLockblEnumReserved RegisterPage61lock1FieldLock_blEnumType = 0x2

	// RegisterPage61lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage61lock1FieldLockblEnumInaccessible RegisterPage61lock1FieldLock_blEnumType = 0x3

	RegisterPage61lock1FieldLockblShift = 4
	RegisterPage61lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage61lock1Type) GetLockbl() RegisterPage61lock1FieldLock_blEnumType {
	return RegisterPage61lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage61lock1FieldLockblMask) >> RegisterPage61lock1FieldLockblShift)
}

const (
	RegisterPage61lock1FieldR1Shift = 8
	RegisterPage61lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage61lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage61lock1FieldR1Mask) >> RegisterPage61lock1FieldR1Shift)
}

const (
	RegisterPage61lock1FieldR2Shift = 16
	RegisterPage61lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage61lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage61lock1FieldR2Mask) >> RegisterPage61lock1FieldR2Shift)
}

// RegisterPage62lock0Type Lock configuration LSBs for page 62 (rows 0xf80 through 0xfbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage62lock0Type uint32

func (r *RegisterPage62lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage62lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage62lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage62lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage62lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage62lock0FieldKeywShift = 0
	RegisterPage62lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage62lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage62lock0FieldKeywMask) >> RegisterPage62lock0FieldKeywShift)
}

const (
	RegisterPage62lock0FieldKeyrShift = 3
	RegisterPage62lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage62lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage62lock0FieldKeyrMask) >> RegisterPage62lock0FieldKeyrShift)
}

type RegisterPage62lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage62lock0FieldNokeystateEnumRead_only    RegisterPage62lock0FieldNo_key_stateEnumType = false
	RegisterPage62lock0FieldNokeystateEnumInaccessible RegisterPage62lock0FieldNo_key_stateEnumType = true

	RegisterPage62lock0FieldNokeystateShift = 6
	RegisterPage62lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage62lock0Type) GetNokeystate() RegisterPage62lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage62lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage62lock0FieldR1Shift = 8
	RegisterPage62lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage62lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage62lock0FieldR1Mask) >> RegisterPage62lock0FieldR1Shift)
}

const (
	RegisterPage62lock0FieldR2Shift = 16
	RegisterPage62lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage62lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage62lock0FieldR2Mask) >> RegisterPage62lock0FieldR2Shift)
}

// RegisterPage62lock1Type Lock configuration MSBs for page 62 (rows 0xf80 through 0xfbf). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage62lock1Type uint32

func (r *RegisterPage62lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage62lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage62lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage62lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage62lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage62lock1FieldLock_sEnumType uint8

const (
	// RegisterPage62lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage62lock1FieldLocksEnumRead_write RegisterPage62lock1FieldLock_sEnumType = 0x0

	// RegisterPage62lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage62lock1FieldLocksEnumRead_only RegisterPage62lock1FieldLock_sEnumType = 0x1

	// RegisterPage62lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage62lock1FieldLocksEnumReserved RegisterPage62lock1FieldLock_sEnumType = 0x2

	// RegisterPage62lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage62lock1FieldLocksEnumInaccessible RegisterPage62lock1FieldLock_sEnumType = 0x3

	RegisterPage62lock1FieldLocksShift = 0
	RegisterPage62lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage62lock1Type) GetLocks() RegisterPage62lock1FieldLock_sEnumType {
	return RegisterPage62lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage62lock1FieldLocksMask) >> RegisterPage62lock1FieldLocksShift)
}

type RegisterPage62lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage62lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage62lock1FieldLocknsEnumRead_write RegisterPage62lock1FieldLock_nsEnumType = 0x0

	// RegisterPage62lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage62lock1FieldLocknsEnumRead_only RegisterPage62lock1FieldLock_nsEnumType = 0x1

	// RegisterPage62lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage62lock1FieldLocknsEnumReserved RegisterPage62lock1FieldLock_nsEnumType = 0x2

	// RegisterPage62lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage62lock1FieldLocknsEnumInaccessible RegisterPage62lock1FieldLock_nsEnumType = 0x3

	RegisterPage62lock1FieldLocknsShift = 2
	RegisterPage62lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage62lock1Type) GetLockns() RegisterPage62lock1FieldLock_nsEnumType {
	return RegisterPage62lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage62lock1FieldLocknsMask) >> RegisterPage62lock1FieldLocknsShift)
}

type RegisterPage62lock1FieldLock_blEnumType uint8

const (
	// RegisterPage62lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage62lock1FieldLockblEnumRead_write RegisterPage62lock1FieldLock_blEnumType = 0x0

	// RegisterPage62lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage62lock1FieldLockblEnumRead_only RegisterPage62lock1FieldLock_blEnumType = 0x1

	// RegisterPage62lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage62lock1FieldLockblEnumReserved RegisterPage62lock1FieldLock_blEnumType = 0x2

	// RegisterPage62lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage62lock1FieldLockblEnumInaccessible RegisterPage62lock1FieldLock_blEnumType = 0x3

	RegisterPage62lock1FieldLockblShift = 4
	RegisterPage62lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage62lock1Type) GetLockbl() RegisterPage62lock1FieldLock_blEnumType {
	return RegisterPage62lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage62lock1FieldLockblMask) >> RegisterPage62lock1FieldLockblShift)
}

const (
	RegisterPage62lock1FieldR1Shift = 8
	RegisterPage62lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage62lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage62lock1FieldR1Mask) >> RegisterPage62lock1FieldR1Shift)
}

const (
	RegisterPage62lock1FieldR2Shift = 16
	RegisterPage62lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage62lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage62lock1FieldR2Mask) >> RegisterPage62lock1FieldR2Shift)
}

// RegisterPage63lock0Type Lock configuration LSBs for page 63 (rows 0xfc0 through 0xfff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage63lock0Type uint32

func (r *RegisterPage63lock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage63lock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage63lock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage63lock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage63lock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPage63lock0FieldKeywShift = 0
	RegisterPage63lock0FieldKeywMask  = 0x7
)

// GetKeyw Index 1-6 of a hardware key which must be entered to grant write access, or 0 if no such key is required.
func (r *RegisterPage63lock0Type) GetKeyw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage63lock0FieldKeywMask) >> RegisterPage63lock0FieldKeywShift)
}

const (
	RegisterPage63lock0FieldKeyrShift = 3
	RegisterPage63lock0FieldKeyrMask  = 0x38
)

// GetKeyr Index 1-6 of a hardware key which must be entered to grant read access, or 0 if no such key is required.
func (r *RegisterPage63lock0Type) GetKeyr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage63lock0FieldKeyrMask) >> RegisterPage63lock0FieldKeyrShift)
}

type RegisterPage63lock0FieldNo_key_stateEnumType bool

const (
	RegisterPage63lock0FieldNokeystateEnumRead_only    RegisterPage63lock0FieldNo_key_stateEnumType = false
	RegisterPage63lock0FieldNokeystateEnumInaccessible RegisterPage63lock0FieldNo_key_stateEnumType = true

	RegisterPage63lock0FieldNokeystateShift = 6
	RegisterPage63lock0FieldNokeystateMask  = 0x40
)

// GetNokeystate State when at least one key is registered for this page and no matching key has been entered.
func (r *RegisterPage63lock0Type) GetNokeystate() RegisterPage63lock0FieldNo_key_stateEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage63lock0FieldNokeystateMask) != 0
}

const (
	RegisterPage63lock0FieldRmaShift = 7
	RegisterPage63lock0FieldRmaMask  = 0x80
)

// GetRma Decommission for RMA of a suspected faulty device. This re-enables the factory test JTAG interface, and makes pages 3 through 61 of the OTP permanently inaccessible.
func (r *RegisterPage63lock0Type) GetRma() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPage63lock0FieldRmaMask) != 0
}

const (
	RegisterPage63lock0FieldR1Shift = 8
	RegisterPage63lock0FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage63lock0Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage63lock0FieldR1Mask) >> RegisterPage63lock0FieldR1Shift)
}

const (
	RegisterPage63lock0FieldR2Shift = 16
	RegisterPage63lock0FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage63lock0Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage63lock0FieldR2Mask) >> RegisterPage63lock0FieldR2Shift)
}

// RegisterPage63lock1Type Lock configuration MSBs for page 63 (rows 0xfc0 through 0xfff). Locks are stored with 3-way majority vote encoding, so that bits can be set independently. This OTP location is always readable, and is write-protected by its own permissions.
type RegisterPage63lock1Type uint32

func (r *RegisterPage63lock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPage63lock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPage63lock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPage63lock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPage63lock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterPage63lock1FieldLock_sEnumType uint8

const (
	// RegisterPage63lock1FieldLocksEnumRead_write Page is fully accessible by Secure software.
	RegisterPage63lock1FieldLocksEnumRead_write RegisterPage63lock1FieldLock_sEnumType = 0x0

	// RegisterPage63lock1FieldLocksEnumRead_only Page can be read by Secure software, but can not be written.
	RegisterPage63lock1FieldLocksEnumRead_only RegisterPage63lock1FieldLock_sEnumType = 0x1

	// RegisterPage63lock1FieldLocksEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage63lock1FieldLocksEnumReserved RegisterPage63lock1FieldLock_sEnumType = 0x2

	// RegisterPage63lock1FieldLocksEnumInaccessible Page can not be accessed by Secure software.
	RegisterPage63lock1FieldLocksEnumInaccessible RegisterPage63lock1FieldLock_sEnumType = 0x3

	RegisterPage63lock1FieldLocksShift = 0
	RegisterPage63lock1FieldLocksMask  = 0x3
)

// GetLocks Lock state for Secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers.
func (r *RegisterPage63lock1Type) GetLocks() RegisterPage63lock1FieldLock_sEnumType {
	return RegisterPage63lock1FieldLock_sEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage63lock1FieldLocksMask) >> RegisterPage63lock1FieldLocksShift)
}

type RegisterPage63lock1FieldLock_nsEnumType uint8

const (
	// RegisterPage63lock1FieldLocknsEnumRead_write Page can be read by Non-secure software, and Secure software may permit Non-secure writes.
	RegisterPage63lock1FieldLocknsEnumRead_write RegisterPage63lock1FieldLock_nsEnumType = 0x0

	// RegisterPage63lock1FieldLocknsEnumRead_only Page can be read by Non-secure software
	RegisterPage63lock1FieldLocknsEnumRead_only RegisterPage63lock1FieldLock_nsEnumType = 0x1

	// RegisterPage63lock1FieldLocknsEnumReserved Do not use. Behaves the same as INACCESSIBLE.
	RegisterPage63lock1FieldLocknsEnumReserved RegisterPage63lock1FieldLock_nsEnumType = 0x2

	// RegisterPage63lock1FieldLocknsEnumInaccessible Page can not be accessed by Non-secure software.
	RegisterPage63lock1FieldLocknsEnumInaccessible RegisterPage63lock1FieldLock_nsEnumType = 0x3

	RegisterPage63lock1FieldLocknsShift = 2
	RegisterPage63lock1FieldLocknsMask  = 0xc
)

// GetLockns Lock state for Non-secure accesses to this page. Thermometer-coded, so lock state can be advanced permanently from any state to any less-permissive state by programming OTP. Software can also advance the lock state temporarily (until next OTP reset) using the SW_LOCKx registers. Note that READ_WRITE and READ_ONLY are equivalent in hardware, as the SBPI programming interface is not accessible to Non-secure software. However, Secure software may check these bits to apply write permissions to a Non-secure OTP programming API.
func (r *RegisterPage63lock1Type) GetLockns() RegisterPage63lock1FieldLock_nsEnumType {
	return RegisterPage63lock1FieldLock_nsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage63lock1FieldLocknsMask) >> RegisterPage63lock1FieldLocknsShift)
}

type RegisterPage63lock1FieldLock_blEnumType uint8

const (
	// RegisterPage63lock1FieldLockblEnumRead_write Bootloader permits user reads and writes to this page
	RegisterPage63lock1FieldLockblEnumRead_write RegisterPage63lock1FieldLock_blEnumType = 0x0

	// RegisterPage63lock1FieldLockblEnumRead_only Bootloader permits user reads of this page
	RegisterPage63lock1FieldLockblEnumRead_only RegisterPage63lock1FieldLock_blEnumType = 0x1

	// RegisterPage63lock1FieldLockblEnumReserved Do not use. Behaves the same as INACCESSIBLE
	RegisterPage63lock1FieldLockblEnumReserved RegisterPage63lock1FieldLock_blEnumType = 0x2

	// RegisterPage63lock1FieldLockblEnumInaccessible Bootloader does not permit user access to this page
	RegisterPage63lock1FieldLockblEnumInaccessible RegisterPage63lock1FieldLock_blEnumType = 0x3

	RegisterPage63lock1FieldLockblShift = 4
	RegisterPage63lock1FieldLockblMask  = 0x30
)

// GetLockbl Dummy lock bits reserved for bootloaders (including the RP2350 USB bootloader) to store their own OTP access permissions. No hardware effect, and no corresponding SW_LOCKx registers.
func (r *RegisterPage63lock1Type) GetLockbl() RegisterPage63lock1FieldLock_blEnumType {
	return RegisterPage63lock1FieldLock_blEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterPage63lock1FieldLockblMask) >> RegisterPage63lock1FieldLockblShift)
}

const (
	RegisterPage63lock1FieldR1Shift = 8
	RegisterPage63lock1FieldR1Mask  = 0xff00
)

// GetR1 Redundant copy of bits 7:0
func (r *RegisterPage63lock1Type) GetR1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage63lock1FieldR1Mask) >> RegisterPage63lock1FieldR1Shift)
}

const (
	RegisterPage63lock1FieldR2Shift = 16
	RegisterPage63lock1FieldR2Mask  = 0xff0000
)

// GetR2 Redundant copy of bits 7:0
func (r *RegisterPage63lock1Type) GetR2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPage63lock1FieldR2Mask) >> RegisterPage63lock1FieldR2Shift)
}
