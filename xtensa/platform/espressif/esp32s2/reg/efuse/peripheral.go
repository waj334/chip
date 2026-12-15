//go:build xtensa && lx7 && esp32s2

package efuse

import (
	"unsafe"
	"volatile"
)

var (
	Efuse = (*_efuse)(unsafe.Pointer(uintptr(0x3f41a000)))
)

type _efuse struct {
	Pgmdata        [8]RegisterPgmdataType
	Pgmcheckvalue  [3]RegisterPgmcheckvalueType
	Rdwrdis        RegisterRdwrdisType
	Rdrepeatdata0  RegisterRdrepeatdata0Type
	Rdrepeatdata1  RegisterRdrepeatdata1Type
	Rdrepeatdata2  RegisterRdrepeatdata2Type
	Rdrepeatdata3  RegisterRdrepeatdata3Type
	Rdrepeatdata4  RegisterRdrepeatdata4Type
	Rdmacspisys0   RegisterRdmacspisys0Type
	Rdmacspisys1   RegisterRdmacspisys1Type
	Rdmacspisys2   RegisterRdmacspisys2Type
	Rdmacspisys3   RegisterRdmacspisys3Type
	Rdmacspisys4   RegisterRdmacspisys4Type
	Rdmacspisys5   RegisterRdmacspisys5Type
	Rdsysdatapart1 [8]RegisterRdsysdatapart1Type
	Rdusrdata      [8]RegisterRdusrdataType
	Rdkey0data     [8]RegisterRdkey0dataType
	Rdkey1data     [8]RegisterRdkey1dataType
	Rdkey2data     [8]RegisterRdkey2dataType
	Rdkey3data     [8]RegisterRdkey3dataType
	Rdkey4data     [8]RegisterRdkey4dataType
	Rdkey5data     [8]RegisterRdkey5dataType
	Rdsysdatapart2 [8]RegisterRdsysdatapart2Type
	Rdrepeaterr0   RegisterRdrepeaterr0Type
	Rdrepeaterr1   RegisterRdrepeaterr1Type
	Rdrepeaterr2   RegisterRdrepeaterr2Type
	Rdrepeaterr3   RegisterRdrepeaterr3Type
	_              [4]byte
	Rdrepeaterr4   RegisterRdrepeaterr4Type
	_              [44]byte
	Rdrserr0       RegisterRdrserr0Type
	Rdrserr1       RegisterRdrserr1Type
	Clk            RegisterClkType
	Conf           RegisterConfType
	Status         RegisterStatusType
	Cmd            RegisterCmdType
	Intraw         RegisterIntrawType
	Intst          RegisterIntstType
	Intena         RegisterIntenaType
	Intclr         RegisterIntclrType
	Dacconf        RegisterDacconfType
	Rdtimconf      RegisterRdtimconfType
	Wrtimconf0     RegisterWrtimconf0Type
	Wrtimconf1     RegisterWrtimconf1Type
	Wrtimconf2     RegisterWrtimconf2Type
	Date           RegisterDateType
}

// RegisterPgmdataType Register %s that stores data to be programmed.
type RegisterPgmdataType uint32

func (r *RegisterPgmdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPgmdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPgmdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPgmdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPgmdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPgmdataFieldPgmdataShift = 0
	RegisterPgmdataFieldPgmdataMask  = 0xffffffff
)

// GetPgmdata The content of the %sth 32-bit data to be programmed.
func (r *RegisterPgmdataType) GetPgmdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPgmdataFieldPgmdataMask) >> RegisterPgmdataFieldPgmdataShift)
}

// SetPgmdata The content of the %sth 32-bit data to be programmed.
func (r *RegisterPgmdataType) SetPgmdata(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPgmdataFieldPgmdataMask)|(uint32(value)<<RegisterPgmdataFieldPgmdataShift))
}

// RegisterPgmcheckvalueType Register %s that stores the RS code to be programmed.
type RegisterPgmcheckvalueType uint32

func (r *RegisterPgmcheckvalueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPgmcheckvalueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPgmcheckvalueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPgmcheckvalueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPgmcheckvalueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPgmcheckvalueFieldPgmrsdataShift = 0
	RegisterPgmcheckvalueFieldPgmrsdataMask  = 0xffffffff
)

// GetPgmrsdata The content of the %sth 32-bit RS code to be programmed.
func (r *RegisterPgmcheckvalueType) GetPgmrsdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPgmcheckvalueFieldPgmrsdataMask) >> RegisterPgmcheckvalueFieldPgmrsdataShift)
}

// SetPgmrsdata The content of the %sth 32-bit RS code to be programmed.
func (r *RegisterPgmcheckvalueType) SetPgmrsdata(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPgmcheckvalueFieldPgmrsdataMask)|(uint32(value)<<RegisterPgmcheckvalueFieldPgmrsdataShift))
}

// RegisterRdwrdisType Register 0 of BLOCK0.
type RegisterRdwrdisType uint32

func (r *RegisterRdwrdisType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdwrdisType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdwrdisType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdwrdisType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdwrdisType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdwrdisFieldWrdisShift = 0
	RegisterRdwrdisFieldWrdisMask  = 0xffffffff
)

// GetWrdis Disables programming of individual eFuses.
func (r *RegisterRdwrdisType) GetWrdis() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdwrdisFieldWrdisMask) >> RegisterRdwrdisFieldWrdisShift)
}

// RegisterRdrepeatdata0Type Register 1 of BLOCK0.
type RegisterRdrepeatdata0Type uint32

func (r *RegisterRdrepeatdata0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdrepeatdata0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdrepeatdata0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdrepeatdata0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdrepeatdata0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdrepeatdata0FieldRddisShift = 0
	RegisterRdrepeatdata0FieldRddisMask  = 0x7f
)

// GetRddis Disables software reading from individual eFuse blocks (BLOCK4-10).
func (r *RegisterRdrepeatdata0Type) GetRddis() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldRddisMask) >> RegisterRdrepeatdata0FieldRddisShift)
}

const (
	RegisterRdrepeatdata0FieldDisrtcrambootShift = 7
	RegisterRdrepeatdata0FieldDisrtcrambootMask  = 0x80
)

// GetDisrtcramboot Reserved.
func (r *RegisterRdrepeatdata0Type) GetDisrtcramboot() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldDisrtcrambootMask) != 0
}

const (
	RegisterRdrepeatdata0FieldDisicacheShift = 8
	RegisterRdrepeatdata0FieldDisicacheMask  = 0x100
)

// GetDisicache Set this bit to disable Icache.
func (r *RegisterRdrepeatdata0Type) GetDisicache() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldDisicacheMask) != 0
}

const (
	RegisterRdrepeatdata0FieldDisdcacheShift = 9
	RegisterRdrepeatdata0FieldDisdcacheMask  = 0x200
)

// GetDisdcache Set this bit to disable Dcache.
func (r *RegisterRdrepeatdata0Type) GetDisdcache() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldDisdcacheMask) != 0
}

const (
	RegisterRdrepeatdata0FieldDisdownloadicacheShift = 10
	RegisterRdrepeatdata0FieldDisdownloadicacheMask  = 0x400
)

// GetDisdownloadicache Disables Icache when SoC is in Download mode.
func (r *RegisterRdrepeatdata0Type) GetDisdownloadicache() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldDisdownloadicacheMask) != 0
}

const (
	RegisterRdrepeatdata0FieldDisdownloaddcacheShift = 11
	RegisterRdrepeatdata0FieldDisdownloaddcacheMask  = 0x800
)

// GetDisdownloaddcache Disables Dcache when SoC is in Download mode.
func (r *RegisterRdrepeatdata0Type) GetDisdownloaddcache() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldDisdownloaddcacheMask) != 0
}

const (
	RegisterRdrepeatdata0FieldDisforcedownloadShift = 12
	RegisterRdrepeatdata0FieldDisforcedownloadMask  = 0x1000
)

// GetDisforcedownload Set this bit to disable the function that forces chip into download mode.
func (r *RegisterRdrepeatdata0Type) GetDisforcedownload() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldDisforcedownloadMask) != 0
}

const (
	RegisterRdrepeatdata0FieldDisusbShift = 13
	RegisterRdrepeatdata0FieldDisusbMask  = 0x2000
)

// GetDisusb Set this bit to disable USB OTG function.
func (r *RegisterRdrepeatdata0Type) GetDisusb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldDisusbMask) != 0
}

const (
	RegisterRdrepeatdata0FieldDiscanShift = 14
	RegisterRdrepeatdata0FieldDiscanMask  = 0x4000
)

// GetDiscan Set this bit to disable the TWAI Controller function.
func (r *RegisterRdrepeatdata0Type) GetDiscan() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldDiscanMask) != 0
}

const (
	RegisterRdrepeatdata0FieldDisbootremapShift = 15
	RegisterRdrepeatdata0FieldDisbootremapMask  = 0x8000
)

// GetDisbootremap Disables capability to Remap RAM to ROM address space.
func (r *RegisterRdrepeatdata0Type) GetDisbootremap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldDisbootremapMask) != 0
}

const (
	RegisterRdrepeatdata0FieldRpt4reserved5Shift = 16
	RegisterRdrepeatdata0FieldRpt4reserved5Mask  = 0x10000
)

// GetRpt4reserved5 Reserved (used for four backups method).
func (r *RegisterRdrepeatdata0Type) GetRpt4reserved5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldRpt4reserved5Mask) != 0
}

const (
	RegisterRdrepeatdata0FieldSoftdisjtagShift = 17
	RegisterRdrepeatdata0FieldSoftdisjtagMask  = 0x20000
)

// GetSoftdisjtag Software disables JTAG. When software disabled, JTAG can be activated temporarily by HMAC peripheral.
func (r *RegisterRdrepeatdata0Type) GetSoftdisjtag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldSoftdisjtagMask) != 0
}

const (
	RegisterRdrepeatdata0FieldHarddisjtagShift = 18
	RegisterRdrepeatdata0FieldHarddisjtagMask  = 0x40000
)

// GetHarddisjtag Hardware disables JTAG permanently.
func (r *RegisterRdrepeatdata0Type) GetHarddisjtag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldHarddisjtagMask) != 0
}

const (
	RegisterRdrepeatdata0FieldDisdownloadmanualencryptShift = 19
	RegisterRdrepeatdata0FieldDisdownloadmanualencryptMask  = 0x80000
)

// GetDisdownloadmanualencrypt Disables flash encryption when in download boot modes.
func (r *RegisterRdrepeatdata0Type) GetDisdownloadmanualencrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldDisdownloadmanualencryptMask) != 0
}

const (
	RegisterRdrepeatdata0FieldUsbdrefhShift = 20
	RegisterRdrepeatdata0FieldUsbdrefhMask  = 0x300000
)

// GetUsbdrefh Controls single-end input threshold vrefh, 1.76 V to 2 V with step of 80 mV, stored in eFuse.
func (r *RegisterRdrepeatdata0Type) GetUsbdrefh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldUsbdrefhMask) >> RegisterRdrepeatdata0FieldUsbdrefhShift)
}

const (
	RegisterRdrepeatdata0FieldUsbdreflShift = 22
	RegisterRdrepeatdata0FieldUsbdreflMask  = 0xc00000
)

// GetUsbdrefl Controls single-end input threshold vrefl, 0.8 V to 1.04 V with step of 80 mV, stored in eFuse.
func (r *RegisterRdrepeatdata0Type) GetUsbdrefl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldUsbdreflMask) >> RegisterRdrepeatdata0FieldUsbdreflShift)
}

const (
	RegisterRdrepeatdata0FieldUsbexchgpinsShift = 24
	RegisterRdrepeatdata0FieldUsbexchgpinsMask  = 0x1000000
)

// GetUsbexchgpins Set this bit to exchange USB D+ and D- pins.
func (r *RegisterRdrepeatdata0Type) GetUsbexchgpins() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldUsbexchgpinsMask) != 0
}

const (
	RegisterRdrepeatdata0FieldExtphyenableShift = 25
	RegisterRdrepeatdata0FieldExtphyenableMask  = 0x2000000
)

// GetExtphyenable Set this bit to enable external USB PHY.
func (r *RegisterRdrepeatdata0Type) GetExtphyenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldExtphyenableMask) != 0
}

const (
	RegisterRdrepeatdata0FieldUsbforcenopersistShift = 26
	RegisterRdrepeatdata0FieldUsbforcenopersistMask  = 0x4000000
)

// GetUsbforcenopersist If set, forces USB BVALID to 1.
func (r *RegisterRdrepeatdata0Type) GetUsbforcenopersist() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldUsbforcenopersistMask) != 0
}

const (
	RegisterRdrepeatdata0FieldRpt4reserved0Shift = 27
	RegisterRdrepeatdata0FieldRpt4reserved0Mask  = 0x18000000
)

// GetRpt4reserved0 Reserved (used for four backups method).
func (r *RegisterRdrepeatdata0Type) GetRpt4reserved0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldRpt4reserved0Mask) >> RegisterRdrepeatdata0FieldRpt4reserved0Shift)
}

const (
	RegisterRdrepeatdata0FieldVddspimodecurlimShift = 29
	RegisterRdrepeatdata0FieldVddspimodecurlimMask  = 0x20000000
)

// GetVddspimodecurlim SPI regulator switches current limit mode.
func (r *RegisterRdrepeatdata0Type) GetVddspimodecurlim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldVddspimodecurlimMask) != 0
}

const (
	RegisterRdrepeatdata0FieldVddspidrefhShift = 30
	RegisterRdrepeatdata0FieldVddspidrefhMask  = 0xc0000000
)

// GetVddspidrefh SPI regulator high voltage reference.
func (r *RegisterRdrepeatdata0Type) GetVddspidrefh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldVddspidrefhMask) >> RegisterRdrepeatdata0FieldVddspidrefhShift)
}

// RegisterRdrepeatdata1Type Register 2 of BLOCK0.
type RegisterRdrepeatdata1Type uint32

func (r *RegisterRdrepeatdata1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdrepeatdata1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdrepeatdata1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdrepeatdata1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdrepeatdata1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdrepeatdata1FieldVddspidrefmShift = 0
	RegisterRdrepeatdata1FieldVddspidrefmMask  = 0x3
)

// GetVddspidrefm SPI regulator medium voltage reference.
func (r *RegisterRdrepeatdata1Type) GetVddspidrefm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldVddspidrefmMask) >> RegisterRdrepeatdata1FieldVddspidrefmShift)
}

const (
	RegisterRdrepeatdata1FieldVddspidreflShift = 2
	RegisterRdrepeatdata1FieldVddspidreflMask  = 0xc
)

// GetVddspidrefl SPI regulator low voltage reference.
func (r *RegisterRdrepeatdata1Type) GetVddspidrefl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldVddspidreflMask) >> RegisterRdrepeatdata1FieldVddspidreflShift)
}

const (
	RegisterRdrepeatdata1FieldVddspixpdShift = 4
	RegisterRdrepeatdata1FieldVddspixpdMask  = 0x10
)

// GetVddspixpd If VDD_SPI_FORCE is 1, this value determines if the VDD_SPI regulator is powered on.
func (r *RegisterRdrepeatdata1Type) GetVddspixpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldVddspixpdMask) != 0
}

const (
	RegisterRdrepeatdata1FieldVddspitiehShift = 5
	RegisterRdrepeatdata1FieldVddspitiehMask  = 0x20
)

// GetVddspitieh If VDD_SPI_FORCE is 1, determines VDD_SPI voltage. 0: VDD_SPI connects to 1.8 V LDO. 1: VDD_SPI connects to VDD_RTC_IO.
func (r *RegisterRdrepeatdata1Type) GetVddspitieh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldVddspitiehMask) != 0
}

const (
	RegisterRdrepeatdata1FieldVddspiforceShift = 6
	RegisterRdrepeatdata1FieldVddspiforceMask  = 0x40
)

// GetVddspiforce Set this bit to use XPD_VDD_PSI_REG and VDD_SPI_TIEH to configure VDD_SPI LDO.
func (r *RegisterRdrepeatdata1Type) GetVddspiforce() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldVddspiforceMask) != 0
}

const (
	RegisterRdrepeatdata1FieldVddspieninitShift = 7
	RegisterRdrepeatdata1FieldVddspieninitMask  = 0x80
)

// GetVddspieninit Set SPI regulator to 0 to configure init[1:0]=0.
func (r *RegisterRdrepeatdata1Type) GetVddspieninit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldVddspieninitMask) != 0
}

const (
	RegisterRdrepeatdata1FieldVddspiencurlimShift = 8
	RegisterRdrepeatdata1FieldVddspiencurlimMask  = 0x100
)

// GetVddspiencurlim Set SPI regulator to 1 to enable output current limit.
func (r *RegisterRdrepeatdata1Type) GetVddspiencurlim() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldVddspiencurlimMask) != 0
}

const (
	RegisterRdrepeatdata1FieldVddspidcurlimShift = 9
	RegisterRdrepeatdata1FieldVddspidcurlimMask  = 0xe00
)

// GetVddspidcurlim Tunes the current limit threshold of SPI regulator when tieh=0, about 800 mA/(8+d).
func (r *RegisterRdrepeatdata1Type) GetVddspidcurlim() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldVddspidcurlimMask) >> RegisterRdrepeatdata1FieldVddspidcurlimShift)
}

const (
	RegisterRdrepeatdata1FieldVddspiinitShift = 12
	RegisterRdrepeatdata1FieldVddspiinitMask  = 0x3000
)

// GetVddspiinit Adds resistor from LDO output to ground. 0: no resistance. 1: 6 K. 2: 4 K. 3: 2 K.
func (r *RegisterRdrepeatdata1Type) GetVddspiinit() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldVddspiinitMask) >> RegisterRdrepeatdata1FieldVddspiinitShift)
}

const (
	RegisterRdrepeatdata1FieldVddspidcapShift = 14
	RegisterRdrepeatdata1FieldVddspidcapMask  = 0xc000
)

// GetVddspidcap Prevents SPI regulator from overshoot.
func (r *RegisterRdrepeatdata1Type) GetVddspidcap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldVddspidcapMask) >> RegisterRdrepeatdata1FieldVddspidcapShift)
}

const (
	RegisterRdrepeatdata1FieldWdtdelayselShift = 16
	RegisterRdrepeatdata1FieldWdtdelayselMask  = 0x30000
)

// GetWdtdelaysel Selects RTC watchdog timeout threshold at startup. 0: 40,000 slow clock cycles. 1: 80,000 slow clock cycles. 2: 160,000 slow clock cycles. 3: 320,000 slow clock cycles.
func (r *RegisterRdrepeatdata1Type) GetWdtdelaysel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldWdtdelayselMask) >> RegisterRdrepeatdata1FieldWdtdelayselShift)
}

const (
	RegisterRdrepeatdata1FieldSpibootcryptcntShift = 18
	RegisterRdrepeatdata1FieldSpibootcryptcntMask  = 0x1c0000
)

// GetSpibootcryptcnt Enables encryption and decryption, when an SPI boot mode is set. Feature is enabled 1 or 3 bits are set in the eFuse, disabled otherwise.
func (r *RegisterRdrepeatdata1Type) GetSpibootcryptcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldSpibootcryptcntMask) >> RegisterRdrepeatdata1FieldSpibootcryptcntShift)
}

const (
	RegisterRdrepeatdata1FieldSecurebootkeyrevoke0Shift = 21
	RegisterRdrepeatdata1FieldSecurebootkeyrevoke0Mask  = 0x200000
)

// GetSecurebootkeyrevoke0 If set, revokes use of secure boot key digest 0.
func (r *RegisterRdrepeatdata1Type) GetSecurebootkeyrevoke0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldSecurebootkeyrevoke0Mask) != 0
}

const (
	RegisterRdrepeatdata1FieldSecurebootkeyrevoke1Shift = 22
	RegisterRdrepeatdata1FieldSecurebootkeyrevoke1Mask  = 0x400000
)

// GetSecurebootkeyrevoke1 If set, revokes use of secure boot key digest 1.
func (r *RegisterRdrepeatdata1Type) GetSecurebootkeyrevoke1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldSecurebootkeyrevoke1Mask) != 0
}

const (
	RegisterRdrepeatdata1FieldSecurebootkeyrevoke2Shift = 23
	RegisterRdrepeatdata1FieldSecurebootkeyrevoke2Mask  = 0x800000
)

// GetSecurebootkeyrevoke2 If set, revokes use of secure boot key digest 2.
func (r *RegisterRdrepeatdata1Type) GetSecurebootkeyrevoke2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldSecurebootkeyrevoke2Mask) != 0
}

const (
	RegisterRdrepeatdata1FieldKeypurpose0Shift = 24
	RegisterRdrepeatdata1FieldKeypurpose0Mask  = 0xf000000
)

// GetKeypurpose0 Purpose of KEY0. Refer to Table Key Purpose Values.
func (r *RegisterRdrepeatdata1Type) GetKeypurpose0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldKeypurpose0Mask) >> RegisterRdrepeatdata1FieldKeypurpose0Shift)
}

const (
	RegisterRdrepeatdata1FieldKeypurpose1Shift = 28
	RegisterRdrepeatdata1FieldKeypurpose1Mask  = 0xf0000000
)

// GetKeypurpose1 Purpose of KEY1. Refer to Table Key Purpose Values.
func (r *RegisterRdrepeatdata1Type) GetKeypurpose1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldKeypurpose1Mask) >> RegisterRdrepeatdata1FieldKeypurpose1Shift)
}

// RegisterRdrepeatdata2Type Register 3 of BLOCK0.
type RegisterRdrepeatdata2Type uint32

func (r *RegisterRdrepeatdata2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdrepeatdata2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdrepeatdata2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdrepeatdata2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdrepeatdata2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdrepeatdata2FieldKeypurpose2Shift = 0
	RegisterRdrepeatdata2FieldKeypurpose2Mask  = 0xf
)

// GetKeypurpose2 Purpose of KEY2. Refer to Table Key Purpose Values.
func (r *RegisterRdrepeatdata2Type) GetKeypurpose2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldKeypurpose2Mask) >> RegisterRdrepeatdata2FieldKeypurpose2Shift)
}

const (
	RegisterRdrepeatdata2FieldKeypurpose3Shift = 4
	RegisterRdrepeatdata2FieldKeypurpose3Mask  = 0xf0
)

// GetKeypurpose3 Purpose of KEY3. Refer to Table Key Purpose Values.
func (r *RegisterRdrepeatdata2Type) GetKeypurpose3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldKeypurpose3Mask) >> RegisterRdrepeatdata2FieldKeypurpose3Shift)
}

const (
	RegisterRdrepeatdata2FieldKeypurpose4Shift = 8
	RegisterRdrepeatdata2FieldKeypurpose4Mask  = 0xf00
)

// GetKeypurpose4 Purpose of KEY4. Refer to Table Key Purpose Values.
func (r *RegisterRdrepeatdata2Type) GetKeypurpose4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldKeypurpose4Mask) >> RegisterRdrepeatdata2FieldKeypurpose4Shift)
}

const (
	RegisterRdrepeatdata2FieldKeypurpose5Shift = 12
	RegisterRdrepeatdata2FieldKeypurpose5Mask  = 0xf000
)

// GetKeypurpose5 Purpose of KEY5. Refer to Table Key Purpose Values.
func (r *RegisterRdrepeatdata2Type) GetKeypurpose5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldKeypurpose5Mask) >> RegisterRdrepeatdata2FieldKeypurpose5Shift)
}

const (
	RegisterRdrepeatdata2FieldKeypurpose6Shift = 16
	RegisterRdrepeatdata2FieldKeypurpose6Mask  = 0xf0000
)

// GetKeypurpose6 Purpose of KEY6. Refer to Table Key Purpose Values.
func (r *RegisterRdrepeatdata2Type) GetKeypurpose6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldKeypurpose6Mask) >> RegisterRdrepeatdata2FieldKeypurpose6Shift)
}

const (
	RegisterRdrepeatdata2FieldSecurebootenShift = 20
	RegisterRdrepeatdata2FieldSecurebootenMask  = 0x100000
)

// GetSecurebooten Set this bit to enable secure boot.
func (r *RegisterRdrepeatdata2Type) GetSecurebooten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldSecurebootenMask) != 0
}

const (
	RegisterRdrepeatdata2FieldSecurebootaggressiverevokeShift = 21
	RegisterRdrepeatdata2FieldSecurebootaggressiverevokeMask  = 0x200000
)

// GetSecurebootaggressiverevoke Set this bit to enable aggressive secure boot key revocation mode.
func (r *RegisterRdrepeatdata2Type) GetSecurebootaggressiverevoke() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldSecurebootaggressiverevokeMask) != 0
}

const (
	RegisterRdrepeatdata2FieldRpt4reserved1Shift = 22
	RegisterRdrepeatdata2FieldRpt4reserved1Mask  = 0xfc00000
)

// GetRpt4reserved1 Reserved (used for four backups method).
func (r *RegisterRdrepeatdata2Type) GetRpt4reserved1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldRpt4reserved1Mask) >> RegisterRdrepeatdata2FieldRpt4reserved1Shift)
}

const (
	RegisterRdrepeatdata2FieldFlashtpuwShift = 28
	RegisterRdrepeatdata2FieldFlashtpuwMask  = 0xf0000000
)

// GetFlashtpuw Configures flash startup delay after SoC power-up, in unit of (ms/2). When the value is 15, delay is 7.5 ms.
func (r *RegisterRdrepeatdata2Type) GetFlashtpuw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldFlashtpuwMask) >> RegisterRdrepeatdata2FieldFlashtpuwShift)
}

// RegisterRdrepeatdata3Type Register 4 of BLOCK0.
type RegisterRdrepeatdata3Type uint32

func (r *RegisterRdrepeatdata3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdrepeatdata3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdrepeatdata3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdrepeatdata3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdrepeatdata3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdrepeatdata3FieldDisdownloadmodeShift = 0
	RegisterRdrepeatdata3FieldDisdownloadmodeMask  = 0x1
)

// GetDisdownloadmode Set this bit to disable all download boot modes.
func (r *RegisterRdrepeatdata3Type) GetDisdownloadmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldDisdownloadmodeMask) != 0
}

const (
	RegisterRdrepeatdata3FieldDislegacyspibootShift = 1
	RegisterRdrepeatdata3FieldDislegacyspibootMask  = 0x2
)

// GetDislegacyspiboot Set this bit to disable Legacy SPI boot mode.
func (r *RegisterRdrepeatdata3Type) GetDislegacyspiboot() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldDislegacyspibootMask) != 0
}

const (
	RegisterRdrepeatdata3FieldUartprintchannelShift = 2
	RegisterRdrepeatdata3FieldUartprintchannelMask  = 0x4
)

// GetUartprintchannel Selects the default UART for printing boot messages. 0: UART0. 1: UART1.
func (r *RegisterRdrepeatdata3Type) GetUartprintchannel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldUartprintchannelMask) != 0
}

const (
	RegisterRdrepeatdata3FieldRpt4reserved3Shift = 3
	RegisterRdrepeatdata3FieldRpt4reserved3Mask  = 0x8
)

// GetRpt4reserved3 Reserved (used for four backups method).
func (r *RegisterRdrepeatdata3Type) GetRpt4reserved3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldRpt4reserved3Mask) != 0
}

const (
	RegisterRdrepeatdata3FieldDisusbdownloadmodeShift = 4
	RegisterRdrepeatdata3FieldDisusbdownloadmodeMask  = 0x10
)

// GetDisusbdownloadmode Set this bit to disable use of USB OTG in UART download boot mode.
func (r *RegisterRdrepeatdata3Type) GetDisusbdownloadmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldDisusbdownloadmodeMask) != 0
}

const (
	RegisterRdrepeatdata3FieldEnablesecuritydownloadShift = 5
	RegisterRdrepeatdata3FieldEnablesecuritydownloadMask  = 0x20
)

// GetEnablesecuritydownload Set this bit to enable secure UART download mode (read/write flash only).
func (r *RegisterRdrepeatdata3Type) GetEnablesecuritydownload() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldEnablesecuritydownloadMask) != 0
}

const (
	RegisterRdrepeatdata3FieldUartprintcontrolShift = 6
	RegisterRdrepeatdata3FieldUartprintcontrolMask  = 0xc0
)

// GetUartprintcontrol Set the default UART boot message output mode. 00: Enabled. 01: Enable when GPIO46 is low at reset. 10: Enable when GPIO46 is high at reset. 11: Disabled.
func (r *RegisterRdrepeatdata3Type) GetUartprintcontrol() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldUartprintcontrolMask) >> RegisterRdrepeatdata3FieldUartprintcontrolShift)
}

const (
	RegisterRdrepeatdata3FieldPinpowerselectionShift = 8
	RegisterRdrepeatdata3FieldPinpowerselectionMask  = 0x100
)

// GetPinpowerselection Set default power supply for GPIO33-GPIO37, set when SPI flash is initialized. 0: VDD3P3_CPU. 1: VDD_SPI.
func (r *RegisterRdrepeatdata3Type) GetPinpowerselection() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldPinpowerselectionMask) != 0
}

const (
	RegisterRdrepeatdata3FieldFlashtypeShift = 9
	RegisterRdrepeatdata3FieldFlashtypeMask  = 0x200
)

// GetFlashtype SPI flash type. 0: maximum four data lines, 1: eight data lines.
func (r *RegisterRdrepeatdata3Type) GetFlashtype() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldFlashtypeMask) != 0
}

const (
	RegisterRdrepeatdata3FieldForcesendresumeShift = 10
	RegisterRdrepeatdata3FieldForcesendresumeMask  = 0x400
)

// GetForcesendresume If set, forces ROM code to send an SPI flash resume command during SPI boot.
func (r *RegisterRdrepeatdata3Type) GetForcesendresume() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldForcesendresumeMask) != 0
}

const (
	RegisterRdrepeatdata3FieldSecureversionShift = 11
	RegisterRdrepeatdata3FieldSecureversionMask  = 0x7fff800
)

// GetSecureversion Secure version (used by ESP-IDF anti-rollback feature).
func (r *RegisterRdrepeatdata3Type) GetSecureversion() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldSecureversionMask) >> RegisterRdrepeatdata3FieldSecureversionShift)
}

const (
	RegisterRdrepeatdata3FieldRpt4reserved2Shift = 27
	RegisterRdrepeatdata3FieldRpt4reserved2Mask  = 0xf8000000
)

// GetRpt4reserved2 Reserved (used for four backups method).
func (r *RegisterRdrepeatdata3Type) GetRpt4reserved2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldRpt4reserved2Mask) >> RegisterRdrepeatdata3FieldRpt4reserved2Shift)
}

// RegisterRdrepeatdata4Type Register 5 of BLOCK0.
type RegisterRdrepeatdata4Type uint32

func (r *RegisterRdrepeatdata4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdrepeatdata4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdrepeatdata4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdrepeatdata4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdrepeatdata4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdrepeatdata4FieldRpt4reserved4Shift = 0
	RegisterRdrepeatdata4FieldRpt4reserved4Mask  = 0xffffff
)

// GetRpt4reserved4 Reserved (used for four backups method).
func (r *RegisterRdrepeatdata4Type) GetRpt4reserved4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata4FieldRpt4reserved4Mask) >> RegisterRdrepeatdata4FieldRpt4reserved4Shift)
}

// RegisterRdmacspisys0Type Register 0 of BLOCK1.
type RegisterRdmacspisys0Type uint32

func (r *RegisterRdmacspisys0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdmacspisys0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdmacspisys0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdmacspisys0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdmacspisys0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdmacspisys0FieldMac0Shift = 0
	RegisterRdmacspisys0FieldMac0Mask  = 0xffffffff
)

// GetMac0 Stores the low 32 bits of MAC address.
func (r *RegisterRdmacspisys0Type) GetMac0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdmacspisys0FieldMac0Mask) >> RegisterRdmacspisys0FieldMac0Shift)
}

// RegisterRdmacspisys1Type Register 1 of BLOCK1.
type RegisterRdmacspisys1Type uint32

func (r *RegisterRdmacspisys1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdmacspisys1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdmacspisys1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdmacspisys1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdmacspisys1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdmacspisys1FieldMac1Shift = 0
	RegisterRdmacspisys1FieldMac1Mask  = 0xffff
)

// GetMac1 Stores the high 16 bits of MAC address.
func (r *RegisterRdmacspisys1Type) GetMac1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRdmacspisys1FieldMac1Mask) >> RegisterRdmacspisys1FieldMac1Shift)
}

const (
	RegisterRdmacspisys1FieldSpipadconf0Shift = 16
	RegisterRdmacspisys1FieldSpipadconf0Mask  = 0xffff0000
)

// GetSpipadconf0 Stores the zeroth part of SPI_PAD_CONF.
func (r *RegisterRdmacspisys1Type) GetSpipadconf0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRdmacspisys1FieldSpipadconf0Mask) >> RegisterRdmacspisys1FieldSpipadconf0Shift)
}

// RegisterRdmacspisys2Type Register 2 of BLOCK1.
type RegisterRdmacspisys2Type uint32

func (r *RegisterRdmacspisys2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdmacspisys2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdmacspisys2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdmacspisys2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdmacspisys2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdmacspisys2FieldSpipadconf1Shift = 0
	RegisterRdmacspisys2FieldSpipadconf1Mask  = 0xffffffff
)

// GetSpipadconf1 Stores the first part of SPI_PAD_CONF.
func (r *RegisterRdmacspisys2Type) GetSpipadconf1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdmacspisys2FieldSpipadconf1Mask) >> RegisterRdmacspisys2FieldSpipadconf1Shift)
}

// RegisterRdmacspisys3Type Register 3 of BLOCK1.
type RegisterRdmacspisys3Type uint32

func (r *RegisterRdmacspisys3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdmacspisys3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdmacspisys3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdmacspisys3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdmacspisys3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdmacspisys3FieldSpipadconf2Shift = 0
	RegisterRdmacspisys3FieldSpipadconf2Mask  = 0x3ffff
)

// GetSpipadconf2 Stores the second part of SPI_PAD_CONF.
func (r *RegisterRdmacspisys3Type) GetSpipadconf2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdmacspisys3FieldSpipadconf2Mask) >> RegisterRdmacspisys3FieldSpipadconf2Shift)
}

const (
	RegisterRdmacspisys3FieldSysdatapart00Shift = 18
	RegisterRdmacspisys3FieldSysdatapart00Mask  = 0xfffc0000
)

// GetSysdatapart00 Stores the zeroth part of the zeroth part of system data.
func (r *RegisterRdmacspisys3Type) GetSysdatapart00() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRdmacspisys3FieldSysdatapart00Mask) >> RegisterRdmacspisys3FieldSysdatapart00Shift)
}

// RegisterRdmacspisys4Type Register 4 of BLOCK1.
type RegisterRdmacspisys4Type uint32

func (r *RegisterRdmacspisys4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdmacspisys4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdmacspisys4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdmacspisys4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdmacspisys4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdmacspisys4FieldSysdatapart01Shift = 0
	RegisterRdmacspisys4FieldSysdatapart01Mask  = 0xffffffff
)

// GetSysdatapart01 Stores the fist part of the zeroth part of system data.
func (r *RegisterRdmacspisys4Type) GetSysdatapart01() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdmacspisys4FieldSysdatapart01Mask) >> RegisterRdmacspisys4FieldSysdatapart01Shift)
}

// RegisterRdmacspisys5Type Register 5 of BLOCK1.
type RegisterRdmacspisys5Type uint32

func (r *RegisterRdmacspisys5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdmacspisys5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdmacspisys5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdmacspisys5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdmacspisys5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdmacspisys5FieldSysdatapart02Shift = 0
	RegisterRdmacspisys5FieldSysdatapart02Mask  = 0xffffffff
)

// GetSysdatapart02 Stores the second part of the zeroth part of system data.
func (r *RegisterRdmacspisys5Type) GetSysdatapart02() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdmacspisys5FieldSysdatapart02Mask) >> RegisterRdmacspisys5FieldSysdatapart02Shift)
}

// RegisterRdsysdatapart1Type Register %s of BLOCK2 (system).
type RegisterRdsysdatapart1Type uint32

func (r *RegisterRdsysdatapart1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsysdatapart1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsysdatapart1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsysdatapart1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsysdatapart1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsysdatapart1FieldSysdatapart1Shift = 0
	RegisterRdsysdatapart1FieldSysdatapart1Mask  = 0xffffffff
)

// GetSysdatapart1 Stores the %sth 32 bits of the first part of system data.
func (r *RegisterRdsysdatapart1Type) GetSysdatapart1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsysdatapart1FieldSysdatapart1Mask) >> RegisterRdsysdatapart1FieldSysdatapart1Shift)
}

// RegisterRdusrdataType Register %s of BLOCK3 (user).
type RegisterRdusrdataType uint32

func (r *RegisterRdusrdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdusrdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdusrdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdusrdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdusrdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdusrdataFieldUsrdataShift = 0
	RegisterRdusrdataFieldUsrdataMask  = 0xffffffff
)

// GetUsrdata Stores the %sth 32 bits of BLOCK3 (user).
func (r *RegisterRdusrdataType) GetUsrdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdusrdataFieldUsrdataMask) >> RegisterRdusrdataFieldUsrdataShift)
}

// RegisterRdkey0dataType Register %s of BLOCK4 (KEY0).
type RegisterRdkey0dataType uint32

func (r *RegisterRdkey0dataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey0dataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey0dataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey0dataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey0dataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey0dataFieldKey0dataShift = 0
	RegisterRdkey0dataFieldKey0dataMask  = 0xffffffff
)

// GetKey0data Stores the %sth 32 bits of KEY0.
func (r *RegisterRdkey0dataType) GetKey0data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey0dataFieldKey0dataMask) >> RegisterRdkey0dataFieldKey0dataShift)
}

// RegisterRdkey1dataType Register %s of BLOCK5 (KEY1).
type RegisterRdkey1dataType uint32

func (r *RegisterRdkey1dataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey1dataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey1dataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey1dataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey1dataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey1dataFieldKey1dataShift = 0
	RegisterRdkey1dataFieldKey1dataMask  = 0xffffffff
)

// GetKey1data Stores the %sth 32 bits of KEY1.
func (r *RegisterRdkey1dataType) GetKey1data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey1dataFieldKey1dataMask) >> RegisterRdkey1dataFieldKey1dataShift)
}

// RegisterRdkey2dataType Register %s of BLOCK6 (KEY2).
type RegisterRdkey2dataType uint32

func (r *RegisterRdkey2dataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey2dataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey2dataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey2dataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey2dataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey2dataFieldKey2dataShift = 0
	RegisterRdkey2dataFieldKey2dataMask  = 0xffffffff
)

// GetKey2data Stores the %sth 32 bits of KEY2.
func (r *RegisterRdkey2dataType) GetKey2data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey2dataFieldKey2dataMask) >> RegisterRdkey2dataFieldKey2dataShift)
}

// RegisterRdkey3dataType Register %s of BLOCK7 (KEY3).
type RegisterRdkey3dataType uint32

func (r *RegisterRdkey3dataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey3dataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey3dataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey3dataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey3dataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey3dataFieldKey3dataShift = 0
	RegisterRdkey3dataFieldKey3dataMask  = 0xffffffff
)

// GetKey3data Stores the %sth 32 bits of KEY3.
func (r *RegisterRdkey3dataType) GetKey3data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey3dataFieldKey3dataMask) >> RegisterRdkey3dataFieldKey3dataShift)
}

// RegisterRdkey4dataType Register %s of BLOCK8 (KEY4).
type RegisterRdkey4dataType uint32

func (r *RegisterRdkey4dataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey4dataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey4dataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey4dataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey4dataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey4dataFieldKey4dataShift = 0
	RegisterRdkey4dataFieldKey4dataMask  = 0xffffffff
)

// GetKey4data Stores the %sth 32 bits of KEY4.
func (r *RegisterRdkey4dataType) GetKey4data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey4dataFieldKey4dataMask) >> RegisterRdkey4dataFieldKey4dataShift)
}

// RegisterRdkey5dataType Register %s of BLOCK9 (KEY5).
type RegisterRdkey5dataType uint32

func (r *RegisterRdkey5dataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey5dataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey5dataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey5dataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey5dataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey5dataFieldKey5dataShift = 0
	RegisterRdkey5dataFieldKey5dataMask  = 0xffffffff
)

// GetKey5data Stores the %sth 32 bits of KEY5.
func (r *RegisterRdkey5dataType) GetKey5data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey5dataFieldKey5dataMask) >> RegisterRdkey5dataFieldKey5dataShift)
}

// RegisterRdsysdatapart2Type Register %s of BLOCK10 (system).
type RegisterRdsysdatapart2Type uint32

func (r *RegisterRdsysdatapart2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsysdatapart2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsysdatapart2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsysdatapart2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsysdatapart2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsysdatapart2FieldSysdatapart2Shift = 0
	RegisterRdsysdatapart2FieldSysdatapart2Mask  = 0xffffffff
)

// GetSysdatapart2 Stores the %sth 32 bits of the 2nd part of system data.
func (r *RegisterRdsysdatapart2Type) GetSysdatapart2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsysdatapart2FieldSysdatapart2Mask) >> RegisterRdsysdatapart2FieldSysdatapart2Shift)
}

// RegisterRdrepeaterr0Type Programming error record register 0 of BLOCK0.
type RegisterRdrepeaterr0Type uint32

func (r *RegisterRdrepeaterr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdrepeaterr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdrepeaterr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdrepeaterr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdrepeaterr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdrepeaterr0FieldRddiserrShift = 0
	RegisterRdrepeaterr0FieldRddiserrMask  = 0x7f
)

// GetRddiserr Any bit equal to 1 denotes a programming error in EFUSE_RD_DIS.
func (r *RegisterRdrepeaterr0Type) GetRddiserr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldRddiserrMask) >> RegisterRdrepeaterr0FieldRddiserrShift)
}

const (
	RegisterRdrepeaterr0FieldDisrtcrambooterrShift = 7
	RegisterRdrepeaterr0FieldDisrtcrambooterrMask  = 0x80
)

// GetDisrtcrambooterr Any bit equal to 1 denotes a programming error in EFUSE_DIS_RTC_RAM_BOOT.
func (r *RegisterRdrepeaterr0Type) GetDisrtcrambooterr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisrtcrambooterrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDisicacheerrShift = 8
	RegisterRdrepeaterr0FieldDisicacheerrMask  = 0x100
)

// GetDisicacheerr Any bit equal to 1 denotes a programming error in EFUSE_DIS_ICACHE.
func (r *RegisterRdrepeaterr0Type) GetDisicacheerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisicacheerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDisdcacheerrShift = 9
	RegisterRdrepeaterr0FieldDisdcacheerrMask  = 0x200
)

// GetDisdcacheerr Any bit equal to 1 denotes a programming error in EFUSE_DIS_DCACHE.
func (r *RegisterRdrepeaterr0Type) GetDisdcacheerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisdcacheerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDisdownloadicacheerrShift = 10
	RegisterRdrepeaterr0FieldDisdownloadicacheerrMask  = 0x400
)

// GetDisdownloadicacheerr Any bit equal to 1 denotes a programming error in EFUSE_DIS_DOWNLOAD_ICACHE.
func (r *RegisterRdrepeaterr0Type) GetDisdownloadicacheerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisdownloadicacheerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDisdownloaddcacheerrShift = 11
	RegisterRdrepeaterr0FieldDisdownloaddcacheerrMask  = 0x800
)

// GetDisdownloaddcacheerr Any bit equal to 1 denotes a programming error in EFUSE_DIS_DOWNLOAD_DCACHE.
func (r *RegisterRdrepeaterr0Type) GetDisdownloaddcacheerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisdownloaddcacheerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDisforcedownloaderrShift = 12
	RegisterRdrepeaterr0FieldDisforcedownloaderrMask  = 0x1000
)

// GetDisforcedownloaderr Any bit equal to 1 denotes a programming error in EFUSE_DIS_FORCE_DOWNLOAD.
func (r *RegisterRdrepeaterr0Type) GetDisforcedownloaderr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisforcedownloaderrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDisusberrShift = 13
	RegisterRdrepeaterr0FieldDisusberrMask  = 0x2000
)

// GetDisusberr Any bit equal to 1 denotes a programming error in EFUSE_DIS_USB.
func (r *RegisterRdrepeaterr0Type) GetDisusberr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisusberrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDiscanerrShift = 14
	RegisterRdrepeaterr0FieldDiscanerrMask  = 0x4000
)

// GetDiscanerr Any bit equal to 1 denotes a programming error in EFUSE_DIS_CAN.
func (r *RegisterRdrepeaterr0Type) GetDiscanerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDiscanerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDisbootremaperrShift = 15
	RegisterRdrepeaterr0FieldDisbootremaperrMask  = 0x8000
)

// GetDisbootremaperr Any bit equal to 1 denotes a programming error in EFUSE_DIS_BOOT_REMAP.
func (r *RegisterRdrepeaterr0Type) GetDisbootremaperr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisbootremaperrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldRpt4reserved5errShift = 16
	RegisterRdrepeaterr0FieldRpt4reserved5errMask  = 0x10000
)

// GetRpt4reserved5err Any bit equal to 1 denotes a programming error in EFUSE_RPT4_RESERVED5.
func (r *RegisterRdrepeaterr0Type) GetRpt4reserved5err() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldRpt4reserved5errMask) != 0
}

const (
	RegisterRdrepeaterr0FieldSoftdisjtagerrShift = 17
	RegisterRdrepeaterr0FieldSoftdisjtagerrMask  = 0x20000
)

// GetSoftdisjtagerr Any bit equal to 1 denotes a programming error in EFUSE_SOFT_DIS_JTAG.
func (r *RegisterRdrepeaterr0Type) GetSoftdisjtagerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldSoftdisjtagerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldHarddisjtagerrShift = 18
	RegisterRdrepeaterr0FieldHarddisjtagerrMask  = 0x40000
)

// GetHarddisjtagerr Any bit equal to 1 denotes a programming error in EFUSE_HARD_DIS_JTAG.
func (r *RegisterRdrepeaterr0Type) GetHarddisjtagerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldHarddisjtagerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDisdownloadmanualencrypterrShift = 19
	RegisterRdrepeaterr0FieldDisdownloadmanualencrypterrMask  = 0x80000
)

// GetDisdownloadmanualencrypterr Any bit equal to 1 denotes a programming error in EFUSE_DIS_DOWNLOAD_MANUAL_ENCRYPT.
func (r *RegisterRdrepeaterr0Type) GetDisdownloadmanualencrypterr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisdownloadmanualencrypterrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldUsbdrefherrShift = 20
	RegisterRdrepeaterr0FieldUsbdrefherrMask  = 0x300000
)

// GetUsbdrefherr Any bit equal to 1 denotes a programming error in EFUSE_USB_DREFH.
func (r *RegisterRdrepeaterr0Type) GetUsbdrefherr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldUsbdrefherrMask) >> RegisterRdrepeaterr0FieldUsbdrefherrShift)
}

const (
	RegisterRdrepeaterr0FieldUsbdreflerrShift = 22
	RegisterRdrepeaterr0FieldUsbdreflerrMask  = 0xc00000
)

// GetUsbdreflerr Any bit equal to 1 denotes a programming error in EFUSE_USB_DREFL.
func (r *RegisterRdrepeaterr0Type) GetUsbdreflerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldUsbdreflerrMask) >> RegisterRdrepeaterr0FieldUsbdreflerrShift)
}

const (
	RegisterRdrepeaterr0FieldUsbexchgpinserrShift = 24
	RegisterRdrepeaterr0FieldUsbexchgpinserrMask  = 0x1000000
)

// GetUsbexchgpinserr Any bit equal to 1 denotes a programming error in EFUSE_USB_EXCHG_PINS.
func (r *RegisterRdrepeaterr0Type) GetUsbexchgpinserr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldUsbexchgpinserrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldExtphyenableerrShift = 25
	RegisterRdrepeaterr0FieldExtphyenableerrMask  = 0x2000000
)

// GetExtphyenableerr Any bit equal to 1 denotes a programming error in EFUSE_EXT_PHY_ENABLE.
func (r *RegisterRdrepeaterr0Type) GetExtphyenableerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldExtphyenableerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldUsbforcenopersisterrShift = 26
	RegisterRdrepeaterr0FieldUsbforcenopersisterrMask  = 0x4000000
)

// GetUsbforcenopersisterr Any bit equal to 1 denotes a programming error in EFUSE_USB_FORCE_NOPERSIST.
func (r *RegisterRdrepeaterr0Type) GetUsbforcenopersisterr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldUsbforcenopersisterrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldRpt4reserved0errShift = 27
	RegisterRdrepeaterr0FieldRpt4reserved0errMask  = 0x18000000
)

// GetRpt4reserved0err Any bit equal to 1 denotes a programming error in EFUSE_RPT4_RESERVED0.
func (r *RegisterRdrepeaterr0Type) GetRpt4reserved0err() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldRpt4reserved0errMask) >> RegisterRdrepeaterr0FieldRpt4reserved0errShift)
}

const (
	RegisterRdrepeaterr0FieldVddspimodecurlimerrShift = 29
	RegisterRdrepeaterr0FieldVddspimodecurlimerrMask  = 0x20000000
)

// GetVddspimodecurlimerr Any bit equal to 1 denotes a programming error in EFUSE_VDD_SPI_MODECURLIM.
func (r *RegisterRdrepeaterr0Type) GetVddspimodecurlimerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldVddspimodecurlimerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldVddspidrefherrShift = 30
	RegisterRdrepeaterr0FieldVddspidrefherrMask  = 0xc0000000
)

// GetVddspidrefherr Any bit equal to 1 denotes a programming error in EFUSE_VDD_SPI_DREFH.
func (r *RegisterRdrepeaterr0Type) GetVddspidrefherr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldVddspidrefherrMask) >> RegisterRdrepeaterr0FieldVddspidrefherrShift)
}

// RegisterRdrepeaterr1Type Programming error record register 1 of BLOCK0.
type RegisterRdrepeaterr1Type uint32

func (r *RegisterRdrepeaterr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdrepeaterr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdrepeaterr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdrepeaterr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdrepeaterr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdrepeaterr1FieldVddspidrefmerrShift = 0
	RegisterRdrepeaterr1FieldVddspidrefmerrMask  = 0x3
)

// GetVddspidrefmerr Any bit equal to 1 denotes a programming error in EFUSE_VDD_SPI_DREFM.
func (r *RegisterRdrepeaterr1Type) GetVddspidrefmerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspidrefmerrMask) >> RegisterRdrepeaterr1FieldVddspidrefmerrShift)
}

const (
	RegisterRdrepeaterr1FieldVddspidreflerrShift = 2
	RegisterRdrepeaterr1FieldVddspidreflerrMask  = 0xc
)

// GetVddspidreflerr Any bit equal to 1 denotes a programming error in EFUSE_VDD_SPI_DREFL.
func (r *RegisterRdrepeaterr1Type) GetVddspidreflerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspidreflerrMask) >> RegisterRdrepeaterr1FieldVddspidreflerrShift)
}

const (
	RegisterRdrepeaterr1FieldVddspixpderrShift = 4
	RegisterRdrepeaterr1FieldVddspixpderrMask  = 0x10
)

// GetVddspixpderr Any bit equal to 1 denotes a programming error in EFUSE_VDD_SPI_XPD.
func (r *RegisterRdrepeaterr1Type) GetVddspixpderr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspixpderrMask) != 0
}

const (
	RegisterRdrepeaterr1FieldVddspitieherrShift = 5
	RegisterRdrepeaterr1FieldVddspitieherrMask  = 0x20
)

// GetVddspitieherr Any bit equal to 1 denotes a programming error in EFUSE_VDD_SPI_TIEH.
func (r *RegisterRdrepeaterr1Type) GetVddspitieherr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspitieherrMask) != 0
}

const (
	RegisterRdrepeaterr1FieldVddspiforceerrShift = 6
	RegisterRdrepeaterr1FieldVddspiforceerrMask  = 0x40
)

// GetVddspiforceerr Any bit equal to 1 denotes a programming error in EFUSE_VDD_SPI_FORCE.
func (r *RegisterRdrepeaterr1Type) GetVddspiforceerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspiforceerrMask) != 0
}

const (
	RegisterRdrepeaterr1FieldVddspieniniterrShift = 7
	RegisterRdrepeaterr1FieldVddspieniniterrMask  = 0x80
)

// GetVddspieniniterr Any bit equal to 1 denotes a programming error in EFUSE_VDD_SPI_EN_INIT.
func (r *RegisterRdrepeaterr1Type) GetVddspieniniterr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspieniniterrMask) != 0
}

const (
	RegisterRdrepeaterr1FieldVddspiencurlimerrShift = 8
	RegisterRdrepeaterr1FieldVddspiencurlimerrMask  = 0x100
)

// GetVddspiencurlimerr Any bit equal to 1 denotes a programming error in EFUSE_VDD_SPI_ENCURLIM.
func (r *RegisterRdrepeaterr1Type) GetVddspiencurlimerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspiencurlimerrMask) != 0
}

const (
	RegisterRdrepeaterr1FieldVddspidcurlimerrShift = 9
	RegisterRdrepeaterr1FieldVddspidcurlimerrMask  = 0xe00
)

// GetVddspidcurlimerr Any bit equal to 1 denotes a programming error in EFUSE_VDD_SPI_DCURLIM.
func (r *RegisterRdrepeaterr1Type) GetVddspidcurlimerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspidcurlimerrMask) >> RegisterRdrepeaterr1FieldVddspidcurlimerrShift)
}

const (
	RegisterRdrepeaterr1FieldVddspiiniterrShift = 12
	RegisterRdrepeaterr1FieldVddspiiniterrMask  = 0x3000
)

// GetVddspiiniterr Any bit equal to 1 denotes a programming error in EFUSE_VDD_SPI_INIT.
func (r *RegisterRdrepeaterr1Type) GetVddspiiniterr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspiiniterrMask) >> RegisterRdrepeaterr1FieldVddspiiniterrShift)
}

const (
	RegisterRdrepeaterr1FieldVddspidcaperrShift = 14
	RegisterRdrepeaterr1FieldVddspidcaperrMask  = 0xc000
)

// GetVddspidcaperr Any bit equal to 1 denotes a programming error in EFUSE_VDD_SPI_DCAP.
func (r *RegisterRdrepeaterr1Type) GetVddspidcaperr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspidcaperrMask) >> RegisterRdrepeaterr1FieldVddspidcaperrShift)
}

const (
	RegisterRdrepeaterr1FieldWdtdelayselerrShift = 16
	RegisterRdrepeaterr1FieldWdtdelayselerrMask  = 0x30000
)

// GetWdtdelayselerr Any bit equal to 1 denotes a programming error in EFUSE_WDT_DELAY_SEL.
func (r *RegisterRdrepeaterr1Type) GetWdtdelayselerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldWdtdelayselerrMask) >> RegisterRdrepeaterr1FieldWdtdelayselerrShift)
}

const (
	RegisterRdrepeaterr1FieldSpibootcryptcnterrShift = 18
	RegisterRdrepeaterr1FieldSpibootcryptcnterrMask  = 0x1c0000
)

// GetSpibootcryptcnterr Any bit equal to 1 denotes a programming error in EFUSE_SPI_BOOT_CRYPT_CNT.
func (r *RegisterRdrepeaterr1Type) GetSpibootcryptcnterr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldSpibootcryptcnterrMask) >> RegisterRdrepeaterr1FieldSpibootcryptcnterrShift)
}

const (
	RegisterRdrepeaterr1FieldSecurebootkeyrevoke0errShift = 21
	RegisterRdrepeaterr1FieldSecurebootkeyrevoke0errMask  = 0x200000
)

// GetSecurebootkeyrevoke0err Any bit equal to 1 denotes a programming error in EFUSE_SECURE_BOOT_KEY_REVOKE0.
func (r *RegisterRdrepeaterr1Type) GetSecurebootkeyrevoke0err() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldSecurebootkeyrevoke0errMask) != 0
}

const (
	RegisterRdrepeaterr1FieldSecurebootkeyrevoke1errShift = 22
	RegisterRdrepeaterr1FieldSecurebootkeyrevoke1errMask  = 0x400000
)

// GetSecurebootkeyrevoke1err Any bit equal to 1 denotes a programming error in EFUSE_SECURE_BOOT_KEY_REVOKE1.
func (r *RegisterRdrepeaterr1Type) GetSecurebootkeyrevoke1err() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldSecurebootkeyrevoke1errMask) != 0
}

const (
	RegisterRdrepeaterr1FieldSecurebootkeyrevoke2errShift = 23
	RegisterRdrepeaterr1FieldSecurebootkeyrevoke2errMask  = 0x800000
)

// GetSecurebootkeyrevoke2err Any bit equal to 1 denotes a programming error in EFUSE_SECURE_BOOT_KEY_REVOKE2.
func (r *RegisterRdrepeaterr1Type) GetSecurebootkeyrevoke2err() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldSecurebootkeyrevoke2errMask) != 0
}

const (
	RegisterRdrepeaterr1FieldKeypurpose0errShift = 24
	RegisterRdrepeaterr1FieldKeypurpose0errMask  = 0xf000000
)

// GetKeypurpose0err Any bit equal to 1 denotes a programming error in EFUSE_KEY_PURPOSE_0.
func (r *RegisterRdrepeaterr1Type) GetKeypurpose0err() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldKeypurpose0errMask) >> RegisterRdrepeaterr1FieldKeypurpose0errShift)
}

const (
	RegisterRdrepeaterr1FieldKeypurpose1errShift = 28
	RegisterRdrepeaterr1FieldKeypurpose1errMask  = 0xf0000000
)

// GetKeypurpose1err Any bit equal to 1 denotes a programming error in EFUSE_KEY_PURPOSE_1.
func (r *RegisterRdrepeaterr1Type) GetKeypurpose1err() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldKeypurpose1errMask) >> RegisterRdrepeaterr1FieldKeypurpose1errShift)
}

// RegisterRdrepeaterr2Type Programming error record register 2 of BLOCK0.
type RegisterRdrepeaterr2Type uint32

func (r *RegisterRdrepeaterr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdrepeaterr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdrepeaterr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdrepeaterr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdrepeaterr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdrepeaterr2FieldKeypurpose2errShift = 0
	RegisterRdrepeaterr2FieldKeypurpose2errMask  = 0xf
)

// GetKeypurpose2err Any bit equal to 1 denotes a programming error in EFUSE_KEY_PURPOSE_2.
func (r *RegisterRdrepeaterr2Type) GetKeypurpose2err() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldKeypurpose2errMask) >> RegisterRdrepeaterr2FieldKeypurpose2errShift)
}

const (
	RegisterRdrepeaterr2FieldKeypurpose3errShift = 4
	RegisterRdrepeaterr2FieldKeypurpose3errMask  = 0xf0
)

// GetKeypurpose3err Any bit equal to 1 denotes a programming error in EFUSE_KEY_PURPOSE_3.
func (r *RegisterRdrepeaterr2Type) GetKeypurpose3err() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldKeypurpose3errMask) >> RegisterRdrepeaterr2FieldKeypurpose3errShift)
}

const (
	RegisterRdrepeaterr2FieldKeypurpose4errShift = 8
	RegisterRdrepeaterr2FieldKeypurpose4errMask  = 0xf00
)

// GetKeypurpose4err Any bit equal to 1 denotes a programming error in EFUSE_KEY_PURPOSE_4.
func (r *RegisterRdrepeaterr2Type) GetKeypurpose4err() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldKeypurpose4errMask) >> RegisterRdrepeaterr2FieldKeypurpose4errShift)
}

const (
	RegisterRdrepeaterr2FieldKeypurpose5errShift = 12
	RegisterRdrepeaterr2FieldKeypurpose5errMask  = 0xf000
)

// GetKeypurpose5err Any bit equal to 1 denotes a programming error in EFUSE_KEY_PURPOSE_5.
func (r *RegisterRdrepeaterr2Type) GetKeypurpose5err() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldKeypurpose5errMask) >> RegisterRdrepeaterr2FieldKeypurpose5errShift)
}

const (
	RegisterRdrepeaterr2FieldKeypurpose6errShift = 16
	RegisterRdrepeaterr2FieldKeypurpose6errMask  = 0xf0000
)

// GetKeypurpose6err Any bit equal to 1 denotes a programming error in EFUSE_KEY_PURPOSE_6.
func (r *RegisterRdrepeaterr2Type) GetKeypurpose6err() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldKeypurpose6errMask) >> RegisterRdrepeaterr2FieldKeypurpose6errShift)
}

const (
	RegisterRdrepeaterr2FieldSecurebootenerrShift = 20
	RegisterRdrepeaterr2FieldSecurebootenerrMask  = 0x100000
)

// GetSecurebootenerr Any bit equal to 1 denotes a programming error in EFUSE_SECURE_BOOT_EN.
func (r *RegisterRdrepeaterr2Type) GetSecurebootenerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldSecurebootenerrMask) != 0
}

const (
	RegisterRdrepeaterr2FieldSecurebootaggressiverevokeerrShift = 21
	RegisterRdrepeaterr2FieldSecurebootaggressiverevokeerrMask  = 0x200000
)

// GetSecurebootaggressiverevokeerr Any bit equal to 1 denotes a programming error in EFUSE_SECURE_BOOT_AGGRESSIVE_REVOKE.
func (r *RegisterRdrepeaterr2Type) GetSecurebootaggressiverevokeerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldSecurebootaggressiverevokeerrMask) != 0
}

const (
	RegisterRdrepeaterr2FieldRpt4reserved1errShift = 22
	RegisterRdrepeaterr2FieldRpt4reserved1errMask  = 0xfc00000
)

// GetRpt4reserved1err Any bit equal to 1 denotes a programming error in EFUSE_RPT4_RESERVED1.
func (r *RegisterRdrepeaterr2Type) GetRpt4reserved1err() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldRpt4reserved1errMask) >> RegisterRdrepeaterr2FieldRpt4reserved1errShift)
}

const (
	RegisterRdrepeaterr2FieldFlashtpuwerrShift = 28
	RegisterRdrepeaterr2FieldFlashtpuwerrMask  = 0xf0000000
)

// GetFlashtpuwerr Any bit equal to 1 denotes a programming error in EFUSE_FLASH_TPUW.
func (r *RegisterRdrepeaterr2Type) GetFlashtpuwerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldFlashtpuwerrMask) >> RegisterRdrepeaterr2FieldFlashtpuwerrShift)
}

// RegisterRdrepeaterr3Type Programming error record register 3 of BLOCK0.
type RegisterRdrepeaterr3Type uint32

func (r *RegisterRdrepeaterr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdrepeaterr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdrepeaterr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdrepeaterr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdrepeaterr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdrepeaterr3FieldDisdownloadmodeerrShift = 0
	RegisterRdrepeaterr3FieldDisdownloadmodeerrMask  = 0x1
)

// GetDisdownloadmodeerr Any bit equal to 1 denotes a programming error in EFUSE_DIS_DOWNLOAD_MODE.
func (r *RegisterRdrepeaterr3Type) GetDisdownloadmodeerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldDisdownloadmodeerrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldDislegacyspibooterrShift = 1
	RegisterRdrepeaterr3FieldDislegacyspibooterrMask  = 0x2
)

// GetDislegacyspibooterr Any bit equal to 1 denotes a programming error in EFUSE_DIS_LEGACY_SPI_BOOT.
func (r *RegisterRdrepeaterr3Type) GetDislegacyspibooterr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldDislegacyspibooterrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldUartprintchannelerrShift = 2
	RegisterRdrepeaterr3FieldUartprintchannelerrMask  = 0x4
)

// GetUartprintchannelerr Any bit equal to 1 denotes a programming error in EFUSE_UART_PRINT_CHANNEL.
func (r *RegisterRdrepeaterr3Type) GetUartprintchannelerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldUartprintchannelerrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldRpt4reserved3errShift = 3
	RegisterRdrepeaterr3FieldRpt4reserved3errMask  = 0x8
)

// GetRpt4reserved3err Any bit equal to 1 denotes a programming error in EFUSE_RPT4_RESERVED3.
func (r *RegisterRdrepeaterr3Type) GetRpt4reserved3err() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldRpt4reserved3errMask) != 0
}

const (
	RegisterRdrepeaterr3FieldDisusbdownloadmodeerrShift = 4
	RegisterRdrepeaterr3FieldDisusbdownloadmodeerrMask  = 0x10
)

// GetDisusbdownloadmodeerr Any bit equal to 1 denotes a programming error in EFUSE_DIS_USB_DOWNLOAD_MODE.
func (r *RegisterRdrepeaterr3Type) GetDisusbdownloadmodeerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldDisusbdownloadmodeerrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldEnablesecuritydownloaderrShift = 5
	RegisterRdrepeaterr3FieldEnablesecuritydownloaderrMask  = 0x20
)

// GetEnablesecuritydownloaderr Any bit equal to 1 denotes a programming error in EFUSE_ENABLE_SECURITY_DOWNLOAD.
func (r *RegisterRdrepeaterr3Type) GetEnablesecuritydownloaderr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldEnablesecuritydownloaderrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldUartprintcontrolerrShift = 6
	RegisterRdrepeaterr3FieldUartprintcontrolerrMask  = 0xc0
)

// GetUartprintcontrolerr Any bit equal to 1 denotes a programming error in EFUSE_UART_PRINT_CONTROL.
func (r *RegisterRdrepeaterr3Type) GetUartprintcontrolerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldUartprintcontrolerrMask) >> RegisterRdrepeaterr3FieldUartprintcontrolerrShift)
}

const (
	RegisterRdrepeaterr3FieldPinpowerselectionerrShift = 8
	RegisterRdrepeaterr3FieldPinpowerselectionerrMask  = 0x100
)

// GetPinpowerselectionerr Any bit equal to 1 denotes a programming error in EFUSE_PIN_POWER_SELECTION.
func (r *RegisterRdrepeaterr3Type) GetPinpowerselectionerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldPinpowerselectionerrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldFlashtypeerrShift = 9
	RegisterRdrepeaterr3FieldFlashtypeerrMask  = 0x200
)

// GetFlashtypeerr Any bit equal to 1 denotes a programming error in EFUSE_FLASH_TYPE.
func (r *RegisterRdrepeaterr3Type) GetFlashtypeerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldFlashtypeerrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldForcesendresumeerrShift = 10
	RegisterRdrepeaterr3FieldForcesendresumeerrMask  = 0x400
)

// GetForcesendresumeerr Any bit equal to 1 denotes a programming error in EFUSE_FORCE_SEND_RESUME.
func (r *RegisterRdrepeaterr3Type) GetForcesendresumeerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldForcesendresumeerrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldSecureversionerrShift = 11
	RegisterRdrepeaterr3FieldSecureversionerrMask  = 0x7fff800
)

// GetSecureversionerr Any bit equal to 1 denotes a programming error in EFUSE_SECURE_VERSION.
func (r *RegisterRdrepeaterr3Type) GetSecureversionerr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldSecureversionerrMask) >> RegisterRdrepeaterr3FieldSecureversionerrShift)
}

const (
	RegisterRdrepeaterr3FieldRpt4reserved2errShift = 27
	RegisterRdrepeaterr3FieldRpt4reserved2errMask  = 0xf8000000
)

// GetRpt4reserved2err Any bit equal to 1 denotes a programming error in EFUSE_RPT4_RESERVED2.
func (r *RegisterRdrepeaterr3Type) GetRpt4reserved2err() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldRpt4reserved2errMask) >> RegisterRdrepeaterr3FieldRpt4reserved2errShift)
}

// RegisterRdrepeaterr4Type Programming error record register 4 of BLOCK0.
type RegisterRdrepeaterr4Type uint32

func (r *RegisterRdrepeaterr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdrepeaterr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdrepeaterr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdrepeaterr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdrepeaterr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdrepeaterr4FieldRpt4reserved4errShift = 0
	RegisterRdrepeaterr4FieldRpt4reserved4errMask  = 0xffffff
)

// GetRpt4reserved4err If any bit in RPT4_RESERVED4 is 1, there is a programming error in EFUSE_RPT4_RESERVED4.
func (r *RegisterRdrepeaterr4Type) GetRpt4reserved4err() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr4FieldRpt4reserved4errMask) >> RegisterRdrepeaterr4FieldRpt4reserved4errShift)
}

// RegisterRdrserr0Type Programming error record register 0 of BLOCK1-10.
type RegisterRdrserr0Type uint32

func (r *RegisterRdrserr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdrserr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdrserr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdrserr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdrserr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdrserr0FieldMacspi8merrnumShift = 0
	RegisterRdrserr0FieldMacspi8merrnumMask  = 0x7
)

// GetMacspi8merrnum The value of this signal means the number of error bytes in BLOCK1.
func (r *RegisterRdrserr0Type) GetMacspi8merrnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldMacspi8merrnumMask) >> RegisterRdrserr0FieldMacspi8merrnumShift)
}

const (
	RegisterRdrserr0FieldMacspi8mfailShift = 3
	RegisterRdrserr0FieldMacspi8mfailMask  = 0x8
)

// GetMacspi8mfail 0: Means no failure and that the data of BLOCK1 is reliable. 1: Means that programming BLOCK1 data failed and the number of error bytes is over 5.
func (r *RegisterRdrserr0Type) GetMacspi8mfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldMacspi8mfailMask) != 0
}

const (
	RegisterRdrserr0FieldSyspart1numShift = 4
	RegisterRdrserr0FieldSyspart1numMask  = 0x70
)

// GetSyspart1num The value of this signal means the number of error bytes in BLOCK2.
func (r *RegisterRdrserr0Type) GetSyspart1num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldSyspart1numMask) >> RegisterRdrserr0FieldSyspart1numShift)
}

const (
	RegisterRdrserr0FieldSyspart1failShift = 7
	RegisterRdrserr0FieldSyspart1failMask  = 0x80
)

// GetSyspart1fail 0: Means no failure and that the data of BLOCK2 is reliable. 1: Means that programming BLOCK2 data failed and the number of error bytes is over 5.
func (r *RegisterRdrserr0Type) GetSyspart1fail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldSyspart1failMask) != 0
}

const (
	RegisterRdrserr0FieldUsrdataerrnumShift = 8
	RegisterRdrserr0FieldUsrdataerrnumMask  = 0x700
)

// GetUsrdataerrnum The value of this signal means the number of error bytes in BLOCK3.
func (r *RegisterRdrserr0Type) GetUsrdataerrnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldUsrdataerrnumMask) >> RegisterRdrserr0FieldUsrdataerrnumShift)
}

const (
	RegisterRdrserr0FieldUsrdatafailShift = 11
	RegisterRdrserr0FieldUsrdatafailMask  = 0x800
)

// GetUsrdatafail 0: Means no failure and that the data of BLOCK3 is reliable. 1: Means that programming BLOCK3 data failed and the number of error bytes is over 5.
func (r *RegisterRdrserr0Type) GetUsrdatafail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldUsrdatafailMask) != 0
}

const (
	RegisterRdrserr0FieldKey0errnumShift = 12
	RegisterRdrserr0FieldKey0errnumMask  = 0x7000
)

// GetKey0errnum The value of this signal means the number of error bytes in KEY0.
func (r *RegisterRdrserr0Type) GetKey0errnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey0errnumMask) >> RegisterRdrserr0FieldKey0errnumShift)
}

const (
	RegisterRdrserr0FieldKey0failShift = 15
	RegisterRdrserr0FieldKey0failMask  = 0x8000
)

// GetKey0fail 0: Means no failure and that the data of KEY0 is reliable. 1: Means that programming KEY0 failed and the number of error bytes is over 5.
func (r *RegisterRdrserr0Type) GetKey0fail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey0failMask) != 0
}

const (
	RegisterRdrserr0FieldKey1errnumShift = 16
	RegisterRdrserr0FieldKey1errnumMask  = 0x70000
)

// GetKey1errnum The value of this signal means the number of error bytes in KEY1.
func (r *RegisterRdrserr0Type) GetKey1errnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey1errnumMask) >> RegisterRdrserr0FieldKey1errnumShift)
}

const (
	RegisterRdrserr0FieldKey1failShift = 19
	RegisterRdrserr0FieldKey1failMask  = 0x80000
)

// GetKey1fail 0: Means no failure and that the data of KEY1 is reliable. 1: Means that programming KEY1 failed and the number of error bytes is over 5.
func (r *RegisterRdrserr0Type) GetKey1fail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey1failMask) != 0
}

const (
	RegisterRdrserr0FieldKey2errnumShift = 20
	RegisterRdrserr0FieldKey2errnumMask  = 0x700000
)

// GetKey2errnum The value of this signal means the number of error bytes in KEY2.
func (r *RegisterRdrserr0Type) GetKey2errnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey2errnumMask) >> RegisterRdrserr0FieldKey2errnumShift)
}

const (
	RegisterRdrserr0FieldKey2failShift = 23
	RegisterRdrserr0FieldKey2failMask  = 0x800000
)

// GetKey2fail 0: Means no failure and that the data of KEY2 is reliable. 1: Means that programming KEY2 failed and the number of error bytes is over 5.
func (r *RegisterRdrserr0Type) GetKey2fail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey2failMask) != 0
}

const (
	RegisterRdrserr0FieldKey3errnumShift = 24
	RegisterRdrserr0FieldKey3errnumMask  = 0x7000000
)

// GetKey3errnum The value of this signal means the number of error bytes in KEY3.
func (r *RegisterRdrserr0Type) GetKey3errnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey3errnumMask) >> RegisterRdrserr0FieldKey3errnumShift)
}

const (
	RegisterRdrserr0FieldKey3failShift = 27
	RegisterRdrserr0FieldKey3failMask  = 0x8000000
)

// GetKey3fail 0: Means no failure and that the data of KEY3 is reliable. 1: Means that programming KEY3 failed and the number of error bytes is over 5.
func (r *RegisterRdrserr0Type) GetKey3fail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey3failMask) != 0
}

const (
	RegisterRdrserr0FieldKey4errnumShift = 28
	RegisterRdrserr0FieldKey4errnumMask  = 0x70000000
)

// GetKey4errnum The value of this signal means the number of error bytes in KEY4.
func (r *RegisterRdrserr0Type) GetKey4errnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey4errnumMask) >> RegisterRdrserr0FieldKey4errnumShift)
}

const (
	RegisterRdrserr0FieldKey4failShift = 31
	RegisterRdrserr0FieldKey4failMask  = 0x80000000
)

// GetKey4fail 0: Means no failure and that the data of KEY4 is reliable. 1: Means that programming KEY4 failed and the number of error bytes is over 5.
func (r *RegisterRdrserr0Type) GetKey4fail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey4failMask) != 0
}

// RegisterRdrserr1Type Programming error record register 1 of BLOCK1-10.
type RegisterRdrserr1Type uint32

func (r *RegisterRdrserr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdrserr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdrserr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdrserr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdrserr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdrserr1FieldKey5errnumShift = 0
	RegisterRdrserr1FieldKey5errnumMask  = 0x7
)

// GetKey5errnum The value of this signal means the number of error bytes in KEY5.
func (r *RegisterRdrserr1Type) GetKey5errnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr1FieldKey5errnumMask) >> RegisterRdrserr1FieldKey5errnumShift)
}

const (
	RegisterRdrserr1FieldKey5failShift = 3
	RegisterRdrserr1FieldKey5failMask  = 0x8
)

// GetKey5fail 0: Means no failure and that the data of KEY5 is reliable. 1: Means that programming user data failed and the number of error bytes is over 5.
func (r *RegisterRdrserr1Type) GetKey5fail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr1FieldKey5failMask) != 0
}

const (
	RegisterRdrserr1FieldSyspart2errnumShift = 4
	RegisterRdrserr1FieldSyspart2errnumMask  = 0x70
)

// GetSyspart2errnum The value of this signal means the number of error bytes in BLOCK10.
func (r *RegisterRdrserr1Type) GetSyspart2errnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr1FieldSyspart2errnumMask) >> RegisterRdrserr1FieldSyspart2errnumShift)
}

const (
	RegisterRdrserr1FieldSyspart2failShift = 7
	RegisterRdrserr1FieldSyspart2failMask  = 0x80
)

// GetSyspart2fail 0: Means no failure and that the data of BLOCK10 is reliable. 1: Means that programming BLOCK10 data failed and the number of error bytes is over 5.
func (r *RegisterRdrserr1Type) GetSyspart2fail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr1FieldSyspart2failMask) != 0
}

// RegisterClkType eFuse clock configuration register.
type RegisterClkType uint32

func (r *RegisterClkType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterClkType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterClkType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterClkType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterClkType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterClkFieldEfusememforcepdShift = 0
	RegisterClkFieldEfusememforcepdMask  = 0x1
)

// GetEfusememforcepd If set, forces eFuse SRAM into power-saving mode.
func (r *RegisterClkType) GetEfusememforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkFieldEfusememforcepdMask) != 0
}

// SetEfusememforcepd If set, forces eFuse SRAM into power-saving mode.
func (r *RegisterClkType) SetEfusememforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkFieldEfusememforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkFieldEfusememforcepdMask)
	}
}

const (
	RegisterClkFieldMemclkforceonShift = 1
	RegisterClkFieldMemclkforceonMask  = 0x2
)

// GetMemclkforceon If set, forces to activate clock signal of eFuse SRAM.
func (r *RegisterClkType) GetMemclkforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkFieldMemclkforceonMask) != 0
}

// SetMemclkforceon If set, forces to activate clock signal of eFuse SRAM.
func (r *RegisterClkType) SetMemclkforceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkFieldMemclkforceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkFieldMemclkforceonMask)
	}
}

const (
	RegisterClkFieldEfusememforcepuShift = 2
	RegisterClkFieldEfusememforcepuMask  = 0x4
)

// GetEfusememforcepu If set, forces eFuse SRAM into working mode.
func (r *RegisterClkType) GetEfusememforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkFieldEfusememforcepuMask) != 0
}

// SetEfusememforcepu If set, forces eFuse SRAM into working mode.
func (r *RegisterClkType) SetEfusememforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkFieldEfusememforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkFieldEfusememforcepuMask)
	}
}

const (
	RegisterClkFieldEnShift = 16
	RegisterClkFieldEnMask  = 0x10000
)

// GetEn If set, forces to enable clock signal of eFuse memory.
func (r *RegisterClkType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkFieldEnMask) != 0
}

// SetEn If set, forces to enable clock signal of eFuse memory.
func (r *RegisterClkType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkFieldEnMask)
	}
}

// RegisterConfType eFuse operation mode configuration register.
type RegisterConfType uint32

func (r *RegisterConfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConfFieldOpcodeShift = 0
	RegisterConfFieldOpcodeMask  = 0xffff
)

// GetOpcode 0x5A5A: Operate programming command. 0x5AA5: Operate read command.
func (r *RegisterConfType) GetOpcode() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldOpcodeMask) >> RegisterConfFieldOpcodeShift)
}

// SetOpcode 0x5A5A: Operate programming command. 0x5AA5: Operate read command.
func (r *RegisterConfType) SetOpcode(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfFieldOpcodeMask)|(uint32(value)<<RegisterConfFieldOpcodeShift))
}

// RegisterStatusType eFuse status register.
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
	RegisterStatusFieldStateShift = 0
	RegisterStatusFieldStateMask  = 0xf
)

// GetState Indicates the state of the eFuse state machine.
func (r *RegisterStatusType) GetState() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldStateMask) >> RegisterStatusFieldStateShift)
}

const (
	RegisterStatusFieldOtploadswShift = 4
	RegisterStatusFieldOtploadswMask  = 0x10
)

// GetOtploadsw The value of OTP_LOAD_SW.
func (r *RegisterStatusType) GetOtploadsw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldOtploadswMask) != 0
}

const (
	RegisterStatusFieldOtpvddqcsync2Shift = 5
	RegisterStatusFieldOtpvddqcsync2Mask  = 0x20
)

// GetOtpvddqcsync2 The value of OTP_VDDQ_C_SYNC2.
func (r *RegisterStatusType) GetOtpvddqcsync2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldOtpvddqcsync2Mask) != 0
}

const (
	RegisterStatusFieldOtpstrobeswShift = 6
	RegisterStatusFieldOtpstrobeswMask  = 0x40
)

// GetOtpstrobesw The value of OTP_STROBE_SW.
func (r *RegisterStatusType) GetOtpstrobesw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldOtpstrobeswMask) != 0
}

const (
	RegisterStatusFieldOtpcsbswShift = 7
	RegisterStatusFieldOtpcsbswMask  = 0x80
)

// GetOtpcsbsw The value of OTP_CSB_SW.
func (r *RegisterStatusType) GetOtpcsbsw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldOtpcsbswMask) != 0
}

const (
	RegisterStatusFieldOtppgenbswShift = 8
	RegisterStatusFieldOtppgenbswMask  = 0x100
)

// GetOtppgenbsw The value of OTP_PGENB_SW.
func (r *RegisterStatusType) GetOtppgenbsw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldOtppgenbswMask) != 0
}

const (
	RegisterStatusFieldOtpvddqisswShift = 9
	RegisterStatusFieldOtpvddqisswMask  = 0x200
)

// GetOtpvddqissw The value of OTP_VDDQ_IS_SW.
func (r *RegisterStatusType) GetOtpvddqissw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldOtpvddqisswMask) != 0
}

const (
	RegisterStatusFieldRepeaterrcntShift = 10
	RegisterStatusFieldRepeaterrcntMask  = 0x3fc00
)

// GetRepeaterrcnt Indicates the number of error bits during programming BLOCK0.
func (r *RegisterStatusType) GetRepeaterrcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterStatusFieldRepeaterrcntMask) >> RegisterStatusFieldRepeaterrcntShift)
}

// RegisterCmdType eFuse command register.
type RegisterCmdType uint32

func (r *RegisterCmdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmdFieldReadcmdShift = 0
	RegisterCmdFieldReadcmdMask  = 0x1
)

// GetReadcmd Set this bit to send read command.
func (r *RegisterCmdType) GetReadcmd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldReadcmdMask) != 0
}

// SetReadcmd Set this bit to send read command.
func (r *RegisterCmdType) SetReadcmd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldReadcmdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldReadcmdMask)
	}
}

const (
	RegisterCmdFieldPgmcmdShift = 1
	RegisterCmdFieldPgmcmdMask  = 0x2
)

// GetPgmcmd Set this bit to send programming command.
func (r *RegisterCmdType) GetPgmcmd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldPgmcmdMask) != 0
}

// SetPgmcmd Set this bit to send programming command.
func (r *RegisterCmdType) SetPgmcmd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCmdFieldPgmcmdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldPgmcmdMask)
	}
}

const (
	RegisterCmdFieldBlknumShift = 2
	RegisterCmdFieldBlknumMask  = 0x3c
)

// GetBlknum The serial number of the block to be programmed. Value 0-10 corresponds to block number 0-10, respectively.
func (r *RegisterCmdType) GetBlknum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCmdFieldBlknumMask) >> RegisterCmdFieldBlknumShift)
}

// SetBlknum The serial number of the block to be programmed. Value 0-10 corresponds to block number 0-10, respectively.
func (r *RegisterCmdType) SetBlknum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmdFieldBlknumMask)|(uint32(value)<<RegisterCmdFieldBlknumShift))
}

// RegisterIntrawType eFuse raw interrupt register.
type RegisterIntrawType uint32

func (r *RegisterIntrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntrawType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntrawType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntrawType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntrawFieldReaddoneintrawShift = 0
	RegisterIntrawFieldReaddoneintrawMask  = 0x1
)

// GetReaddoneintraw The raw bit signal for read_done interrupt.
func (r *RegisterIntrawType) GetReaddoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldReaddoneintrawMask) != 0
}

const (
	RegisterIntrawFieldPgmdoneintrawShift = 1
	RegisterIntrawFieldPgmdoneintrawMask  = 0x2
)

// GetPgmdoneintraw The raw bit signal for pgm_done interrupt.
func (r *RegisterIntrawType) GetPgmdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldPgmdoneintrawMask) != 0
}

// RegisterIntstType eFuse interrupt status register.
type RegisterIntstType uint32

func (r *RegisterIntstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntstFieldReaddoneintstShift = 0
	RegisterIntstFieldReaddoneintstMask  = 0x1
)

// GetReaddoneintst The status signal for read_done interrupt.
func (r *RegisterIntstType) GetReaddoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldReaddoneintstMask) != 0
}

const (
	RegisterIntstFieldPgmdoneintstShift = 1
	RegisterIntstFieldPgmdoneintstMask  = 0x2
)

// GetPgmdoneintst The status signal for pgm_done interrupt.
func (r *RegisterIntstType) GetPgmdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldPgmdoneintstMask) != 0
}

// RegisterIntenaType eFuse interrupt enable register.
type RegisterIntenaType uint32

func (r *RegisterIntenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenaFieldReaddoneintenaShift = 0
	RegisterIntenaFieldReaddoneintenaMask  = 0x1
)

// GetReaddoneintena The enable signal for read_done interrupt.
func (r *RegisterIntenaType) GetReaddoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldReaddoneintenaMask) != 0
}

// SetReaddoneintena The enable signal for read_done interrupt.
func (r *RegisterIntenaType) SetReaddoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldReaddoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldReaddoneintenaMask)
	}
}

const (
	RegisterIntenaFieldPgmdoneintenaShift = 1
	RegisterIntenaFieldPgmdoneintenaMask  = 0x2
)

// GetPgmdoneintena The enable signal for pgm_done interrupt.
func (r *RegisterIntenaType) GetPgmdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldPgmdoneintenaMask) != 0
}

// SetPgmdoneintena The enable signal for pgm_done interrupt.
func (r *RegisterIntenaType) SetPgmdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldPgmdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldPgmdoneintenaMask)
	}
}

// RegisterIntclrType eFuse interrupt clear register.
type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldReaddoneintclrShift = 0
	RegisterIntclrFieldReaddoneintclrMask  = 0x1
)

// SetReaddoneintclr The clear signal for read_done interrupt.
func (r *RegisterIntclrType) SetReaddoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldReaddoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldReaddoneintclrMask)
	}
}

const (
	RegisterIntclrFieldPgmdoneintclrShift = 1
	RegisterIntclrFieldPgmdoneintclrMask  = 0x2
)

// SetPgmdoneintclr The clear signal for pgm_done interrupt.
func (r *RegisterIntclrType) SetPgmdoneintclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntclrFieldPgmdoneintclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntclrFieldPgmdoneintclrMask)
	}
}

// RegisterDacconfType Controls the eFuse programming voltage.
type RegisterDacconfType uint32

func (r *RegisterDacconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDacconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDacconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDacconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDacconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDacconfFieldDacclkdivShift = 0
	RegisterDacconfFieldDacclkdivMask  = 0xff
)

// GetDacclkdiv Controls the division factor of the rising clock of the programming voltage.
func (r *RegisterDacconfType) GetDacclkdiv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDacconfFieldDacclkdivMask) >> RegisterDacconfFieldDacclkdivShift)
}

// SetDacclkdiv Controls the division factor of the rising clock of the programming voltage.
func (r *RegisterDacconfType) SetDacclkdiv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDacconfFieldDacclkdivMask)|(uint32(value)<<RegisterDacconfFieldDacclkdivShift))
}

const (
	RegisterDacconfFieldDacclkpadselShift = 8
	RegisterDacconfFieldDacclkpadselMask  = 0x100
)

// GetDacclkpadsel Don't care.
func (r *RegisterDacconfType) GetDacclkpadsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacconfFieldDacclkpadselMask) != 0
}

// SetDacclkpadsel Don't care.
func (r *RegisterDacconfType) SetDacclkpadsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacconfFieldDacclkpadselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacconfFieldDacclkpadselMask)
	}
}

const (
	RegisterDacconfFieldDacnumShift = 9
	RegisterDacconfFieldDacnumMask  = 0x1fe00
)

// GetDacnum Controls the rising period of the programming voltage.
func (r *RegisterDacconfType) GetDacnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDacconfFieldDacnumMask) >> RegisterDacconfFieldDacnumShift)
}

// SetDacnum Controls the rising period of the programming voltage.
func (r *RegisterDacconfType) SetDacnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDacconfFieldDacnumMask)|(uint32(value)<<RegisterDacconfFieldDacnumShift))
}

const (
	RegisterDacconfFieldOeclrShift = 17
	RegisterDacconfFieldOeclrMask  = 0x20000
)

// GetOeclr Reduces the power supply of the programming voltage.
func (r *RegisterDacconfType) GetOeclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDacconfFieldOeclrMask) != 0
}

// SetOeclr Reduces the power supply of the programming voltage.
func (r *RegisterDacconfType) SetOeclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDacconfFieldOeclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDacconfFieldOeclrMask)
	}
}

// RegisterRdtimconfType Configures read timing parameters.
type RegisterRdtimconfType uint32

func (r *RegisterRdtimconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdtimconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdtimconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdtimconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdtimconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdtimconfFieldThraShift = 0
	RegisterRdtimconfFieldThraMask  = 0xff
)

// GetThra Configures the hold time of read operation.
func (r *RegisterRdtimconfType) GetThra() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdtimconfFieldThraMask) >> RegisterRdtimconfFieldThraShift)
}

// SetThra Configures the hold time of read operation.
func (r *RegisterRdtimconfType) SetThra(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRdtimconfFieldThraMask)|(uint32(value)<<RegisterRdtimconfFieldThraShift))
}

const (
	RegisterRdtimconfFieldTrdShift = 8
	RegisterRdtimconfFieldTrdMask  = 0xff00
)

// GetTrd Configures the length of pulse of read operation.
func (r *RegisterRdtimconfType) GetTrd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdtimconfFieldTrdMask) >> RegisterRdtimconfFieldTrdShift)
}

// SetTrd Configures the length of pulse of read operation.
func (r *RegisterRdtimconfType) SetTrd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRdtimconfFieldTrdMask)|(uint32(value)<<RegisterRdtimconfFieldTrdShift))
}

const (
	RegisterRdtimconfFieldTsuraShift = 16
	RegisterRdtimconfFieldTsuraMask  = 0xff0000
)

// GetTsura Configures the setup time of read operation.
func (r *RegisterRdtimconfType) GetTsura() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdtimconfFieldTsuraMask) >> RegisterRdtimconfFieldTsuraShift)
}

// SetTsura Configures the setup time of read operation.
func (r *RegisterRdtimconfType) SetTsura(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRdtimconfFieldTsuraMask)|(uint32(value)<<RegisterRdtimconfFieldTsuraShift))
}

const (
	RegisterRdtimconfFieldReadinitnumShift = 24
	RegisterRdtimconfFieldReadinitnumMask  = 0xff000000
)

// GetReadinitnum Configures the initial read time of eFuse.
func (r *RegisterRdtimconfType) GetReadinitnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdtimconfFieldReadinitnumMask) >> RegisterRdtimconfFieldReadinitnumShift)
}

// SetReadinitnum Configures the initial read time of eFuse.
func (r *RegisterRdtimconfType) SetReadinitnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRdtimconfFieldReadinitnumMask)|(uint32(value)<<RegisterRdtimconfFieldReadinitnumShift))
}

// RegisterWrtimconf0Type Configuration register 0 of eFuse programming timing parameters.
type RegisterWrtimconf0Type uint32

func (r *RegisterWrtimconf0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWrtimconf0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWrtimconf0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWrtimconf0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWrtimconf0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWrtimconf0FieldThpaShift = 0
	RegisterWrtimconf0FieldThpaMask  = 0xff
)

// GetThpa Configures the hold time of programming operation.
func (r *RegisterWrtimconf0Type) GetThpa() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWrtimconf0FieldThpaMask) >> RegisterWrtimconf0FieldThpaShift)
}

// SetThpa Configures the hold time of programming operation.
func (r *RegisterWrtimconf0Type) SetThpa(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWrtimconf0FieldThpaMask)|(uint32(value)<<RegisterWrtimconf0FieldThpaShift))
}

const (
	RegisterWrtimconf0FieldTpgminactiveShift = 8
	RegisterWrtimconf0FieldTpgminactiveMask  = 0xff00
)

// GetTpgminactive Configures the length of pulse during programming 0 to eFuse.
func (r *RegisterWrtimconf0Type) GetTpgminactive() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWrtimconf0FieldTpgminactiveMask) >> RegisterWrtimconf0FieldTpgminactiveShift)
}

// SetTpgminactive Configures the length of pulse during programming 0 to eFuse.
func (r *RegisterWrtimconf0Type) SetTpgminactive(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWrtimconf0FieldTpgminactiveMask)|(uint32(value)<<RegisterWrtimconf0FieldTpgminactiveShift))
}

const (
	RegisterWrtimconf0FieldTpgmShift = 16
	RegisterWrtimconf0FieldTpgmMask  = 0xffff0000
)

// GetTpgm Configures the length of pulse during programming 1 to eFuse.
func (r *RegisterWrtimconf0Type) GetTpgm() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterWrtimconf0FieldTpgmMask) >> RegisterWrtimconf0FieldTpgmShift)
}

// SetTpgm Configures the length of pulse during programming 1 to eFuse.
func (r *RegisterWrtimconf0Type) SetTpgm(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWrtimconf0FieldTpgmMask)|(uint32(value)<<RegisterWrtimconf0FieldTpgmShift))
}

// RegisterWrtimconf1Type Configuration register 1 of eFuse programming timing parameters.
type RegisterWrtimconf1Type uint32

func (r *RegisterWrtimconf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWrtimconf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWrtimconf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWrtimconf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWrtimconf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWrtimconf1FieldTsupaShift = 0
	RegisterWrtimconf1FieldTsupaMask  = 0xff
)

// GetTsupa Configures the setup time of programming operation.
func (r *RegisterWrtimconf1Type) GetTsupa() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWrtimconf1FieldTsupaMask) >> RegisterWrtimconf1FieldTsupaShift)
}

// SetTsupa Configures the setup time of programming operation.
func (r *RegisterWrtimconf1Type) SetTsupa(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWrtimconf1FieldTsupaMask)|(uint32(value)<<RegisterWrtimconf1FieldTsupaShift))
}

const (
	RegisterWrtimconf1FieldPwronnumShift = 8
	RegisterWrtimconf1FieldPwronnumMask  = 0xffff00
)

// GetPwronnum Configures the power up time for VDDQ.
func (r *RegisterWrtimconf1Type) GetPwronnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterWrtimconf1FieldPwronnumMask) >> RegisterWrtimconf1FieldPwronnumShift)
}

// SetPwronnum Configures the power up time for VDDQ.
func (r *RegisterWrtimconf1Type) SetPwronnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWrtimconf1FieldPwronnumMask)|(uint32(value)<<RegisterWrtimconf1FieldPwronnumShift))
}

// RegisterWrtimconf2Type Configuration register 2 of eFuse programming timing parameters.
type RegisterWrtimconf2Type uint32

func (r *RegisterWrtimconf2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWrtimconf2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWrtimconf2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWrtimconf2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWrtimconf2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWrtimconf2FieldPwroffnumShift = 0
	RegisterWrtimconf2FieldPwroffnumMask  = 0xffff
)

// GetPwroffnum Configures the power outage time for VDDQ.
func (r *RegisterWrtimconf2Type) GetPwroffnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterWrtimconf2FieldPwroffnumMask) >> RegisterWrtimconf2FieldPwroffnumShift)
}

// SetPwroffnum Configures the power outage time for VDDQ.
func (r *RegisterWrtimconf2Type) SetPwroffnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWrtimconf2FieldPwroffnumMask)|(uint32(value)<<RegisterWrtimconf2FieldPwroffnumShift))
}

// RegisterDateType Version control register.
type RegisterDateType uint32

func (r *RegisterDateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDateFieldDateShift = 0
	RegisterDateFieldDateMask  = 0xffffffff
)

// GetDate Version control register.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate Version control register.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
