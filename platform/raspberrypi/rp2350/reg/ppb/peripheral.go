//go:build rp2350 || rp2350_riscv

package ppb

import (
	"unsafe"
	"volatile"
)

var (
	Ppb   = (*_ppb)(unsafe.Pointer(uintptr(0xe0000000)))
	PpbNs = (*_ppb)(unsafe.Pointer(uintptr(0xe0020000)))
)

type _ppb struct {
	Itmstim0         RegisterItmstim0Type
	Itmstim1         RegisterItmstim1Type
	Itmstim2         RegisterItmstim2Type
	Itmstim3         RegisterItmstim3Type
	Itmstim4         RegisterItmstim4Type
	Itmstim5         RegisterItmstim5Type
	Itmstim6         RegisterItmstim6Type
	Itmstim7         RegisterItmstim7Type
	Itmstim8         RegisterItmstim8Type
	Itmstim9         RegisterItmstim9Type
	Itmstim10        RegisterItmstim10Type
	Itmstim11        RegisterItmstim11Type
	Itmstim12        RegisterItmstim12Type
	Itmstim13        RegisterItmstim13Type
	Itmstim14        RegisterItmstim14Type
	Itmstim15        RegisterItmstim15Type
	Itmstim16        RegisterItmstim16Type
	Itmstim17        RegisterItmstim17Type
	Itmstim18        RegisterItmstim18Type
	Itmstim19        RegisterItmstim19Type
	Itmstim20        RegisterItmstim20Type
	Itmstim21        RegisterItmstim21Type
	Itmstim22        RegisterItmstim22Type
	Itmstim23        RegisterItmstim23Type
	Itmstim24        RegisterItmstim24Type
	Itmstim25        RegisterItmstim25Type
	Itmstim26        RegisterItmstim26Type
	Itmstim27        RegisterItmstim27Type
	Itmstim28        RegisterItmstim28Type
	Itmstim29        RegisterItmstim29Type
	Itmstim30        RegisterItmstim30Type
	Itmstim31        RegisterItmstim31Type
	_                [3456]byte
	Itmter0          RegisterItmter0Type
	_                [60]byte
	Itmtpr           RegisterItmtprType
	_                [60]byte
	Itmtcr           RegisterItmtcrType
	_                [108]byte
	Intatready       RegisterIntatreadyType
	_                [4]byte
	Intatvalid       RegisterIntatvalidType
	_                [4]byte
	Itmitctrl        RegisterItmitctrlType
	_                [184]byte
	Itmdevarch       RegisterItmdevarchType
	_                [12]byte
	Itmdevtype       RegisterItmdevtypeType
	Itmpidr4         RegisterItmpidr4Type
	Itmpidr5         RegisterItmpidr5Type
	Itmpidr6         RegisterItmpidr6Type
	Itmpidr7         RegisterItmpidr7Type
	Itmpidr0         RegisterItmpidr0Type
	Itmpidr1         RegisterItmpidr1Type
	Itmpidr2         RegisterItmpidr2Type
	Itmpidr3         RegisterItmpidr3Type
	Itmcidr0         RegisterItmcidr0Type
	Itmcidr1         RegisterItmcidr1Type
	Itmcidr2         RegisterItmcidr2Type
	Itmcidr3         RegisterItmcidr3Type
	Dwtctrl          RegisterDwtctrlType
	Dwtcyccnt        RegisterDwtcyccntType
	_                [4]byte
	Dwtexccnt        RegisterDwtexccntType
	_                [4]byte
	Dwtlsucnt        RegisterDwtlsucntType
	Dwtfoldcnt       RegisterDwtfoldcntType
	_                [4]byte
	Dwtcomp0         RegisterDwtcomp0Type
	_                [4]byte
	Dwtfunction0     RegisterDwtfunction0Type
	_                [4]byte
	Dwtcomp1         RegisterDwtcomp1Type
	_                [4]byte
	Dwtfunction1     RegisterDwtfunction1Type
	_                [4]byte
	Dwtcomp2         RegisterDwtcomp2Type
	_                [4]byte
	Dwtfunction2     RegisterDwtfunction2Type
	_                [4]byte
	Dwtcomp3         RegisterDwtcomp3Type
	_                [4]byte
	Dwtfunction3     RegisterDwtfunction3Type
	_                [3936]byte
	Dwtdevarch       RegisterDwtdevarchType
	_                [12]byte
	Dwtdevtype       RegisterDwtdevtypeType
	Dwtpidr4         RegisterDwtpidr4Type
	Dwtpidr5         RegisterDwtpidr5Type
	Dwtpidr6         RegisterDwtpidr6Type
	Dwtpidr7         RegisterDwtpidr7Type
	Dwtpidr0         RegisterDwtpidr0Type
	Dwtpidr1         RegisterDwtpidr1Type
	Dwtpidr2         RegisterDwtpidr2Type
	Dwtpidr3         RegisterDwtpidr3Type
	Dwtcidr0         RegisterDwtcidr0Type
	Dwtcidr1         RegisterDwtcidr1Type
	Dwtcidr2         RegisterDwtcidr2Type
	Dwtcidr3         RegisterDwtcidr3Type
	Fpctrl           RegisterFpctrlType
	Fpremap          RegisterFpremapType
	Fpcomp0          RegisterFpcomp0Type
	Fpcomp1          RegisterFpcomp1Type
	Fpcomp2          RegisterFpcomp2Type
	Fpcomp3          RegisterFpcomp3Type
	Fpcomp4          RegisterFpcomp4Type
	Fpcomp5          RegisterFpcomp5Type
	Fpcomp6          RegisterFpcomp6Type
	Fpcomp7          RegisterFpcomp7Type
	_                [3988]byte
	Fpdevarch        RegisterFpdevarchType
	_                [12]byte
	Fpdevtype        RegisterFpdevtypeType
	Fppidr4          RegisterFppidr4Type
	Fppidr5          RegisterFppidr5Type
	Fppidr6          RegisterFppidr6Type
	Fppidr7          RegisterFppidr7Type
	Fppidr0          RegisterFppidr0Type
	Fppidr1          RegisterFppidr1Type
	Fppidr2          RegisterFppidr2Type
	Fppidr3          RegisterFppidr3Type
	Fpcidr0          RegisterFpcidr0Type
	Fpcidr1          RegisterFpcidr1Type
	Fpcidr2          RegisterFpcidr2Type
	Fpcidr3          RegisterFpcidr3Type
	_                [45060]byte
	Ictr             RegisterIctrType
	Actlr            RegisterActlrType
	_                [4]byte
	Systcsr          RegisterSystcsrType
	Systrvr          RegisterSystrvrType
	Systcvr          RegisterSystcvrType
	Systcalib        RegisterSystcalibType
	_                [224]byte
	Nviciser0        RegisterNviciser0Type
	Nviciser1        RegisterNviciser1Type
	_                [120]byte
	Nvicicer0        RegisterNvicicer0Type
	Nvicicer1        RegisterNvicicer1Type
	_                [120]byte
	Nvicispr0        RegisterNvicispr0Type
	Nvicispr1        RegisterNvicispr1Type
	_                [120]byte
	Nvicicpr0        RegisterNvicicpr0Type
	Nvicicpr1        RegisterNvicicpr1Type
	_                [120]byte
	Nviciabr0        RegisterNviciabr0Type
	Nviciabr1        RegisterNviciabr1Type
	_                [120]byte
	Nvicitns0        RegisterNvicitns0Type
	Nvicitns1        RegisterNvicitns1Type
	_                [120]byte
	Nvicipr0         RegisterNvicipr0Type
	Nvicipr1         RegisterNvicipr1Type
	Nvicipr2         RegisterNvicipr2Type
	Nvicipr3         RegisterNvicipr3Type
	Nvicipr4         RegisterNvicipr4Type
	Nvicipr5         RegisterNvicipr5Type
	Nvicipr6         RegisterNvicipr6Type
	Nvicipr7         RegisterNvicipr7Type
	Nvicipr8         RegisterNvicipr8Type
	Nvicipr9         RegisterNvicipr9Type
	Nvicipr10        RegisterNvicipr10Type
	Nvicipr11        RegisterNvicipr11Type
	Nvicipr12        RegisterNvicipr12Type
	Nvicipr13        RegisterNvicipr13Type
	Nvicipr14        RegisterNvicipr14Type
	Nvicipr15        RegisterNvicipr15Type
	_                [2240]byte
	Cpuid            RegisterCpuidType
	Icsr             RegisterIcsrType
	Vtor             RegisterVtorType
	Aircr            RegisterAircrType
	Scr              RegisterScrType
	Ccr              RegisterCcrType
	Shpr1            RegisterShpr1Type
	Shpr2            RegisterShpr2Type
	Shpr3            RegisterShpr3Type
	Shcsr            RegisterShcsrType
	Cfsr             RegisterCfsrType
	Hfsr             RegisterHfsrType
	Dfsr             RegisterDfsrType
	Mmfar            RegisterMmfarType
	Bfar             RegisterBfarType
	_                [4]byte
	Idpfr0           RegisterIdpfr0Type
	Idpfr1           RegisterIdpfr1Type
	Iddfr0           RegisterIddfr0Type
	Idafr0           RegisterIdafr0Type
	Idmmfr0          RegisterIdmmfr0Type
	Idmmfr1          RegisterIdmmfr1Type
	Idmmfr2          RegisterIdmmfr2Type
	Idmmfr3          RegisterIdmmfr3Type
	Idisar0          RegisterIdisar0Type
	Idisar1          RegisterIdisar1Type
	Idisar2          RegisterIdisar2Type
	Idisar3          RegisterIdisar3Type
	Idisar4          RegisterIdisar4Type
	Idisar5          RegisterIdisar5Type
	_                [4]byte
	Ctr              RegisterCtrType
	_                [8]byte
	Cpacr            RegisterCpacrType
	Nsacr            RegisterNsacrType
	Mputype          RegisterMputypeType
	Mpuctrl          RegisterMpuctrlType
	Mpurnr           RegisterMpurnrType
	Mpurbar          RegisterMpurbarType
	Mpurlar          RegisterMpurlarType
	Mpurbara1        RegisterMpurbara1Type
	Mpurlara1        RegisterMpurlara1Type
	Mpurbara2        RegisterMpurbara2Type
	Mpurlara2        RegisterMpurlara2Type
	Mpurbara3        RegisterMpurbara3Type
	Mpurlara3        RegisterMpurlara3Type
	_                [4]byte
	Mpumair0         RegisterMpumair0Type
	Mpumair1         RegisterMpumair1Type
	_                [8]byte
	Sauctrl          RegisterSauctrlType
	Sautype          RegisterSautypeType
	Saurnr           RegisterSaurnrType
	Saurbar          RegisterSaurbarType
	Saurlar          RegisterSaurlarType
	Sfsr             RegisterSfsrType
	Sfar             RegisterSfarType
	_                [4]byte
	Dhcsr            RegisterDhcsrType
	Dcrsr            RegisterDcrsrType
	Dcrdr            RegisterDcrdrType
	Demcr            RegisterDemcrType
	_                [8]byte
	Dscsr            RegisterDscsrType
	_                [244]byte
	Stir             RegisterStirType
	_                [48]byte
	Fpccr            RegisterFpccrType
	Fpcar            RegisterFpcarType
	Fpdscr           RegisterFpdscrType
	Mvfr0            RegisterMvfr0Type
	Mvfr1            RegisterMvfr1Type
	Mvfr2            RegisterMvfr2Type
	_                [112]byte
	Ddevarch         RegisterDdevarchType
	_                [12]byte
	Ddevtype         RegisterDdevtypeType
	Dpidr4           RegisterDpidr4Type
	Dpidr5           RegisterDpidr5Type
	Dpidr6           RegisterDpidr6Type
	Dpidr7           RegisterDpidr7Type
	Dpidr0           RegisterDpidr0Type
	Dpidr1           RegisterDpidr1Type
	Dpidr2           RegisterDpidr2Type
	Dpidr3           RegisterDpidr3Type
	Dcidr0           RegisterDcidr0Type
	Dcidr1           RegisterDcidr1Type
	Dcidr2           RegisterDcidr2Type
	Dcidr3           RegisterDcidr3Type
	_                [204804]byte
	Trcprgctlr       RegisterTrcprgctlrType
	_                [4]byte
	Trcstatr         RegisterTrcstatrType
	Trcconfigr       RegisterTrcconfigrType
	_                [12]byte
	Trceventctl0r    RegisterTrceventctl0rType
	Trceventctl1r    RegisterTrceventctl1rType
	_                [4]byte
	Trcstallctlr     RegisterTrcstallctlrType
	Trctsctlr        RegisterTrctsctlrType
	Trcsyncpr        RegisterTrcsyncprType
	Trcccctlr        RegisterTrcccctlrType
	_                [68]byte
	Trcvictlr        RegisterTrcvictlrType
	_                [188]byte
	Trccntrldvr0     RegisterTrccntrldvr0Type
	_                [60]byte
	Trcidr8          RegisterTrcidr8Type
	Trcidr9          RegisterTrcidr9Type
	Trcidr10         RegisterTrcidr10Type
	Trcidr11         RegisterTrcidr11Type
	Trcidr12         RegisterTrcidr12Type
	Trcidr13         RegisterTrcidr13Type
	_                [40]byte
	Trcimspec        RegisterTrcimspecType
	_                [28]byte
	Trcidr0          RegisterTrcidr0Type
	Trcidr1          RegisterTrcidr1Type
	Trcidr2          RegisterTrcidr2Type
	Trcidr3          RegisterTrcidr3Type
	Trcidr4          RegisterTrcidr4Type
	Trcidr5          RegisterTrcidr5Type
	Trcidr6          RegisterTrcidr6Type
	Trcidr7          RegisterTrcidr7Type
	_                [8]byte
	Trcrsctlr2       RegisterTrcrsctlr2Type
	Trcrsctlr3       RegisterTrcrsctlr3Type
	_                [144]byte
	Trcsscsr         RegisterTrcsscsrType
	_                [28]byte
	Trcsspcicr       RegisterTrcsspcicrType
	_                [76]byte
	Trcpdcr          RegisterTrcpdcrType
	Trcpdsr          RegisterTrcpdsrType
	_                [3020]byte
	Trcitatbidr      RegisterTrcitatbidrType
	_                [12]byte
	Trcitiatbinr     RegisterTrcitiatbinrType
	_                [4]byte
	Trcitiatboutr    RegisterTrcitiatboutrType
	_                [160]byte
	Trcclaimset      RegisterTrcclaimsetType
	Trcclaimclr      RegisterTrcclaimclrType
	_                [16]byte
	Trcauthstatus    RegisterTrcauthstatusType
	Trcdevarch       RegisterTrcdevarchType
	_                [8]byte
	Trcdevid         RegisterTrcdevidType
	Trcdevtype       RegisterTrcdevtypeType
	Trcpidr4         RegisterTrcpidr4Type
	Trcpidr5         RegisterTrcpidr5Type
	Trcpidr6         RegisterTrcpidr6Type
	Trcpidr7         RegisterTrcpidr7Type
	Trcpidr0         RegisterTrcpidr0Type
	Trcpidr1         RegisterTrcpidr1Type
	Trcpidr2         RegisterTrcpidr2Type
	Trcpidr3         RegisterTrcpidr3Type
	Trccidr0         RegisterTrccidr0Type
	Trccidr1         RegisterTrccidr1Type
	Trccidr2         RegisterTrccidr2Type
	Trccidr3         RegisterTrccidr3Type
	Cticontrol       RegisterCticontrolType
	_                [12]byte
	Ctiintack        RegisterCtiintackType
	Ctiappset        RegisterCtiappsetType
	Ctiappclear      RegisterCtiappclearType
	Ctiapppulse      RegisterCtiapppulseType
	Ctiinen0         RegisterCtiinen0Type
	Ctiinen1         RegisterCtiinen1Type
	Ctiinen2         RegisterCtiinen2Type
	Ctiinen3         RegisterCtiinen3Type
	Ctiinen4         RegisterCtiinen4Type
	Ctiinen5         RegisterCtiinen5Type
	Ctiinen6         RegisterCtiinen6Type
	Ctiinen7         RegisterCtiinen7Type
	_                [96]byte
	Ctiouten0        RegisterCtiouten0Type
	Ctiouten1        RegisterCtiouten1Type
	Ctiouten2        RegisterCtiouten2Type
	Ctiouten3        RegisterCtiouten3Type
	Ctiouten4        RegisterCtiouten4Type
	Ctiouten5        RegisterCtiouten5Type
	Ctiouten6        RegisterCtiouten6Type
	Ctiouten7        RegisterCtiouten7Type
	_                [112]byte
	Ctitriginstatus  RegisterCtitriginstatusType
	Ctitrigoutstatus RegisterCtitrigoutstatusType
	Ctichinstatus    RegisterCtichinstatusType
	_                [4]byte
	Ctigate          RegisterCtigateType
	Asicctl          RegisterAsicctlType
	_                [3484]byte
	Itchout          RegisterItchoutType
	Ittrigout        RegisterIttrigoutType
	_                [8]byte
	Itchin           RegisterItchinType
	_                [8]byte
	Itctrl           RegisterItctrlType
	_                [184]byte
	Devarch          RegisterDevarchType
	_                [8]byte
	Devid            RegisterDevidType
	Devtype          RegisterDevtypeType
	Pidr4            RegisterPidr4Type
	Pidr5            RegisterPidr5Type
	Pidr6            RegisterPidr6Type
	Pidr7            RegisterPidr7Type
	Pidr0            RegisterPidr0Type
	Pidr1            RegisterPidr1Type
	Pidr2            RegisterPidr2Type
	Pidr3            RegisterPidr3Type
	Cidr0            RegisterCidr0Type
	Cidr1            RegisterCidr1Type
	Cidr2            RegisterCidr2Type
	Cidr3            RegisterCidr3Type
}

// RegisterItmstim0Type Provides the interface for generating Instrumentation packets
type RegisterItmstim0Type uint32

func (r *RegisterItmstim0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim0FieldStimulusShift = 0
	RegisterItmstim0FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim0Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim0FieldStimulusMask) >> RegisterItmstim0FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim0Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim0FieldStimulusMask)|(uint32(value)<<RegisterItmstim0FieldStimulusShift))
}

// RegisterItmstim1Type Provides the interface for generating Instrumentation packets
type RegisterItmstim1Type uint32

func (r *RegisterItmstim1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim1FieldStimulusShift = 0
	RegisterItmstim1FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim1Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim1FieldStimulusMask) >> RegisterItmstim1FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim1Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim1FieldStimulusMask)|(uint32(value)<<RegisterItmstim1FieldStimulusShift))
}

// RegisterItmstim2Type Provides the interface for generating Instrumentation packets
type RegisterItmstim2Type uint32

func (r *RegisterItmstim2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim2FieldStimulusShift = 0
	RegisterItmstim2FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim2Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim2FieldStimulusMask) >> RegisterItmstim2FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim2Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim2FieldStimulusMask)|(uint32(value)<<RegisterItmstim2FieldStimulusShift))
}

// RegisterItmstim3Type Provides the interface for generating Instrumentation packets
type RegisterItmstim3Type uint32

func (r *RegisterItmstim3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim3FieldStimulusShift = 0
	RegisterItmstim3FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim3Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim3FieldStimulusMask) >> RegisterItmstim3FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim3Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim3FieldStimulusMask)|(uint32(value)<<RegisterItmstim3FieldStimulusShift))
}

// RegisterItmstim4Type Provides the interface for generating Instrumentation packets
type RegisterItmstim4Type uint32

func (r *RegisterItmstim4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim4FieldStimulusShift = 0
	RegisterItmstim4FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim4Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim4FieldStimulusMask) >> RegisterItmstim4FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim4Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim4FieldStimulusMask)|(uint32(value)<<RegisterItmstim4FieldStimulusShift))
}

// RegisterItmstim5Type Provides the interface for generating Instrumentation packets
type RegisterItmstim5Type uint32

func (r *RegisterItmstim5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim5FieldStimulusShift = 0
	RegisterItmstim5FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim5Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim5FieldStimulusMask) >> RegisterItmstim5FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim5Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim5FieldStimulusMask)|(uint32(value)<<RegisterItmstim5FieldStimulusShift))
}

// RegisterItmstim6Type Provides the interface for generating Instrumentation packets
type RegisterItmstim6Type uint32

func (r *RegisterItmstim6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim6FieldStimulusShift = 0
	RegisterItmstim6FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim6Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim6FieldStimulusMask) >> RegisterItmstim6FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim6Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim6FieldStimulusMask)|(uint32(value)<<RegisterItmstim6FieldStimulusShift))
}

// RegisterItmstim7Type Provides the interface for generating Instrumentation packets
type RegisterItmstim7Type uint32

func (r *RegisterItmstim7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim7FieldStimulusShift = 0
	RegisterItmstim7FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim7Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim7FieldStimulusMask) >> RegisterItmstim7FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim7Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim7FieldStimulusMask)|(uint32(value)<<RegisterItmstim7FieldStimulusShift))
}

// RegisterItmstim8Type Provides the interface for generating Instrumentation packets
type RegisterItmstim8Type uint32

func (r *RegisterItmstim8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim8FieldStimulusShift = 0
	RegisterItmstim8FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim8Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim8FieldStimulusMask) >> RegisterItmstim8FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim8Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim8FieldStimulusMask)|(uint32(value)<<RegisterItmstim8FieldStimulusShift))
}

// RegisterItmstim9Type Provides the interface for generating Instrumentation packets
type RegisterItmstim9Type uint32

func (r *RegisterItmstim9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim9FieldStimulusShift = 0
	RegisterItmstim9FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim9Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim9FieldStimulusMask) >> RegisterItmstim9FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim9Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim9FieldStimulusMask)|(uint32(value)<<RegisterItmstim9FieldStimulusShift))
}

// RegisterItmstim10Type Provides the interface for generating Instrumentation packets
type RegisterItmstim10Type uint32

func (r *RegisterItmstim10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim10FieldStimulusShift = 0
	RegisterItmstim10FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim10Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim10FieldStimulusMask) >> RegisterItmstim10FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim10Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim10FieldStimulusMask)|(uint32(value)<<RegisterItmstim10FieldStimulusShift))
}

// RegisterItmstim11Type Provides the interface for generating Instrumentation packets
type RegisterItmstim11Type uint32

func (r *RegisterItmstim11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim11FieldStimulusShift = 0
	RegisterItmstim11FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim11Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim11FieldStimulusMask) >> RegisterItmstim11FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim11Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim11FieldStimulusMask)|(uint32(value)<<RegisterItmstim11FieldStimulusShift))
}

// RegisterItmstim12Type Provides the interface for generating Instrumentation packets
type RegisterItmstim12Type uint32

func (r *RegisterItmstim12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim12FieldStimulusShift = 0
	RegisterItmstim12FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim12Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim12FieldStimulusMask) >> RegisterItmstim12FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim12Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim12FieldStimulusMask)|(uint32(value)<<RegisterItmstim12FieldStimulusShift))
}

// RegisterItmstim13Type Provides the interface for generating Instrumentation packets
type RegisterItmstim13Type uint32

func (r *RegisterItmstim13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim13FieldStimulusShift = 0
	RegisterItmstim13FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim13Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim13FieldStimulusMask) >> RegisterItmstim13FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim13Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim13FieldStimulusMask)|(uint32(value)<<RegisterItmstim13FieldStimulusShift))
}

// RegisterItmstim14Type Provides the interface for generating Instrumentation packets
type RegisterItmstim14Type uint32

func (r *RegisterItmstim14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim14FieldStimulusShift = 0
	RegisterItmstim14FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim14Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim14FieldStimulusMask) >> RegisterItmstim14FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim14Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim14FieldStimulusMask)|(uint32(value)<<RegisterItmstim14FieldStimulusShift))
}

// RegisterItmstim15Type Provides the interface for generating Instrumentation packets
type RegisterItmstim15Type uint32

func (r *RegisterItmstim15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim15FieldStimulusShift = 0
	RegisterItmstim15FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim15Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim15FieldStimulusMask) >> RegisterItmstim15FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim15Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim15FieldStimulusMask)|(uint32(value)<<RegisterItmstim15FieldStimulusShift))
}

// RegisterItmstim16Type Provides the interface for generating Instrumentation packets
type RegisterItmstim16Type uint32

func (r *RegisterItmstim16Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim16Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim16Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim16Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim16Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim16FieldStimulusShift = 0
	RegisterItmstim16FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim16Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim16FieldStimulusMask) >> RegisterItmstim16FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim16Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim16FieldStimulusMask)|(uint32(value)<<RegisterItmstim16FieldStimulusShift))
}

// RegisterItmstim17Type Provides the interface for generating Instrumentation packets
type RegisterItmstim17Type uint32

func (r *RegisterItmstim17Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim17Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim17Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim17Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim17Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim17FieldStimulusShift = 0
	RegisterItmstim17FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim17Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim17FieldStimulusMask) >> RegisterItmstim17FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim17Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim17FieldStimulusMask)|(uint32(value)<<RegisterItmstim17FieldStimulusShift))
}

// RegisterItmstim18Type Provides the interface for generating Instrumentation packets
type RegisterItmstim18Type uint32

func (r *RegisterItmstim18Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim18Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim18Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim18Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim18Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim18FieldStimulusShift = 0
	RegisterItmstim18FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim18Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim18FieldStimulusMask) >> RegisterItmstim18FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim18Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim18FieldStimulusMask)|(uint32(value)<<RegisterItmstim18FieldStimulusShift))
}

// RegisterItmstim19Type Provides the interface for generating Instrumentation packets
type RegisterItmstim19Type uint32

func (r *RegisterItmstim19Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim19Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim19Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim19Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim19Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim19FieldStimulusShift = 0
	RegisterItmstim19FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim19Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim19FieldStimulusMask) >> RegisterItmstim19FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim19Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim19FieldStimulusMask)|(uint32(value)<<RegisterItmstim19FieldStimulusShift))
}

// RegisterItmstim20Type Provides the interface for generating Instrumentation packets
type RegisterItmstim20Type uint32

func (r *RegisterItmstim20Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim20Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim20Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim20Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim20Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim20FieldStimulusShift = 0
	RegisterItmstim20FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim20Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim20FieldStimulusMask) >> RegisterItmstim20FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim20Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim20FieldStimulusMask)|(uint32(value)<<RegisterItmstim20FieldStimulusShift))
}

// RegisterItmstim21Type Provides the interface for generating Instrumentation packets
type RegisterItmstim21Type uint32

func (r *RegisterItmstim21Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim21Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim21Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim21Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim21Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim21FieldStimulusShift = 0
	RegisterItmstim21FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim21Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim21FieldStimulusMask) >> RegisterItmstim21FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim21Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim21FieldStimulusMask)|(uint32(value)<<RegisterItmstim21FieldStimulusShift))
}

// RegisterItmstim22Type Provides the interface for generating Instrumentation packets
type RegisterItmstim22Type uint32

func (r *RegisterItmstim22Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim22Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim22Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim22Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim22Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim22FieldStimulusShift = 0
	RegisterItmstim22FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim22Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim22FieldStimulusMask) >> RegisterItmstim22FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim22Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim22FieldStimulusMask)|(uint32(value)<<RegisterItmstim22FieldStimulusShift))
}

// RegisterItmstim23Type Provides the interface for generating Instrumentation packets
type RegisterItmstim23Type uint32

func (r *RegisterItmstim23Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim23Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim23Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim23Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim23Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim23FieldStimulusShift = 0
	RegisterItmstim23FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim23Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim23FieldStimulusMask) >> RegisterItmstim23FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim23Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim23FieldStimulusMask)|(uint32(value)<<RegisterItmstim23FieldStimulusShift))
}

// RegisterItmstim24Type Provides the interface for generating Instrumentation packets
type RegisterItmstim24Type uint32

func (r *RegisterItmstim24Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim24Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim24Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim24Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim24Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim24FieldStimulusShift = 0
	RegisterItmstim24FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim24Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim24FieldStimulusMask) >> RegisterItmstim24FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim24Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim24FieldStimulusMask)|(uint32(value)<<RegisterItmstim24FieldStimulusShift))
}

// RegisterItmstim25Type Provides the interface for generating Instrumentation packets
type RegisterItmstim25Type uint32

func (r *RegisterItmstim25Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim25Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim25Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim25Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim25Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim25FieldStimulusShift = 0
	RegisterItmstim25FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim25Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim25FieldStimulusMask) >> RegisterItmstim25FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim25Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim25FieldStimulusMask)|(uint32(value)<<RegisterItmstim25FieldStimulusShift))
}

// RegisterItmstim26Type Provides the interface for generating Instrumentation packets
type RegisterItmstim26Type uint32

func (r *RegisterItmstim26Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim26Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim26Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim26Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim26Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim26FieldStimulusShift = 0
	RegisterItmstim26FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim26Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim26FieldStimulusMask) >> RegisterItmstim26FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim26Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim26FieldStimulusMask)|(uint32(value)<<RegisterItmstim26FieldStimulusShift))
}

// RegisterItmstim27Type Provides the interface for generating Instrumentation packets
type RegisterItmstim27Type uint32

func (r *RegisterItmstim27Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim27Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim27Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim27Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim27Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim27FieldStimulusShift = 0
	RegisterItmstim27FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim27Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim27FieldStimulusMask) >> RegisterItmstim27FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim27Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim27FieldStimulusMask)|(uint32(value)<<RegisterItmstim27FieldStimulusShift))
}

// RegisterItmstim28Type Provides the interface for generating Instrumentation packets
type RegisterItmstim28Type uint32

func (r *RegisterItmstim28Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim28Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim28Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim28Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim28Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim28FieldStimulusShift = 0
	RegisterItmstim28FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim28Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim28FieldStimulusMask) >> RegisterItmstim28FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim28Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim28FieldStimulusMask)|(uint32(value)<<RegisterItmstim28FieldStimulusShift))
}

// RegisterItmstim29Type Provides the interface for generating Instrumentation packets
type RegisterItmstim29Type uint32

func (r *RegisterItmstim29Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim29Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim29Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim29Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim29Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim29FieldStimulusShift = 0
	RegisterItmstim29FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim29Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim29FieldStimulusMask) >> RegisterItmstim29FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim29Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim29FieldStimulusMask)|(uint32(value)<<RegisterItmstim29FieldStimulusShift))
}

// RegisterItmstim30Type Provides the interface for generating Instrumentation packets
type RegisterItmstim30Type uint32

func (r *RegisterItmstim30Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim30Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim30Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim30Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim30Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim30FieldStimulusShift = 0
	RegisterItmstim30FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim30Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim30FieldStimulusMask) >> RegisterItmstim30FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim30Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim30FieldStimulusMask)|(uint32(value)<<RegisterItmstim30FieldStimulusShift))
}

// RegisterItmstim31Type Provides the interface for generating Instrumentation packets
type RegisterItmstim31Type uint32

func (r *RegisterItmstim31Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmstim31Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmstim31Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmstim31Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmstim31Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmstim31FieldStimulusShift = 0
	RegisterItmstim31FieldStimulusMask  = 0xffffffff
)

// GetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim31Type) GetStimulus() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmstim31FieldStimulusMask) >> RegisterItmstim31FieldStimulusShift)
}

// SetStimulus Data to write to the Stimulus Port FIFO, for forwarding as an Instrumentation packet. The size of write access determines the type of Instrumentation packet generated.
func (r *RegisterItmstim31Type) SetStimulus(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmstim31FieldStimulusMask)|(uint32(value)<<RegisterItmstim31FieldStimulusShift))
}

// RegisterItmter0Type Provide an individual enable bit for each ITM_STIM register
type RegisterItmter0Type uint32

func (r *RegisterItmter0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmter0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmter0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmter0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmter0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmter0FieldStimenaShift = 0
	RegisterItmter0FieldStimenaMask  = 0xffffffff
)

// GetStimena For STIMENA[m] in ITM_TER*n, controls whether ITM_STIM(32*n + m) is enabled
func (r *RegisterItmter0Type) GetStimena() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterItmter0FieldStimenaMask) >> RegisterItmter0FieldStimenaShift)
}

// SetStimena For STIMENA[m] in ITM_TER*n, controls whether ITM_STIM(32*n + m) is enabled
func (r *RegisterItmter0Type) SetStimena(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmter0FieldStimenaMask)|(uint32(value)<<RegisterItmter0FieldStimenaShift))
}

// RegisterItmtprType Controls which stimulus ports can be accessed by unprivileged code
type RegisterItmtprType uint32

func (r *RegisterItmtprType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmtprType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmtprType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmtprType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmtprType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmtprFieldPrivmaskShift = 0
	RegisterItmtprFieldPrivmaskMask  = 0xf
)

// GetPrivmask Bit mask to enable tracing on ITM stimulus ports
func (r *RegisterItmtprType) GetPrivmask() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmtprFieldPrivmaskMask) >> RegisterItmtprFieldPrivmaskShift)
}

// SetPrivmask Bit mask to enable tracing on ITM stimulus ports
func (r *RegisterItmtprType) SetPrivmask(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmtprFieldPrivmaskMask)|(uint32(value)<<RegisterItmtprFieldPrivmaskShift))
}

// RegisterItmtcrType Configures and controls transfers through the ITM interface
type RegisterItmtcrType uint32

func (r *RegisterItmtcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmtcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmtcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmtcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmtcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmtcrFieldItmenaShift = 0
	RegisterItmtcrFieldItmenaMask  = 0x1
)

// GetItmena Enables the ITM
func (r *RegisterItmtcrType) GetItmena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterItmtcrFieldItmenaMask) != 0
}

// SetItmena Enables the ITM
func (r *RegisterItmtcrType) SetItmena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterItmtcrFieldItmenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterItmtcrFieldItmenaMask)
	}
}

const (
	RegisterItmtcrFieldTsenaShift = 1
	RegisterItmtcrFieldTsenaMask  = 0x2
)

// GetTsena Enables Local timestamp generation
func (r *RegisterItmtcrType) GetTsena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterItmtcrFieldTsenaMask) != 0
}

// SetTsena Enables Local timestamp generation
func (r *RegisterItmtcrType) SetTsena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterItmtcrFieldTsenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterItmtcrFieldTsenaMask)
	}
}

const (
	RegisterItmtcrFieldSyncenaShift = 2
	RegisterItmtcrFieldSyncenaMask  = 0x4
)

// GetSyncena Enables Synchronization packet transmission for a synchronous TPIU
func (r *RegisterItmtcrType) GetSyncena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterItmtcrFieldSyncenaMask) != 0
}

// SetSyncena Enables Synchronization packet transmission for a synchronous TPIU
func (r *RegisterItmtcrType) SetSyncena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterItmtcrFieldSyncenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterItmtcrFieldSyncenaMask)
	}
}

const (
	RegisterItmtcrFieldTxenaShift = 3
	RegisterItmtcrFieldTxenaMask  = 0x8
)

// GetTxena Enables forwarding of hardware event packet from the DWT unit to the ITM for output to the TPIU
func (r *RegisterItmtcrType) GetTxena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterItmtcrFieldTxenaMask) != 0
}

// SetTxena Enables forwarding of hardware event packet from the DWT unit to the ITM for output to the TPIU
func (r *RegisterItmtcrType) SetTxena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterItmtcrFieldTxenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterItmtcrFieldTxenaMask)
	}
}

const (
	RegisterItmtcrFieldSwoenaShift = 4
	RegisterItmtcrFieldSwoenaMask  = 0x10
)

// GetSwoena Enables asynchronous clocking of the timestamp counter
func (r *RegisterItmtcrType) GetSwoena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterItmtcrFieldSwoenaMask) != 0
}

// SetSwoena Enables asynchronous clocking of the timestamp counter
func (r *RegisterItmtcrType) SetSwoena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterItmtcrFieldSwoenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterItmtcrFieldSwoenaMask)
	}
}

const (
	RegisterItmtcrFieldStallenaShift = 5
	RegisterItmtcrFieldStallenaMask  = 0x20
)

// GetStallena Stall the PE to guarantee delivery of Data Trace packets.
func (r *RegisterItmtcrType) GetStallena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterItmtcrFieldStallenaMask) != 0
}

// SetStallena Stall the PE to guarantee delivery of Data Trace packets.
func (r *RegisterItmtcrType) SetStallena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterItmtcrFieldStallenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterItmtcrFieldStallenaMask)
	}
}

const (
	RegisterItmtcrFieldTsprescaleShift = 8
	RegisterItmtcrFieldTsprescaleMask  = 0x300
)

// GetTsprescale Local timestamp prescaler, used with the trace packet reference clock
func (r *RegisterItmtcrType) GetTsprescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmtcrFieldTsprescaleMask) >> RegisterItmtcrFieldTsprescaleShift)
}

// SetTsprescale Local timestamp prescaler, used with the trace packet reference clock
func (r *RegisterItmtcrType) SetTsprescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmtcrFieldTsprescaleMask)|(uint32(value)<<RegisterItmtcrFieldTsprescaleShift))
}

const (
	RegisterItmtcrFieldGtsfreqShift = 10
	RegisterItmtcrFieldGtsfreqMask  = 0xc00
)

// GetGtsfreq Defines how often the ITM generates a global timestamp, based on the global timestamp clock frequency, or disables generation of global timestamps
func (r *RegisterItmtcrType) GetGtsfreq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmtcrFieldGtsfreqMask) >> RegisterItmtcrFieldGtsfreqShift)
}

// SetGtsfreq Defines how often the ITM generates a global timestamp, based on the global timestamp clock frequency, or disables generation of global timestamps
func (r *RegisterItmtcrType) SetGtsfreq(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmtcrFieldGtsfreqMask)|(uint32(value)<<RegisterItmtcrFieldGtsfreqShift))
}

const (
	RegisterItmtcrFieldTracebusidShift = 16
	RegisterItmtcrFieldTracebusidMask  = 0x7f0000
)

// GetTracebusid Identifier for multi-source trace stream formatting. If multi-source trace is in use, the debugger must write a unique non-zero trace ID value to this field
func (r *RegisterItmtcrType) GetTracebusid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmtcrFieldTracebusidMask) >> RegisterItmtcrFieldTracebusidShift)
}

// SetTracebusid Identifier for multi-source trace stream formatting. If multi-source trace is in use, the debugger must write a unique non-zero trace ID value to this field
func (r *RegisterItmtcrType) SetTracebusid(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItmtcrFieldTracebusidMask)|(uint32(value)<<RegisterItmtcrFieldTracebusidShift))
}

const (
	RegisterItmtcrFieldBusyShift = 23
	RegisterItmtcrFieldBusyMask  = 0x800000
)

// GetBusy Indicates whether the ITM is currently processing events
func (r *RegisterItmtcrType) GetBusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterItmtcrFieldBusyMask) != 0
}

// RegisterIntatreadyType Integration Mode: Read ATB Ready
type RegisterIntatreadyType uint32

func (r *RegisterIntatreadyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntatreadyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntatreadyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntatreadyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntatreadyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntatreadyFieldAtreadyShift = 0
	RegisterIntatreadyFieldAtreadyMask  = 0x1
)

// GetAtready A read of this bit returns the value of ATREADY
func (r *RegisterIntatreadyType) GetAtready() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntatreadyFieldAtreadyMask) != 0
}

const (
	RegisterIntatreadyFieldAfvalidShift = 1
	RegisterIntatreadyFieldAfvalidMask  = 0x2
)

// GetAfvalid A read of this bit returns the value of AFVALID
func (r *RegisterIntatreadyType) GetAfvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntatreadyFieldAfvalidMask) != 0
}

// RegisterIntatvalidType Integration Mode: Write ATB Valid
type RegisterIntatvalidType uint32

func (r *RegisterIntatvalidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntatvalidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntatvalidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntatvalidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntatvalidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntatvalidFieldAtreadyShift = 0
	RegisterIntatvalidFieldAtreadyMask  = 0x1
)

// GetAtready A write to this bit gives the value of ATVALID
func (r *RegisterIntatvalidType) GetAtready() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntatvalidFieldAtreadyMask) != 0
}

// SetAtready A write to this bit gives the value of ATVALID
func (r *RegisterIntatvalidType) SetAtready(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntatvalidFieldAtreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntatvalidFieldAtreadyMask)
	}
}

const (
	RegisterIntatvalidFieldAfreadyShift = 1
	RegisterIntatvalidFieldAfreadyMask  = 0x2
)

// GetAfready A write to this bit gives the value of AFREADY
func (r *RegisterIntatvalidType) GetAfready() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntatvalidFieldAfreadyMask) != 0
}

// SetAfready A write to this bit gives the value of AFREADY
func (r *RegisterIntatvalidType) SetAfready(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntatvalidFieldAfreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntatvalidFieldAfreadyMask)
	}
}

// RegisterItmitctrlType Integration Mode Control Register
type RegisterItmitctrlType uint32

func (r *RegisterItmitctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmitctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmitctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmitctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmitctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmitctrlFieldImeShift = 0
	RegisterItmitctrlFieldImeMask  = 0x1
)

// GetIme Integration mode enable bit - The possible values are: 0 - The trace unit is not in integration mode. 1 - The trace unit is in integration mode. This mode enables: A debug agent to perform topology detection. SoC test software to perform integration testing.
func (r *RegisterItmitctrlType) GetIme() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterItmitctrlFieldImeMask) != 0
}

// SetIme Integration mode enable bit - The possible values are: 0 - The trace unit is not in integration mode. 1 - The trace unit is in integration mode. This mode enables: A debug agent to perform topology detection. SoC test software to perform integration testing.
func (r *RegisterItmitctrlType) SetIme(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterItmitctrlFieldImeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterItmitctrlFieldImeMask)
	}
}

// RegisterItmdevarchType Provides CoreSight discovery information for the ITM
type RegisterItmdevarchType uint32

func (r *RegisterItmdevarchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmdevarchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmdevarchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmdevarchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmdevarchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmdevarchFieldArchpartShift = 0
	RegisterItmdevarchFieldArchpartMask  = 0xfff
)

// GetArchpart Defines the architecture of the component
func (r *RegisterItmdevarchType) GetArchpart() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterItmdevarchFieldArchpartMask) >> RegisterItmdevarchFieldArchpartShift)
}

const (
	RegisterItmdevarchFieldArchverShift = 12
	RegisterItmdevarchFieldArchverMask  = 0xf000
)

// GetArchver Defines the architecture version of the component
func (r *RegisterItmdevarchType) GetArchver() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmdevarchFieldArchverMask) >> RegisterItmdevarchFieldArchverShift)
}

const (
	RegisterItmdevarchFieldRevisionShift = 16
	RegisterItmdevarchFieldRevisionMask  = 0xf0000
)

// GetRevision Defines the architecture revision of the component
func (r *RegisterItmdevarchType) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmdevarchFieldRevisionMask) >> RegisterItmdevarchFieldRevisionShift)
}

const (
	RegisterItmdevarchFieldPresentShift = 20
	RegisterItmdevarchFieldPresentMask  = 0x100000
)

// GetPresent Defines that the DEVARCH register is present
func (r *RegisterItmdevarchType) GetPresent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterItmdevarchFieldPresentMask) != 0
}

const (
	RegisterItmdevarchFieldArchitectShift = 21
	RegisterItmdevarchFieldArchitectMask  = 0xffe00000
)

// GetArchitect Defines the architect of the component. Bits [31:28] are the JEP106 continuation code (JEP106 bank ID, minus 1) and bits [27:21] are the JEP106 ID code.
func (r *RegisterItmdevarchType) GetArchitect() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterItmdevarchFieldArchitectMask) >> RegisterItmdevarchFieldArchitectShift)
}

// RegisterItmdevtypeType Provides CoreSight discovery information for the ITM
type RegisterItmdevtypeType uint32

func (r *RegisterItmdevtypeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmdevtypeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmdevtypeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmdevtypeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmdevtypeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmdevtypeFieldMajorShift = 0
	RegisterItmdevtypeFieldMajorMask  = 0xf
)

// GetMajor Component major type
func (r *RegisterItmdevtypeType) GetMajor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmdevtypeFieldMajorMask) >> RegisterItmdevtypeFieldMajorShift)
}

const (
	RegisterItmdevtypeFieldSubShift = 4
	RegisterItmdevtypeFieldSubMask  = 0xf0
)

// GetSub Component sub-type
func (r *RegisterItmdevtypeType) GetSub() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmdevtypeFieldSubMask) >> RegisterItmdevtypeFieldSubShift)
}

// RegisterItmpidr4Type Provides CoreSight discovery information for the ITM
type RegisterItmpidr4Type uint32

func (r *RegisterItmpidr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmpidr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmpidr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmpidr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmpidr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmpidr4FieldDes2Shift = 0
	RegisterItmpidr4FieldDes2Mask  = 0xf
)

// GetDes2 See CoreSight Architecture Specification
func (r *RegisterItmpidr4Type) GetDes2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmpidr4FieldDes2Mask) >> RegisterItmpidr4FieldDes2Shift)
}

const (
	RegisterItmpidr4FieldSizeShift = 4
	RegisterItmpidr4FieldSizeMask  = 0xf0
)

// GetSize See CoreSight Architecture Specification
func (r *RegisterItmpidr4Type) GetSize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmpidr4FieldSizeMask) >> RegisterItmpidr4FieldSizeShift)
}

// RegisterItmpidr5Type Provides CoreSight discovery information for the ITM
type RegisterItmpidr5Type uint32

func (r *RegisterItmpidr5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmpidr5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmpidr5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmpidr5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmpidr5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterItmpidr6Type Provides CoreSight discovery information for the ITM
type RegisterItmpidr6Type uint32

func (r *RegisterItmpidr6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmpidr6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmpidr6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmpidr6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmpidr6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterItmpidr7Type Provides CoreSight discovery information for the ITM
type RegisterItmpidr7Type uint32

func (r *RegisterItmpidr7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmpidr7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmpidr7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmpidr7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmpidr7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterItmpidr0Type Provides CoreSight discovery information for the ITM
type RegisterItmpidr0Type uint32

func (r *RegisterItmpidr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmpidr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmpidr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmpidr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmpidr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmpidr0FieldPart0Shift = 0
	RegisterItmpidr0FieldPart0Mask  = 0xff
)

// GetPart0 See CoreSight Architecture Specification
func (r *RegisterItmpidr0Type) GetPart0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmpidr0FieldPart0Mask) >> RegisterItmpidr0FieldPart0Shift)
}

// RegisterItmpidr1Type Provides CoreSight discovery information for the ITM
type RegisterItmpidr1Type uint32

func (r *RegisterItmpidr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmpidr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmpidr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmpidr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmpidr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmpidr1FieldPart1Shift = 0
	RegisterItmpidr1FieldPart1Mask  = 0xf
)

// GetPart1 See CoreSight Architecture Specification
func (r *RegisterItmpidr1Type) GetPart1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmpidr1FieldPart1Mask) >> RegisterItmpidr1FieldPart1Shift)
}

const (
	RegisterItmpidr1FieldDes0Shift = 4
	RegisterItmpidr1FieldDes0Mask  = 0xf0
)

// GetDes0 See CoreSight Architecture Specification
func (r *RegisterItmpidr1Type) GetDes0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmpidr1FieldDes0Mask) >> RegisterItmpidr1FieldDes0Shift)
}

// RegisterItmpidr2Type Provides CoreSight discovery information for the ITM
type RegisterItmpidr2Type uint32

func (r *RegisterItmpidr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmpidr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmpidr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmpidr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmpidr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmpidr2FieldDes1Shift = 0
	RegisterItmpidr2FieldDes1Mask  = 0x7
)

// GetDes1 See CoreSight Architecture Specification
func (r *RegisterItmpidr2Type) GetDes1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmpidr2FieldDes1Mask) >> RegisterItmpidr2FieldDes1Shift)
}

const (
	RegisterItmpidr2FieldJedecShift = 3
	RegisterItmpidr2FieldJedecMask  = 0x8
)

// GetJedec See CoreSight Architecture Specification
func (r *RegisterItmpidr2Type) GetJedec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterItmpidr2FieldJedecMask) != 0
}

const (
	RegisterItmpidr2FieldRevisionShift = 4
	RegisterItmpidr2FieldRevisionMask  = 0xf0
)

// GetRevision See CoreSight Architecture Specification
func (r *RegisterItmpidr2Type) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmpidr2FieldRevisionMask) >> RegisterItmpidr2FieldRevisionShift)
}

// RegisterItmpidr3Type Provides CoreSight discovery information for the ITM
type RegisterItmpidr3Type uint32

func (r *RegisterItmpidr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmpidr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmpidr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmpidr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmpidr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmpidr3FieldCmodShift = 0
	RegisterItmpidr3FieldCmodMask  = 0xf
)

// GetCmod See CoreSight Architecture Specification
func (r *RegisterItmpidr3Type) GetCmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmpidr3FieldCmodMask) >> RegisterItmpidr3FieldCmodShift)
}

const (
	RegisterItmpidr3FieldRevandShift = 4
	RegisterItmpidr3FieldRevandMask  = 0xf0
)

// GetRevand See CoreSight Architecture Specification
func (r *RegisterItmpidr3Type) GetRevand() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmpidr3FieldRevandMask) >> RegisterItmpidr3FieldRevandShift)
}

// RegisterItmcidr0Type Provides CoreSight discovery information for the ITM
type RegisterItmcidr0Type uint32

func (r *RegisterItmcidr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmcidr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmcidr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmcidr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmcidr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmcidr0FieldPrmbl0Shift = 0
	RegisterItmcidr0FieldPrmbl0Mask  = 0xff
)

// GetPrmbl0 See CoreSight Architecture Specification
func (r *RegisterItmcidr0Type) GetPrmbl0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmcidr0FieldPrmbl0Mask) >> RegisterItmcidr0FieldPrmbl0Shift)
}

// RegisterItmcidr1Type Provides CoreSight discovery information for the ITM
type RegisterItmcidr1Type uint32

func (r *RegisterItmcidr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmcidr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmcidr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmcidr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmcidr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmcidr1FieldPrmbl1Shift = 0
	RegisterItmcidr1FieldPrmbl1Mask  = 0xf
)

// GetPrmbl1 See CoreSight Architecture Specification
func (r *RegisterItmcidr1Type) GetPrmbl1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmcidr1FieldPrmbl1Mask) >> RegisterItmcidr1FieldPrmbl1Shift)
}

const (
	RegisterItmcidr1FieldClassShift = 4
	RegisterItmcidr1FieldClassMask  = 0xf0
)

// GetClass See CoreSight Architecture Specification
func (r *RegisterItmcidr1Type) GetClass() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmcidr1FieldClassMask) >> RegisterItmcidr1FieldClassShift)
}

// RegisterItmcidr2Type Provides CoreSight discovery information for the ITM
type RegisterItmcidr2Type uint32

func (r *RegisterItmcidr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmcidr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmcidr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmcidr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmcidr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmcidr2FieldPrmbl2Shift = 0
	RegisterItmcidr2FieldPrmbl2Mask  = 0xff
)

// GetPrmbl2 See CoreSight Architecture Specification
func (r *RegisterItmcidr2Type) GetPrmbl2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmcidr2FieldPrmbl2Mask) >> RegisterItmcidr2FieldPrmbl2Shift)
}

// RegisterItmcidr3Type Provides CoreSight discovery information for the ITM
type RegisterItmcidr3Type uint32

func (r *RegisterItmcidr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItmcidr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItmcidr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItmcidr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItmcidr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItmcidr3FieldPrmbl3Shift = 0
	RegisterItmcidr3FieldPrmbl3Mask  = 0xff
)

// GetPrmbl3 See CoreSight Architecture Specification
func (r *RegisterItmcidr3Type) GetPrmbl3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItmcidr3FieldPrmbl3Mask) >> RegisterItmcidr3FieldPrmbl3Shift)
}

// RegisterDwtctrlType Provides configuration and status information for the DWT unit, and used to control features of the unit
type RegisterDwtctrlType uint32

func (r *RegisterDwtctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtctrlFieldCyccntenaShift = 0
	RegisterDwtctrlFieldCyccntenaMask  = 0x1
)

// GetCyccntena Enables CYCCNT
func (r *RegisterDwtctrlType) GetCyccntena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldCyccntenaMask) != 0
}

// SetCyccntena Enables CYCCNT
func (r *RegisterDwtctrlType) SetCyccntena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDwtctrlFieldCyccntenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDwtctrlFieldCyccntenaMask)
	}
}

const (
	RegisterDwtctrlFieldPostpresetShift = 1
	RegisterDwtctrlFieldPostpresetMask  = 0x1e
)

// GetPostpreset Reload value for the POSTCNT counter
func (r *RegisterDwtctrlType) GetPostpreset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldPostpresetMask) >> RegisterDwtctrlFieldPostpresetShift)
}

// SetPostpreset Reload value for the POSTCNT counter
func (r *RegisterDwtctrlType) SetPostpreset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtctrlFieldPostpresetMask)|(uint32(value)<<RegisterDwtctrlFieldPostpresetShift))
}

const (
	RegisterDwtctrlFieldPostinitShift = 5
	RegisterDwtctrlFieldPostinitMask  = 0x1e0
)

// GetPostinit Initial value for the POSTCNT counter
func (r *RegisterDwtctrlType) GetPostinit() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldPostinitMask) >> RegisterDwtctrlFieldPostinitShift)
}

// SetPostinit Initial value for the POSTCNT counter
func (r *RegisterDwtctrlType) SetPostinit(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtctrlFieldPostinitMask)|(uint32(value)<<RegisterDwtctrlFieldPostinitShift))
}

const (
	RegisterDwtctrlFieldCyctapShift = 9
	RegisterDwtctrlFieldCyctapMask  = 0x200
)

// GetCyctap Selects the position of the POSTCNT tap on the CYCCNT counter
func (r *RegisterDwtctrlType) GetCyctap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldCyctapMask) != 0
}

// SetCyctap Selects the position of the POSTCNT tap on the CYCCNT counter
func (r *RegisterDwtctrlType) SetCyctap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDwtctrlFieldCyctapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDwtctrlFieldCyctapMask)
	}
}

const (
	RegisterDwtctrlFieldSynctapShift = 10
	RegisterDwtctrlFieldSynctapMask  = 0xc00
)

// GetSynctap Selects the position of the synchronization packet counter tap on the CYCCNT counter. This determines the Synchronization packet rate
func (r *RegisterDwtctrlType) GetSynctap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldSynctapMask) >> RegisterDwtctrlFieldSynctapShift)
}

// SetSynctap Selects the position of the synchronization packet counter tap on the CYCCNT counter. This determines the Synchronization packet rate
func (r *RegisterDwtctrlType) SetSynctap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtctrlFieldSynctapMask)|(uint32(value)<<RegisterDwtctrlFieldSynctapShift))
}

const (
	RegisterDwtctrlFieldPcsamplenaShift = 12
	RegisterDwtctrlFieldPcsamplenaMask  = 0x1000
)

// GetPcsamplena Enables use of POSTCNT counter as a timer for Periodic PC Sample packet generation
func (r *RegisterDwtctrlType) GetPcsamplena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldPcsamplenaMask) != 0
}

// SetPcsamplena Enables use of POSTCNT counter as a timer for Periodic PC Sample packet generation
func (r *RegisterDwtctrlType) SetPcsamplena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDwtctrlFieldPcsamplenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDwtctrlFieldPcsamplenaMask)
	}
}

const (
	RegisterDwtctrlFieldExttrcenaShift = 16
	RegisterDwtctrlFieldExttrcenaMask  = 0x10000
)

// GetExttrcena Enables generation of Exception Trace packets
func (r *RegisterDwtctrlType) GetExttrcena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldExttrcenaMask) != 0
}

// SetExttrcena Enables generation of Exception Trace packets
func (r *RegisterDwtctrlType) SetExttrcena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDwtctrlFieldExttrcenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDwtctrlFieldExttrcenaMask)
	}
}

const (
	RegisterDwtctrlFieldCpievtenaShift = 17
	RegisterDwtctrlFieldCpievtenaMask  = 0x20000
)

// GetCpievtena Enables DWT_CPICNT counter
func (r *RegisterDwtctrlType) GetCpievtena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldCpievtenaMask) != 0
}

// SetCpievtena Enables DWT_CPICNT counter
func (r *RegisterDwtctrlType) SetCpievtena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDwtctrlFieldCpievtenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDwtctrlFieldCpievtenaMask)
	}
}

const (
	RegisterDwtctrlFieldExcevtenaShift = 18
	RegisterDwtctrlFieldExcevtenaMask  = 0x40000
)

// GetExcevtena Enables DWT_EXCCNT counter
func (r *RegisterDwtctrlType) GetExcevtena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldExcevtenaMask) != 0
}

// SetExcevtena Enables DWT_EXCCNT counter
func (r *RegisterDwtctrlType) SetExcevtena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDwtctrlFieldExcevtenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDwtctrlFieldExcevtenaMask)
	}
}

const (
	RegisterDwtctrlFieldSleepevtenaShift = 19
	RegisterDwtctrlFieldSleepevtenaMask  = 0x80000
)

// GetSleepevtena Enable DWT_SLEEPCNT counter
func (r *RegisterDwtctrlType) GetSleepevtena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldSleepevtenaMask) != 0
}

// SetSleepevtena Enable DWT_SLEEPCNT counter
func (r *RegisterDwtctrlType) SetSleepevtena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDwtctrlFieldSleepevtenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDwtctrlFieldSleepevtenaMask)
	}
}

const (
	RegisterDwtctrlFieldLsuevtenaShift = 20
	RegisterDwtctrlFieldLsuevtenaMask  = 0x100000
)

// GetLsuevtena Enables DWT_LSUCNT counter
func (r *RegisterDwtctrlType) GetLsuevtena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldLsuevtenaMask) != 0
}

// SetLsuevtena Enables DWT_LSUCNT counter
func (r *RegisterDwtctrlType) SetLsuevtena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDwtctrlFieldLsuevtenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDwtctrlFieldLsuevtenaMask)
	}
}

const (
	RegisterDwtctrlFieldFoldevtenaShift = 21
	RegisterDwtctrlFieldFoldevtenaMask  = 0x200000
)

// GetFoldevtena Enables DWT_FOLDCNT counter
func (r *RegisterDwtctrlType) GetFoldevtena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldFoldevtenaMask) != 0
}

// SetFoldevtena Enables DWT_FOLDCNT counter
func (r *RegisterDwtctrlType) SetFoldevtena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDwtctrlFieldFoldevtenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDwtctrlFieldFoldevtenaMask)
	}
}

const (
	RegisterDwtctrlFieldCycevtenaShift = 22
	RegisterDwtctrlFieldCycevtenaMask  = 0x400000
)

// GetCycevtena Enables Event Counter packet generation on POSTCNT underflow
func (r *RegisterDwtctrlType) GetCycevtena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldCycevtenaMask) != 0
}

// SetCycevtena Enables Event Counter packet generation on POSTCNT underflow
func (r *RegisterDwtctrlType) SetCycevtena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDwtctrlFieldCycevtenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDwtctrlFieldCycevtenaMask)
	}
}

const (
	RegisterDwtctrlFieldCycdissShift = 23
	RegisterDwtctrlFieldCycdissMask  = 0x800000
)

// GetCycdiss Controls whether the cycle counter is disabled in Secure state
func (r *RegisterDwtctrlType) GetCycdiss() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldCycdissMask) != 0
}

// SetCycdiss Controls whether the cycle counter is disabled in Secure state
func (r *RegisterDwtctrlType) SetCycdiss(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDwtctrlFieldCycdissMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDwtctrlFieldCycdissMask)
	}
}

const (
	RegisterDwtctrlFieldNoprfcntShift = 24
	RegisterDwtctrlFieldNoprfcntMask  = 0x1000000
)

// GetNoprfcnt Indicates whether the implementation does not include the profiling counters
func (r *RegisterDwtctrlType) GetNoprfcnt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldNoprfcntMask) != 0
}

const (
	RegisterDwtctrlFieldNocyccntShift = 25
	RegisterDwtctrlFieldNocyccntMask  = 0x2000000
)

// GetNocyccnt Indicates whether the implementation does not include a cycle counter
func (r *RegisterDwtctrlType) GetNocyccnt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldNocyccntMask) != 0
}

const (
	RegisterDwtctrlFieldNoexttrigShift = 26
	RegisterDwtctrlFieldNoexttrigMask  = 0x4000000
)

// GetNoexttrig Reserved, RAZ
func (r *RegisterDwtctrlType) GetNoexttrig() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldNoexttrigMask) != 0
}

const (
	RegisterDwtctrlFieldNotrcpktShift = 27
	RegisterDwtctrlFieldNotrcpktMask  = 0x8000000
)

// GetNotrcpkt Indicates whether the implementation does not support trace
func (r *RegisterDwtctrlType) GetNotrcpkt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldNotrcpktMask) != 0
}

const (
	RegisterDwtctrlFieldNumcompShift = 28
	RegisterDwtctrlFieldNumcompMask  = 0xf0000000
)

// GetNumcomp Number of DWT comparators implemented
func (r *RegisterDwtctrlType) GetNumcomp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtctrlFieldNumcompMask) >> RegisterDwtctrlFieldNumcompShift)
}

// RegisterDwtcyccntType Shows or sets the value of the processor cycle counter, CYCCNT
type RegisterDwtcyccntType uint32

func (r *RegisterDwtcyccntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtcyccntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtcyccntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtcyccntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtcyccntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtcyccntFieldCyccntShift = 0
	RegisterDwtcyccntFieldCyccntMask  = 0xffffffff
)

// GetCyccnt Increments one on each processor clock cycle when DWT_CTRL.CYCCNTENA == 1 and DEMCR.TRCENA == 1. On overflow, CYCCNT wraps to zero
func (r *RegisterDwtcyccntType) GetCyccnt() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDwtcyccntFieldCyccntMask) >> RegisterDwtcyccntFieldCyccntShift)
}

// SetCyccnt Increments one on each processor clock cycle when DWT_CTRL.CYCCNTENA == 1 and DEMCR.TRCENA == 1. On overflow, CYCCNT wraps to zero
func (r *RegisterDwtcyccntType) SetCyccnt(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtcyccntFieldCyccntMask)|(uint32(value)<<RegisterDwtcyccntFieldCyccntShift))
}

// RegisterDwtexccntType Counts the total cycles spent in exception processing
type RegisterDwtexccntType uint32

func (r *RegisterDwtexccntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtexccntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtexccntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtexccntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtexccntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtexccntFieldExccntShift = 0
	RegisterDwtexccntFieldExccntMask  = 0xff
)

// GetExccnt Counts one on each cycle when all of the following are true: - DWT_CTRL.EXCEVTENA == 1 and DEMCR.TRCENA == 1. - No instruction is executed, see DWT_CPICNT. - An exception-entry or exception-exit related operation is in progress. - Either SecureNoninvasiveDebugAllowed() == TRUE, or NS-Req for the operation is set to Non-secure and NoninvasiveDebugAllowed() == TRUE.
func (r *RegisterDwtexccntType) GetExccnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtexccntFieldExccntMask) >> RegisterDwtexccntFieldExccntShift)
}

// SetExccnt Counts one on each cycle when all of the following are true: - DWT_CTRL.EXCEVTENA == 1 and DEMCR.TRCENA == 1. - No instruction is executed, see DWT_CPICNT. - An exception-entry or exception-exit related operation is in progress. - Either SecureNoninvasiveDebugAllowed() == TRUE, or NS-Req for the operation is set to Non-secure and NoninvasiveDebugAllowed() == TRUE.
func (r *RegisterDwtexccntType) SetExccnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtexccntFieldExccntMask)|(uint32(value)<<RegisterDwtexccntFieldExccntShift))
}

// RegisterDwtlsucntType Increments on the additional cycles required to execute all load or store instructions
type RegisterDwtlsucntType uint32

func (r *RegisterDwtlsucntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtlsucntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtlsucntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtlsucntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtlsucntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtlsucntFieldLsucntShift = 0
	RegisterDwtlsucntFieldLsucntMask  = 0xff
)

// GetLsucnt Counts one on each cycle when all of the following are true: - DWT_CTRL.LSUEVTENA == 1 and DEMCR.TRCENA == 1. - No instruction is executed, see DWT_CPICNT. - No exception-entry or exception-exit operation is in progress, see DWT_EXCCNT. - A load-store operation is in progress. - Either SecureNoninvasiveDebugAllowed() == TRUE, or NS-Req for the operation is set to Non-secure and NoninvasiveDebugAllowed() == TRUE.
func (r *RegisterDwtlsucntType) GetLsucnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtlsucntFieldLsucntMask) >> RegisterDwtlsucntFieldLsucntShift)
}

// SetLsucnt Counts one on each cycle when all of the following are true: - DWT_CTRL.LSUEVTENA == 1 and DEMCR.TRCENA == 1. - No instruction is executed, see DWT_CPICNT. - No exception-entry or exception-exit operation is in progress, see DWT_EXCCNT. - A load-store operation is in progress. - Either SecureNoninvasiveDebugAllowed() == TRUE, or NS-Req for the operation is set to Non-secure and NoninvasiveDebugAllowed() == TRUE.
func (r *RegisterDwtlsucntType) SetLsucnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtlsucntFieldLsucntMask)|(uint32(value)<<RegisterDwtlsucntFieldLsucntShift))
}

// RegisterDwtfoldcntType Increments on the additional cycles required to execute all load or store instructions
type RegisterDwtfoldcntType uint32

func (r *RegisterDwtfoldcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtfoldcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtfoldcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtfoldcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtfoldcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtfoldcntFieldFoldcntShift = 0
	RegisterDwtfoldcntFieldFoldcntMask  = 0xff
)

// GetFoldcnt Counts on each cycle when all of the following are true: - DWT_CTRL.FOLDEVTENA == 1 and DEMCR.TRCENA == 1. - At least two instructions are executed, see DWT_CPICNT. - Either SecureNoninvasiveDebugAllowed() == TRUE, or the PE is in Non-secure state and NoninvasiveDebugAllowed() == TRUE. The counter is incremented by the number of instructions executed, minus one
func (r *RegisterDwtfoldcntType) GetFoldcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtfoldcntFieldFoldcntMask) >> RegisterDwtfoldcntFieldFoldcntShift)
}

// SetFoldcnt Counts on each cycle when all of the following are true: - DWT_CTRL.FOLDEVTENA == 1 and DEMCR.TRCENA == 1. - At least two instructions are executed, see DWT_CPICNT. - Either SecureNoninvasiveDebugAllowed() == TRUE, or the PE is in Non-secure state and NoninvasiveDebugAllowed() == TRUE. The counter is incremented by the number of instructions executed, minus one
func (r *RegisterDwtfoldcntType) SetFoldcnt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtfoldcntFieldFoldcntMask)|(uint32(value)<<RegisterDwtfoldcntFieldFoldcntShift))
}

// RegisterDwtcomp0Type Provides a reference value for use by watchpoint comparator 0
type RegisterDwtcomp0Type uint32

func (r *RegisterDwtcomp0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtcomp0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtcomp0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtcomp0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtcomp0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtcomp0FieldDwtcomp0Shift = 0
	RegisterDwtcomp0FieldDwtcomp0Mask  = 0xffffffff
)

func (r *RegisterDwtcomp0Type) GetDwtcomp0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDwtcomp0FieldDwtcomp0Mask) >> RegisterDwtcomp0FieldDwtcomp0Shift)
}

func (r *RegisterDwtcomp0Type) SetDwtcomp0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtcomp0FieldDwtcomp0Mask)|(uint32(value)<<RegisterDwtcomp0FieldDwtcomp0Shift))
}

// RegisterDwtfunction0Type Controls the operation of watchpoint comparator 0
type RegisterDwtfunction0Type uint32

func (r *RegisterDwtfunction0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtfunction0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtfunction0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtfunction0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtfunction0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtfunction0FieldMatchShift = 0
	RegisterDwtfunction0FieldMatchMask  = 0xf
)

// GetMatch Controls the type of match generated by this comparator
func (r *RegisterDwtfunction0Type) GetMatch() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction0FieldMatchMask) >> RegisterDwtfunction0FieldMatchShift)
}

// SetMatch Controls the type of match generated by this comparator
func (r *RegisterDwtfunction0Type) SetMatch(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtfunction0FieldMatchMask)|(uint32(value)<<RegisterDwtfunction0FieldMatchShift))
}

const (
	RegisterDwtfunction0FieldActionShift = 4
	RegisterDwtfunction0FieldActionMask  = 0x30
)

// GetAction Defines the action on a match. This field is ignored and the comparator generates no actions if it is disabled by MATCH
func (r *RegisterDwtfunction0Type) GetAction() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction0FieldActionMask) >> RegisterDwtfunction0FieldActionShift)
}

// SetAction Defines the action on a match. This field is ignored and the comparator generates no actions if it is disabled by MATCH
func (r *RegisterDwtfunction0Type) SetAction(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtfunction0FieldActionMask)|(uint32(value)<<RegisterDwtfunction0FieldActionShift))
}

const (
	RegisterDwtfunction0FieldDatavsizeShift = 10
	RegisterDwtfunction0FieldDatavsizeMask  = 0xc00
)

// GetDatavsize Defines the size of the object being watched for by Data Value and Data Address comparators
func (r *RegisterDwtfunction0Type) GetDatavsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction0FieldDatavsizeMask) >> RegisterDwtfunction0FieldDatavsizeShift)
}

// SetDatavsize Defines the size of the object being watched for by Data Value and Data Address comparators
func (r *RegisterDwtfunction0Type) SetDatavsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtfunction0FieldDatavsizeMask)|(uint32(value)<<RegisterDwtfunction0FieldDatavsizeShift))
}

const (
	RegisterDwtfunction0FieldMatchedShift = 24
	RegisterDwtfunction0FieldMatchedMask  = 0x1000000
)

// GetMatched Set to 1 when the comparator matches
func (r *RegisterDwtfunction0Type) GetMatched() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction0FieldMatchedMask) != 0
}

const (
	RegisterDwtfunction0FieldIdShift = 27
	RegisterDwtfunction0FieldIdMask  = 0xf8000000
)

// GetId Identifies the capabilities for MATCH for comparator *n
func (r *RegisterDwtfunction0Type) GetId() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction0FieldIdMask) >> RegisterDwtfunction0FieldIdShift)
}

// RegisterDwtcomp1Type Provides a reference value for use by watchpoint comparator 1
type RegisterDwtcomp1Type uint32

func (r *RegisterDwtcomp1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtcomp1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtcomp1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtcomp1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtcomp1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtcomp1FieldDwtcomp1Shift = 0
	RegisterDwtcomp1FieldDwtcomp1Mask  = 0xffffffff
)

func (r *RegisterDwtcomp1Type) GetDwtcomp1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDwtcomp1FieldDwtcomp1Mask) >> RegisterDwtcomp1FieldDwtcomp1Shift)
}

func (r *RegisterDwtcomp1Type) SetDwtcomp1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtcomp1FieldDwtcomp1Mask)|(uint32(value)<<RegisterDwtcomp1FieldDwtcomp1Shift))
}

// RegisterDwtfunction1Type Controls the operation of watchpoint comparator 1
type RegisterDwtfunction1Type uint32

func (r *RegisterDwtfunction1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtfunction1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtfunction1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtfunction1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtfunction1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtfunction1FieldMatchShift = 0
	RegisterDwtfunction1FieldMatchMask  = 0xf
)

// GetMatch Controls the type of match generated by this comparator
func (r *RegisterDwtfunction1Type) GetMatch() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction1FieldMatchMask) >> RegisterDwtfunction1FieldMatchShift)
}

// SetMatch Controls the type of match generated by this comparator
func (r *RegisterDwtfunction1Type) SetMatch(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtfunction1FieldMatchMask)|(uint32(value)<<RegisterDwtfunction1FieldMatchShift))
}

const (
	RegisterDwtfunction1FieldActionShift = 4
	RegisterDwtfunction1FieldActionMask  = 0x30
)

// GetAction Defines the action on a match. This field is ignored and the comparator generates no actions if it is disabled by MATCH
func (r *RegisterDwtfunction1Type) GetAction() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction1FieldActionMask) >> RegisterDwtfunction1FieldActionShift)
}

// SetAction Defines the action on a match. This field is ignored and the comparator generates no actions if it is disabled by MATCH
func (r *RegisterDwtfunction1Type) SetAction(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtfunction1FieldActionMask)|(uint32(value)<<RegisterDwtfunction1FieldActionShift))
}

const (
	RegisterDwtfunction1FieldDatavsizeShift = 10
	RegisterDwtfunction1FieldDatavsizeMask  = 0xc00
)

// GetDatavsize Defines the size of the object being watched for by Data Value and Data Address comparators
func (r *RegisterDwtfunction1Type) GetDatavsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction1FieldDatavsizeMask) >> RegisterDwtfunction1FieldDatavsizeShift)
}

// SetDatavsize Defines the size of the object being watched for by Data Value and Data Address comparators
func (r *RegisterDwtfunction1Type) SetDatavsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtfunction1FieldDatavsizeMask)|(uint32(value)<<RegisterDwtfunction1FieldDatavsizeShift))
}

const (
	RegisterDwtfunction1FieldMatchedShift = 24
	RegisterDwtfunction1FieldMatchedMask  = 0x1000000
)

// GetMatched Set to 1 when the comparator matches
func (r *RegisterDwtfunction1Type) GetMatched() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction1FieldMatchedMask) != 0
}

const (
	RegisterDwtfunction1FieldIdShift = 27
	RegisterDwtfunction1FieldIdMask  = 0xf8000000
)

// GetId Identifies the capabilities for MATCH for comparator *n
func (r *RegisterDwtfunction1Type) GetId() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction1FieldIdMask) >> RegisterDwtfunction1FieldIdShift)
}

// RegisterDwtcomp2Type Provides a reference value for use by watchpoint comparator 2
type RegisterDwtcomp2Type uint32

func (r *RegisterDwtcomp2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtcomp2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtcomp2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtcomp2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtcomp2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtcomp2FieldDwtcomp2Shift = 0
	RegisterDwtcomp2FieldDwtcomp2Mask  = 0xffffffff
)

func (r *RegisterDwtcomp2Type) GetDwtcomp2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDwtcomp2FieldDwtcomp2Mask) >> RegisterDwtcomp2FieldDwtcomp2Shift)
}

func (r *RegisterDwtcomp2Type) SetDwtcomp2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtcomp2FieldDwtcomp2Mask)|(uint32(value)<<RegisterDwtcomp2FieldDwtcomp2Shift))
}

// RegisterDwtfunction2Type Controls the operation of watchpoint comparator 2
type RegisterDwtfunction2Type uint32

func (r *RegisterDwtfunction2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtfunction2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtfunction2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtfunction2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtfunction2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtfunction2FieldMatchShift = 0
	RegisterDwtfunction2FieldMatchMask  = 0xf
)

// GetMatch Controls the type of match generated by this comparator
func (r *RegisterDwtfunction2Type) GetMatch() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction2FieldMatchMask) >> RegisterDwtfunction2FieldMatchShift)
}

// SetMatch Controls the type of match generated by this comparator
func (r *RegisterDwtfunction2Type) SetMatch(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtfunction2FieldMatchMask)|(uint32(value)<<RegisterDwtfunction2FieldMatchShift))
}

const (
	RegisterDwtfunction2FieldActionShift = 4
	RegisterDwtfunction2FieldActionMask  = 0x30
)

// GetAction Defines the action on a match. This field is ignored and the comparator generates no actions if it is disabled by MATCH
func (r *RegisterDwtfunction2Type) GetAction() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction2FieldActionMask) >> RegisterDwtfunction2FieldActionShift)
}

// SetAction Defines the action on a match. This field is ignored and the comparator generates no actions if it is disabled by MATCH
func (r *RegisterDwtfunction2Type) SetAction(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtfunction2FieldActionMask)|(uint32(value)<<RegisterDwtfunction2FieldActionShift))
}

const (
	RegisterDwtfunction2FieldDatavsizeShift = 10
	RegisterDwtfunction2FieldDatavsizeMask  = 0xc00
)

// GetDatavsize Defines the size of the object being watched for by Data Value and Data Address comparators
func (r *RegisterDwtfunction2Type) GetDatavsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction2FieldDatavsizeMask) >> RegisterDwtfunction2FieldDatavsizeShift)
}

// SetDatavsize Defines the size of the object being watched for by Data Value and Data Address comparators
func (r *RegisterDwtfunction2Type) SetDatavsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtfunction2FieldDatavsizeMask)|(uint32(value)<<RegisterDwtfunction2FieldDatavsizeShift))
}

const (
	RegisterDwtfunction2FieldMatchedShift = 24
	RegisterDwtfunction2FieldMatchedMask  = 0x1000000
)

// GetMatched Set to 1 when the comparator matches
func (r *RegisterDwtfunction2Type) GetMatched() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction2FieldMatchedMask) != 0
}

const (
	RegisterDwtfunction2FieldIdShift = 27
	RegisterDwtfunction2FieldIdMask  = 0xf8000000
)

// GetId Identifies the capabilities for MATCH for comparator *n
func (r *RegisterDwtfunction2Type) GetId() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction2FieldIdMask) >> RegisterDwtfunction2FieldIdShift)
}

// RegisterDwtcomp3Type Provides a reference value for use by watchpoint comparator 3
type RegisterDwtcomp3Type uint32

func (r *RegisterDwtcomp3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtcomp3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtcomp3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtcomp3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtcomp3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtcomp3FieldDwtcomp3Shift = 0
	RegisterDwtcomp3FieldDwtcomp3Mask  = 0xffffffff
)

func (r *RegisterDwtcomp3Type) GetDwtcomp3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDwtcomp3FieldDwtcomp3Mask) >> RegisterDwtcomp3FieldDwtcomp3Shift)
}

func (r *RegisterDwtcomp3Type) SetDwtcomp3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtcomp3FieldDwtcomp3Mask)|(uint32(value)<<RegisterDwtcomp3FieldDwtcomp3Shift))
}

// RegisterDwtfunction3Type Controls the operation of watchpoint comparator 3
type RegisterDwtfunction3Type uint32

func (r *RegisterDwtfunction3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtfunction3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtfunction3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtfunction3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtfunction3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtfunction3FieldMatchShift = 0
	RegisterDwtfunction3FieldMatchMask  = 0xf
)

// GetMatch Controls the type of match generated by this comparator
func (r *RegisterDwtfunction3Type) GetMatch() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction3FieldMatchMask) >> RegisterDwtfunction3FieldMatchShift)
}

// SetMatch Controls the type of match generated by this comparator
func (r *RegisterDwtfunction3Type) SetMatch(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtfunction3FieldMatchMask)|(uint32(value)<<RegisterDwtfunction3FieldMatchShift))
}

const (
	RegisterDwtfunction3FieldActionShift = 4
	RegisterDwtfunction3FieldActionMask  = 0x30
)

// GetAction Defines the action on a match. This field is ignored and the comparator generates no actions if it is disabled by MATCH
func (r *RegisterDwtfunction3Type) GetAction() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction3FieldActionMask) >> RegisterDwtfunction3FieldActionShift)
}

// SetAction Defines the action on a match. This field is ignored and the comparator generates no actions if it is disabled by MATCH
func (r *RegisterDwtfunction3Type) SetAction(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtfunction3FieldActionMask)|(uint32(value)<<RegisterDwtfunction3FieldActionShift))
}

const (
	RegisterDwtfunction3FieldDatavsizeShift = 10
	RegisterDwtfunction3FieldDatavsizeMask  = 0xc00
)

// GetDatavsize Defines the size of the object being watched for by Data Value and Data Address comparators
func (r *RegisterDwtfunction3Type) GetDatavsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction3FieldDatavsizeMask) >> RegisterDwtfunction3FieldDatavsizeShift)
}

// SetDatavsize Defines the size of the object being watched for by Data Value and Data Address comparators
func (r *RegisterDwtfunction3Type) SetDatavsize(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDwtfunction3FieldDatavsizeMask)|(uint32(value)<<RegisterDwtfunction3FieldDatavsizeShift))
}

const (
	RegisterDwtfunction3FieldMatchedShift = 24
	RegisterDwtfunction3FieldMatchedMask  = 0x1000000
)

// GetMatched Set to 1 when the comparator matches
func (r *RegisterDwtfunction3Type) GetMatched() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction3FieldMatchedMask) != 0
}

const (
	RegisterDwtfunction3FieldIdShift = 27
	RegisterDwtfunction3FieldIdMask  = 0xf8000000
)

// GetId Identifies the capabilities for MATCH for comparator *n
func (r *RegisterDwtfunction3Type) GetId() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtfunction3FieldIdMask) >> RegisterDwtfunction3FieldIdShift)
}

// RegisterDwtdevarchType Provides CoreSight discovery information for the DWT
type RegisterDwtdevarchType uint32

func (r *RegisterDwtdevarchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtdevarchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtdevarchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtdevarchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtdevarchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtdevarchFieldArchpartShift = 0
	RegisterDwtdevarchFieldArchpartMask  = 0xfff
)

// GetArchpart Defines the architecture of the component
func (r *RegisterDwtdevarchType) GetArchpart() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDwtdevarchFieldArchpartMask) >> RegisterDwtdevarchFieldArchpartShift)
}

const (
	RegisterDwtdevarchFieldArchverShift = 12
	RegisterDwtdevarchFieldArchverMask  = 0xf000
)

// GetArchver Defines the architecture version of the component
func (r *RegisterDwtdevarchType) GetArchver() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtdevarchFieldArchverMask) >> RegisterDwtdevarchFieldArchverShift)
}

const (
	RegisterDwtdevarchFieldRevisionShift = 16
	RegisterDwtdevarchFieldRevisionMask  = 0xf0000
)

// GetRevision Defines the architecture revision of the component
func (r *RegisterDwtdevarchType) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtdevarchFieldRevisionMask) >> RegisterDwtdevarchFieldRevisionShift)
}

const (
	RegisterDwtdevarchFieldPresentShift = 20
	RegisterDwtdevarchFieldPresentMask  = 0x100000
)

// GetPresent Defines that the DEVARCH register is present
func (r *RegisterDwtdevarchType) GetPresent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtdevarchFieldPresentMask) != 0
}

const (
	RegisterDwtdevarchFieldArchitectShift = 21
	RegisterDwtdevarchFieldArchitectMask  = 0xffe00000
)

// GetArchitect Defines the architect of the component. Bits [31:28] are the JEP106 continuation code (JEP106 bank ID, minus 1) and bits [27:21] are the JEP106 ID code.
func (r *RegisterDwtdevarchType) GetArchitect() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDwtdevarchFieldArchitectMask) >> RegisterDwtdevarchFieldArchitectShift)
}

// RegisterDwtdevtypeType Provides CoreSight discovery information for the DWT
type RegisterDwtdevtypeType uint32

func (r *RegisterDwtdevtypeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtdevtypeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtdevtypeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtdevtypeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtdevtypeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtdevtypeFieldMajorShift = 0
	RegisterDwtdevtypeFieldMajorMask  = 0xf
)

// GetMajor Component major type
func (r *RegisterDwtdevtypeType) GetMajor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtdevtypeFieldMajorMask) >> RegisterDwtdevtypeFieldMajorShift)
}

const (
	RegisterDwtdevtypeFieldSubShift = 4
	RegisterDwtdevtypeFieldSubMask  = 0xf0
)

// GetSub Component sub-type
func (r *RegisterDwtdevtypeType) GetSub() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtdevtypeFieldSubMask) >> RegisterDwtdevtypeFieldSubShift)
}

// RegisterDwtpidr4Type Provides CoreSight discovery information for the DWT
type RegisterDwtpidr4Type uint32

func (r *RegisterDwtpidr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtpidr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtpidr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtpidr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtpidr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtpidr4FieldDes2Shift = 0
	RegisterDwtpidr4FieldDes2Mask  = 0xf
)

// GetDes2 See CoreSight Architecture Specification
func (r *RegisterDwtpidr4Type) GetDes2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtpidr4FieldDes2Mask) >> RegisterDwtpidr4FieldDes2Shift)
}

const (
	RegisterDwtpidr4FieldSizeShift = 4
	RegisterDwtpidr4FieldSizeMask  = 0xf0
)

// GetSize See CoreSight Architecture Specification
func (r *RegisterDwtpidr4Type) GetSize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtpidr4FieldSizeMask) >> RegisterDwtpidr4FieldSizeShift)
}

// RegisterDwtpidr5Type Provides CoreSight discovery information for the DWT
type RegisterDwtpidr5Type uint32

func (r *RegisterDwtpidr5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtpidr5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtpidr5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtpidr5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtpidr5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDwtpidr6Type Provides CoreSight discovery information for the DWT
type RegisterDwtpidr6Type uint32

func (r *RegisterDwtpidr6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtpidr6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtpidr6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtpidr6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtpidr6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDwtpidr7Type Provides CoreSight discovery information for the DWT
type RegisterDwtpidr7Type uint32

func (r *RegisterDwtpidr7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtpidr7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtpidr7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtpidr7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtpidr7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDwtpidr0Type Provides CoreSight discovery information for the DWT
type RegisterDwtpidr0Type uint32

func (r *RegisterDwtpidr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtpidr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtpidr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtpidr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtpidr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtpidr0FieldPart0Shift = 0
	RegisterDwtpidr0FieldPart0Mask  = 0xff
)

// GetPart0 See CoreSight Architecture Specification
func (r *RegisterDwtpidr0Type) GetPart0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtpidr0FieldPart0Mask) >> RegisterDwtpidr0FieldPart0Shift)
}

// RegisterDwtpidr1Type Provides CoreSight discovery information for the DWT
type RegisterDwtpidr1Type uint32

func (r *RegisterDwtpidr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtpidr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtpidr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtpidr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtpidr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtpidr1FieldPart1Shift = 0
	RegisterDwtpidr1FieldPart1Mask  = 0xf
)

// GetPart1 See CoreSight Architecture Specification
func (r *RegisterDwtpidr1Type) GetPart1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtpidr1FieldPart1Mask) >> RegisterDwtpidr1FieldPart1Shift)
}

const (
	RegisterDwtpidr1FieldDes0Shift = 4
	RegisterDwtpidr1FieldDes0Mask  = 0xf0
)

// GetDes0 See CoreSight Architecture Specification
func (r *RegisterDwtpidr1Type) GetDes0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtpidr1FieldDes0Mask) >> RegisterDwtpidr1FieldDes0Shift)
}

// RegisterDwtpidr2Type Provides CoreSight discovery information for the DWT
type RegisterDwtpidr2Type uint32

func (r *RegisterDwtpidr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtpidr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtpidr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtpidr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtpidr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtpidr2FieldDes1Shift = 0
	RegisterDwtpidr2FieldDes1Mask  = 0x7
)

// GetDes1 See CoreSight Architecture Specification
func (r *RegisterDwtpidr2Type) GetDes1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtpidr2FieldDes1Mask) >> RegisterDwtpidr2FieldDes1Shift)
}

const (
	RegisterDwtpidr2FieldJedecShift = 3
	RegisterDwtpidr2FieldJedecMask  = 0x8
)

// GetJedec See CoreSight Architecture Specification
func (r *RegisterDwtpidr2Type) GetJedec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDwtpidr2FieldJedecMask) != 0
}

const (
	RegisterDwtpidr2FieldRevisionShift = 4
	RegisterDwtpidr2FieldRevisionMask  = 0xf0
)

// GetRevision See CoreSight Architecture Specification
func (r *RegisterDwtpidr2Type) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtpidr2FieldRevisionMask) >> RegisterDwtpidr2FieldRevisionShift)
}

// RegisterDwtpidr3Type Provides CoreSight discovery information for the DWT
type RegisterDwtpidr3Type uint32

func (r *RegisterDwtpidr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtpidr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtpidr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtpidr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtpidr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtpidr3FieldCmodShift = 0
	RegisterDwtpidr3FieldCmodMask  = 0xf
)

// GetCmod See CoreSight Architecture Specification
func (r *RegisterDwtpidr3Type) GetCmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtpidr3FieldCmodMask) >> RegisterDwtpidr3FieldCmodShift)
}

const (
	RegisterDwtpidr3FieldRevandShift = 4
	RegisterDwtpidr3FieldRevandMask  = 0xf0
)

// GetRevand See CoreSight Architecture Specification
func (r *RegisterDwtpidr3Type) GetRevand() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtpidr3FieldRevandMask) >> RegisterDwtpidr3FieldRevandShift)
}

// RegisterDwtcidr0Type Provides CoreSight discovery information for the DWT
type RegisterDwtcidr0Type uint32

func (r *RegisterDwtcidr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtcidr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtcidr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtcidr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtcidr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtcidr0FieldPrmbl0Shift = 0
	RegisterDwtcidr0FieldPrmbl0Mask  = 0xff
)

// GetPrmbl0 See CoreSight Architecture Specification
func (r *RegisterDwtcidr0Type) GetPrmbl0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtcidr0FieldPrmbl0Mask) >> RegisterDwtcidr0FieldPrmbl0Shift)
}

// RegisterDwtcidr1Type Provides CoreSight discovery information for the DWT
type RegisterDwtcidr1Type uint32

func (r *RegisterDwtcidr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtcidr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtcidr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtcidr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtcidr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtcidr1FieldPrmbl1Shift = 0
	RegisterDwtcidr1FieldPrmbl1Mask  = 0xf
)

// GetPrmbl1 See CoreSight Architecture Specification
func (r *RegisterDwtcidr1Type) GetPrmbl1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtcidr1FieldPrmbl1Mask) >> RegisterDwtcidr1FieldPrmbl1Shift)
}

const (
	RegisterDwtcidr1FieldClassShift = 4
	RegisterDwtcidr1FieldClassMask  = 0xf0
)

// GetClass See CoreSight Architecture Specification
func (r *RegisterDwtcidr1Type) GetClass() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtcidr1FieldClassMask) >> RegisterDwtcidr1FieldClassShift)
}

// RegisterDwtcidr2Type Provides CoreSight discovery information for the DWT
type RegisterDwtcidr2Type uint32

func (r *RegisterDwtcidr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtcidr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtcidr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtcidr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtcidr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtcidr2FieldPrmbl2Shift = 0
	RegisterDwtcidr2FieldPrmbl2Mask  = 0xff
)

// GetPrmbl2 See CoreSight Architecture Specification
func (r *RegisterDwtcidr2Type) GetPrmbl2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtcidr2FieldPrmbl2Mask) >> RegisterDwtcidr2FieldPrmbl2Shift)
}

// RegisterDwtcidr3Type Provides CoreSight discovery information for the DWT
type RegisterDwtcidr3Type uint32

func (r *RegisterDwtcidr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDwtcidr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDwtcidr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDwtcidr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDwtcidr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDwtcidr3FieldPrmbl3Shift = 0
	RegisterDwtcidr3FieldPrmbl3Mask  = 0xff
)

// GetPrmbl3 See CoreSight Architecture Specification
func (r *RegisterDwtcidr3Type) GetPrmbl3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDwtcidr3FieldPrmbl3Mask) >> RegisterDwtcidr3FieldPrmbl3Shift)
}

// RegisterFpctrlType Provides FPB implementation information, and the global enable for the FPB unit
type RegisterFpctrlType uint32

func (r *RegisterFpctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpctrlFieldEnableShift = 0
	RegisterFpctrlFieldEnableMask  = 0x1
)

// GetEnable Enables the FPB
func (r *RegisterFpctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpctrlFieldEnableMask) != 0
}

// SetEnable Enables the FPB
func (r *RegisterFpctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpctrlFieldEnableMask)
	}
}

const (
	RegisterFpctrlFieldKeyShift = 1
	RegisterFpctrlFieldKeyMask  = 0x2
)

// GetKey Writes to the FP_CTRL are ignored unless KEY is concurrently written to one
func (r *RegisterFpctrlType) GetKey() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpctrlFieldKeyMask) != 0
}

// SetKey Writes to the FP_CTRL are ignored unless KEY is concurrently written to one
func (r *RegisterFpctrlType) SetKey(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpctrlFieldKeyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpctrlFieldKeyMask)
	}
}

const (
	RegisterFpctrlFieldNumcode74Shift = 4
	RegisterFpctrlFieldNumcode74Mask  = 0xf0
)

// GetNumcode74 Indicates the number of implemented instruction address comparators. Zero indicates no Instruction Address comparators are implemented. The Instruction Address comparators are numbered from 0 to NUM_CODE - 1
func (r *RegisterFpctrlType) GetNumcode74() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFpctrlFieldNumcode74Mask) >> RegisterFpctrlFieldNumcode74Shift)
}

const (
	RegisterFpctrlFieldNumlitShift = 8
	RegisterFpctrlFieldNumlitMask  = 0xf00
)

// GetNumlit Indicates the number of implemented literal address comparators. The Literal Address comparators are numbered from NUM_CODE to NUM_CODE + NUM_LIT - 1
func (r *RegisterFpctrlType) GetNumlit() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFpctrlFieldNumlitMask) >> RegisterFpctrlFieldNumlitShift)
}

const (
	RegisterFpctrlFieldNumcode1412Shift = 12
	RegisterFpctrlFieldNumcode1412Mask  = 0x7000
)

// GetNumcode1412 Indicates the number of implemented instruction address comparators. Zero indicates no Instruction Address comparators are implemented. The Instruction Address comparators are numbered from 0 to NUM_CODE - 1
func (r *RegisterFpctrlType) GetNumcode1412() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFpctrlFieldNumcode1412Mask) >> RegisterFpctrlFieldNumcode1412Shift)
}

const (
	RegisterFpctrlFieldRevShift = 28
	RegisterFpctrlFieldRevMask  = 0xf0000000
)

// GetRev Flash Patch and Breakpoint Unit architecture revision
func (r *RegisterFpctrlType) GetRev() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFpctrlFieldRevMask) >> RegisterFpctrlFieldRevShift)
}

// RegisterFpremapType Indicates whether the implementation supports Flash Patch remap and, if it does, holds the target address for remap
type RegisterFpremapType uint32

func (r *RegisterFpremapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpremapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpremapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpremapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpremapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpremapFieldRemapShift = 5
	RegisterFpremapFieldRemapMask  = 0x1fffffe0
)

// GetRemap Holds the bits[28:5] of the Flash Patch remap address
func (r *RegisterFpremapType) GetRemap() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFpremapFieldRemapMask) >> RegisterFpremapFieldRemapShift)
}

const (
	RegisterFpremapFieldRmpsptShift = 29
	RegisterFpremapFieldRmpsptMask  = 0x20000000
)

// GetRmpspt Indicates whether the FPB unit supports the Flash Patch remap function
func (r *RegisterFpremapType) GetRmpspt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpremapFieldRmpsptMask) != 0
}

// RegisterFpcomp0Type Holds an address for comparison. The effect of the match depends on the configuration of the FPB and whether the comparator is an instruction address comparator or a literal address comparator
type RegisterFpcomp0Type uint32

func (r *RegisterFpcomp0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpcomp0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpcomp0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpcomp0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpcomp0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpcomp0FieldBeShift = 0
	RegisterFpcomp0FieldBeMask  = 0x1
)

// GetBe Selects between flashpatch and breakpoint functionality
func (r *RegisterFpcomp0Type) GetBe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpcomp0FieldBeMask) != 0
}

// SetBe Selects between flashpatch and breakpoint functionality
func (r *RegisterFpcomp0Type) SetBe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpcomp0FieldBeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpcomp0FieldBeMask)
	}
}

// RegisterFpcomp1Type Holds an address for comparison. The effect of the match depends on the configuration of the FPB and whether the comparator is an instruction address comparator or a literal address comparator
type RegisterFpcomp1Type uint32

func (r *RegisterFpcomp1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpcomp1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpcomp1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpcomp1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpcomp1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpcomp1FieldBeShift = 0
	RegisterFpcomp1FieldBeMask  = 0x1
)

// GetBe Selects between flashpatch and breakpoint functionality
func (r *RegisterFpcomp1Type) GetBe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpcomp1FieldBeMask) != 0
}

// SetBe Selects between flashpatch and breakpoint functionality
func (r *RegisterFpcomp1Type) SetBe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpcomp1FieldBeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpcomp1FieldBeMask)
	}
}

// RegisterFpcomp2Type Holds an address for comparison. The effect of the match depends on the configuration of the FPB and whether the comparator is an instruction address comparator or a literal address comparator
type RegisterFpcomp2Type uint32

func (r *RegisterFpcomp2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpcomp2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpcomp2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpcomp2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpcomp2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpcomp2FieldBeShift = 0
	RegisterFpcomp2FieldBeMask  = 0x1
)

// GetBe Selects between flashpatch and breakpoint functionality
func (r *RegisterFpcomp2Type) GetBe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpcomp2FieldBeMask) != 0
}

// SetBe Selects between flashpatch and breakpoint functionality
func (r *RegisterFpcomp2Type) SetBe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpcomp2FieldBeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpcomp2FieldBeMask)
	}
}

// RegisterFpcomp3Type Holds an address for comparison. The effect of the match depends on the configuration of the FPB and whether the comparator is an instruction address comparator or a literal address comparator
type RegisterFpcomp3Type uint32

func (r *RegisterFpcomp3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpcomp3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpcomp3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpcomp3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpcomp3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpcomp3FieldBeShift = 0
	RegisterFpcomp3FieldBeMask  = 0x1
)

// GetBe Selects between flashpatch and breakpoint functionality
func (r *RegisterFpcomp3Type) GetBe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpcomp3FieldBeMask) != 0
}

// SetBe Selects between flashpatch and breakpoint functionality
func (r *RegisterFpcomp3Type) SetBe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpcomp3FieldBeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpcomp3FieldBeMask)
	}
}

// RegisterFpcomp4Type Holds an address for comparison. The effect of the match depends on the configuration of the FPB and whether the comparator is an instruction address comparator or a literal address comparator
type RegisterFpcomp4Type uint32

func (r *RegisterFpcomp4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpcomp4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpcomp4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpcomp4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpcomp4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpcomp4FieldBeShift = 0
	RegisterFpcomp4FieldBeMask  = 0x1
)

// GetBe Selects between flashpatch and breakpoint functionality
func (r *RegisterFpcomp4Type) GetBe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpcomp4FieldBeMask) != 0
}

// SetBe Selects between flashpatch and breakpoint functionality
func (r *RegisterFpcomp4Type) SetBe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpcomp4FieldBeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpcomp4FieldBeMask)
	}
}

// RegisterFpcomp5Type Holds an address for comparison. The effect of the match depends on the configuration of the FPB and whether the comparator is an instruction address comparator or a literal address comparator
type RegisterFpcomp5Type uint32

func (r *RegisterFpcomp5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpcomp5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpcomp5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpcomp5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpcomp5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpcomp5FieldBeShift = 0
	RegisterFpcomp5FieldBeMask  = 0x1
)

// GetBe Selects between flashpatch and breakpoint functionality
func (r *RegisterFpcomp5Type) GetBe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpcomp5FieldBeMask) != 0
}

// SetBe Selects between flashpatch and breakpoint functionality
func (r *RegisterFpcomp5Type) SetBe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpcomp5FieldBeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpcomp5FieldBeMask)
	}
}

// RegisterFpcomp6Type Holds an address for comparison. The effect of the match depends on the configuration of the FPB and whether the comparator is an instruction address comparator or a literal address comparator
type RegisterFpcomp6Type uint32

func (r *RegisterFpcomp6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpcomp6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpcomp6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpcomp6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpcomp6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpcomp6FieldBeShift = 0
	RegisterFpcomp6FieldBeMask  = 0x1
)

// GetBe Selects between flashpatch and breakpoint functionality
func (r *RegisterFpcomp6Type) GetBe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpcomp6FieldBeMask) != 0
}

// SetBe Selects between flashpatch and breakpoint functionality
func (r *RegisterFpcomp6Type) SetBe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpcomp6FieldBeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpcomp6FieldBeMask)
	}
}

// RegisterFpcomp7Type Holds an address for comparison. The effect of the match depends on the configuration of the FPB and whether the comparator is an instruction address comparator or a literal address comparator
type RegisterFpcomp7Type uint32

func (r *RegisterFpcomp7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpcomp7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpcomp7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpcomp7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpcomp7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpcomp7FieldBeShift = 0
	RegisterFpcomp7FieldBeMask  = 0x1
)

// GetBe Selects between flashpatch and breakpoint functionality
func (r *RegisterFpcomp7Type) GetBe() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpcomp7FieldBeMask) != 0
}

// SetBe Selects between flashpatch and breakpoint functionality
func (r *RegisterFpcomp7Type) SetBe(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpcomp7FieldBeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpcomp7FieldBeMask)
	}
}

// RegisterFpdevarchType Provides CoreSight discovery information for the FPB
type RegisterFpdevarchType uint32

func (r *RegisterFpdevarchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpdevarchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpdevarchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpdevarchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpdevarchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpdevarchFieldArchpartShift = 0
	RegisterFpdevarchFieldArchpartMask  = 0xfff
)

// GetArchpart Defines the architecture of the component
func (r *RegisterFpdevarchType) GetArchpart() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFpdevarchFieldArchpartMask) >> RegisterFpdevarchFieldArchpartShift)
}

const (
	RegisterFpdevarchFieldArchverShift = 12
	RegisterFpdevarchFieldArchverMask  = 0xf000
)

// GetArchver Defines the architecture version of the component
func (r *RegisterFpdevarchType) GetArchver() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFpdevarchFieldArchverMask) >> RegisterFpdevarchFieldArchverShift)
}

const (
	RegisterFpdevarchFieldRevisionShift = 16
	RegisterFpdevarchFieldRevisionMask  = 0xf0000
)

// GetRevision Defines the architecture revision of the component
func (r *RegisterFpdevarchType) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFpdevarchFieldRevisionMask) >> RegisterFpdevarchFieldRevisionShift)
}

const (
	RegisterFpdevarchFieldPresentShift = 20
	RegisterFpdevarchFieldPresentMask  = 0x100000
)

// GetPresent Defines that the DEVARCH register is present
func (r *RegisterFpdevarchType) GetPresent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpdevarchFieldPresentMask) != 0
}

const (
	RegisterFpdevarchFieldArchitectShift = 21
	RegisterFpdevarchFieldArchitectMask  = 0xffe00000
)

// GetArchitect Defines the architect of the component. Bits [31:28] are the JEP106 continuation code (JEP106 bank ID, minus 1) and bits [27:21] are the JEP106 ID code.
func (r *RegisterFpdevarchType) GetArchitect() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterFpdevarchFieldArchitectMask) >> RegisterFpdevarchFieldArchitectShift)
}

// RegisterFpdevtypeType Provides CoreSight discovery information for the FPB
type RegisterFpdevtypeType uint32

func (r *RegisterFpdevtypeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpdevtypeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpdevtypeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpdevtypeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpdevtypeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpdevtypeFieldMajorShift = 0
	RegisterFpdevtypeFieldMajorMask  = 0xf
)

// GetMajor Component major type
func (r *RegisterFpdevtypeType) GetMajor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFpdevtypeFieldMajorMask) >> RegisterFpdevtypeFieldMajorShift)
}

const (
	RegisterFpdevtypeFieldSubShift = 4
	RegisterFpdevtypeFieldSubMask  = 0xf0
)

// GetSub Component sub-type
func (r *RegisterFpdevtypeType) GetSub() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFpdevtypeFieldSubMask) >> RegisterFpdevtypeFieldSubShift)
}

// RegisterFppidr4Type Provides CoreSight discovery information for the FP
type RegisterFppidr4Type uint32

func (r *RegisterFppidr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFppidr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFppidr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFppidr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFppidr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFppidr4FieldDes2Shift = 0
	RegisterFppidr4FieldDes2Mask  = 0xf
)

// GetDes2 See CoreSight Architecture Specification
func (r *RegisterFppidr4Type) GetDes2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFppidr4FieldDes2Mask) >> RegisterFppidr4FieldDes2Shift)
}

const (
	RegisterFppidr4FieldSizeShift = 4
	RegisterFppidr4FieldSizeMask  = 0xf0
)

// GetSize See CoreSight Architecture Specification
func (r *RegisterFppidr4Type) GetSize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFppidr4FieldSizeMask) >> RegisterFppidr4FieldSizeShift)
}

// RegisterFppidr5Type Provides CoreSight discovery information for the FP
type RegisterFppidr5Type uint32

func (r *RegisterFppidr5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFppidr5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFppidr5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFppidr5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFppidr5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterFppidr6Type Provides CoreSight discovery information for the FP
type RegisterFppidr6Type uint32

func (r *RegisterFppidr6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFppidr6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFppidr6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFppidr6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFppidr6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterFppidr7Type Provides CoreSight discovery information for the FP
type RegisterFppidr7Type uint32

func (r *RegisterFppidr7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFppidr7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFppidr7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFppidr7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFppidr7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterFppidr0Type Provides CoreSight discovery information for the FP
type RegisterFppidr0Type uint32

func (r *RegisterFppidr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFppidr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFppidr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFppidr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFppidr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFppidr0FieldPart0Shift = 0
	RegisterFppidr0FieldPart0Mask  = 0xff
)

// GetPart0 See CoreSight Architecture Specification
func (r *RegisterFppidr0Type) GetPart0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFppidr0FieldPart0Mask) >> RegisterFppidr0FieldPart0Shift)
}

// RegisterFppidr1Type Provides CoreSight discovery information for the FP
type RegisterFppidr1Type uint32

func (r *RegisterFppidr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFppidr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFppidr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFppidr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFppidr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFppidr1FieldPart1Shift = 0
	RegisterFppidr1FieldPart1Mask  = 0xf
)

// GetPart1 See CoreSight Architecture Specification
func (r *RegisterFppidr1Type) GetPart1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFppidr1FieldPart1Mask) >> RegisterFppidr1FieldPart1Shift)
}

const (
	RegisterFppidr1FieldDes0Shift = 4
	RegisterFppidr1FieldDes0Mask  = 0xf0
)

// GetDes0 See CoreSight Architecture Specification
func (r *RegisterFppidr1Type) GetDes0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFppidr1FieldDes0Mask) >> RegisterFppidr1FieldDes0Shift)
}

// RegisterFppidr2Type Provides CoreSight discovery information for the FP
type RegisterFppidr2Type uint32

func (r *RegisterFppidr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFppidr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFppidr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFppidr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFppidr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFppidr2FieldDes1Shift = 0
	RegisterFppidr2FieldDes1Mask  = 0x7
)

// GetDes1 See CoreSight Architecture Specification
func (r *RegisterFppidr2Type) GetDes1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFppidr2FieldDes1Mask) >> RegisterFppidr2FieldDes1Shift)
}

const (
	RegisterFppidr2FieldJedecShift = 3
	RegisterFppidr2FieldJedecMask  = 0x8
)

// GetJedec See CoreSight Architecture Specification
func (r *RegisterFppidr2Type) GetJedec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFppidr2FieldJedecMask) != 0
}

const (
	RegisterFppidr2FieldRevisionShift = 4
	RegisterFppidr2FieldRevisionMask  = 0xf0
)

// GetRevision See CoreSight Architecture Specification
func (r *RegisterFppidr2Type) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFppidr2FieldRevisionMask) >> RegisterFppidr2FieldRevisionShift)
}

// RegisterFppidr3Type Provides CoreSight discovery information for the FP
type RegisterFppidr3Type uint32

func (r *RegisterFppidr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFppidr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFppidr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFppidr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFppidr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFppidr3FieldCmodShift = 0
	RegisterFppidr3FieldCmodMask  = 0xf
)

// GetCmod See CoreSight Architecture Specification
func (r *RegisterFppidr3Type) GetCmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFppidr3FieldCmodMask) >> RegisterFppidr3FieldCmodShift)
}

const (
	RegisterFppidr3FieldRevandShift = 4
	RegisterFppidr3FieldRevandMask  = 0xf0
)

// GetRevand See CoreSight Architecture Specification
func (r *RegisterFppidr3Type) GetRevand() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFppidr3FieldRevandMask) >> RegisterFppidr3FieldRevandShift)
}

// RegisterFpcidr0Type Provides CoreSight discovery information for the FP
type RegisterFpcidr0Type uint32

func (r *RegisterFpcidr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpcidr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpcidr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpcidr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpcidr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpcidr0FieldPrmbl0Shift = 0
	RegisterFpcidr0FieldPrmbl0Mask  = 0xff
)

// GetPrmbl0 See CoreSight Architecture Specification
func (r *RegisterFpcidr0Type) GetPrmbl0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFpcidr0FieldPrmbl0Mask) >> RegisterFpcidr0FieldPrmbl0Shift)
}

// RegisterFpcidr1Type Provides CoreSight discovery information for the FP
type RegisterFpcidr1Type uint32

func (r *RegisterFpcidr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpcidr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpcidr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpcidr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpcidr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpcidr1FieldPrmbl1Shift = 0
	RegisterFpcidr1FieldPrmbl1Mask  = 0xf
)

// GetPrmbl1 See CoreSight Architecture Specification
func (r *RegisterFpcidr1Type) GetPrmbl1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFpcidr1FieldPrmbl1Mask) >> RegisterFpcidr1FieldPrmbl1Shift)
}

const (
	RegisterFpcidr1FieldClassShift = 4
	RegisterFpcidr1FieldClassMask  = 0xf0
)

// GetClass See CoreSight Architecture Specification
func (r *RegisterFpcidr1Type) GetClass() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFpcidr1FieldClassMask) >> RegisterFpcidr1FieldClassShift)
}

// RegisterFpcidr2Type Provides CoreSight discovery information for the FP
type RegisterFpcidr2Type uint32

func (r *RegisterFpcidr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpcidr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpcidr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpcidr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpcidr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpcidr2FieldPrmbl2Shift = 0
	RegisterFpcidr2FieldPrmbl2Mask  = 0xff
)

// GetPrmbl2 See CoreSight Architecture Specification
func (r *RegisterFpcidr2Type) GetPrmbl2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFpcidr2FieldPrmbl2Mask) >> RegisterFpcidr2FieldPrmbl2Shift)
}

// RegisterFpcidr3Type Provides CoreSight discovery information for the FP
type RegisterFpcidr3Type uint32

func (r *RegisterFpcidr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpcidr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpcidr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpcidr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpcidr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpcidr3FieldPrmbl3Shift = 0
	RegisterFpcidr3FieldPrmbl3Mask  = 0xff
)

// GetPrmbl3 See CoreSight Architecture Specification
func (r *RegisterFpcidr3Type) GetPrmbl3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFpcidr3FieldPrmbl3Mask) >> RegisterFpcidr3FieldPrmbl3Shift)
}

// RegisterIctrType Provides information about the interrupt controller
type RegisterIctrType uint32

func (r *RegisterIctrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIctrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIctrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIctrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIctrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIctrFieldIntlinesnumShift = 0
	RegisterIctrFieldIntlinesnumMask  = 0xf
)

// GetIntlinesnum Indicates the number of the highest implemented register in each of the NVIC control register sets, or in the case of NVIC_IPR*n, 4×INTLINESNUM
func (r *RegisterIctrType) GetIntlinesnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIctrFieldIntlinesnumMask) >> RegisterIctrFieldIntlinesnumShift)
}

// RegisterActlrType Provides IMPLEMENTATION DEFINED configuration and control options
type RegisterActlrType uint32

func (r *RegisterActlrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterActlrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterActlrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterActlrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterActlrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterActlrFieldDismcycintShift = 0
	RegisterActlrFieldDismcycintMask  = 0x1
)

// GetDismcycint Disable dual-issue.
func (r *RegisterActlrType) GetDismcycint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterActlrFieldDismcycintMask) != 0
}

// SetDismcycint Disable dual-issue.
func (r *RegisterActlrType) SetDismcycint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterActlrFieldDismcycintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterActlrFieldDismcycintMask)
	}
}

const (
	RegisterActlrFieldDisfoldShift = 2
	RegisterActlrFieldDisfoldMask  = 0x4
)

// GetDisfold Disable dual-issue.
func (r *RegisterActlrType) GetDisfold() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterActlrFieldDisfoldMask) != 0
}

// SetDisfold Disable dual-issue.
func (r *RegisterActlrType) SetDisfold(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterActlrFieldDisfoldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterActlrFieldDisfoldMask)
	}
}

const (
	RegisterActlrFieldDisoofpShift = 9
	RegisterActlrFieldDisoofpMask  = 0x200
)

// GetDisoofp Disable out-of-order FP instruction completion
func (r *RegisterActlrType) GetDisoofp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterActlrFieldDisoofpMask) != 0
}

// SetDisoofp Disable out-of-order FP instruction completion
func (r *RegisterActlrType) SetDisoofp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterActlrFieldDisoofpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterActlrFieldDisoofpMask)
	}
}

const (
	RegisterActlrFieldFpexcodisShift = 10
	RegisterActlrFieldFpexcodisMask  = 0x400
)

// GetFpexcodis Disable FPU exception outputs
func (r *RegisterActlrType) GetFpexcodis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterActlrFieldFpexcodisMask) != 0
}

// SetFpexcodis Disable FPU exception outputs
func (r *RegisterActlrType) SetFpexcodis(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterActlrFieldFpexcodisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterActlrFieldFpexcodisMask)
	}
}

const (
	RegisterActlrFieldDisitmatbflushShift = 12
	RegisterActlrFieldDisitmatbflushMask  = 0x1000
)

// GetDisitmatbflush Disable ATB Flush
func (r *RegisterActlrType) GetDisitmatbflush() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterActlrFieldDisitmatbflushMask) != 0
}

// SetDisitmatbflush Disable ATB Flush
func (r *RegisterActlrType) SetDisitmatbflush(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterActlrFieldDisitmatbflushMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterActlrFieldDisitmatbflushMask)
	}
}

const (
	RegisterActlrFieldExtexclallShift = 29
	RegisterActlrFieldExtexclallMask  = 0x20000000
)

// GetExtexclall External Exclusives Allowed with no MPU
func (r *RegisterActlrType) GetExtexclall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterActlrFieldExtexclallMask) != 0
}

// SetExtexclall External Exclusives Allowed with no MPU
func (r *RegisterActlrType) SetExtexclall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterActlrFieldExtexclallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterActlrFieldExtexclallMask)
	}
}

// RegisterSystcsrType Use the SysTick Control and Status Register to enable the SysTick features.
type RegisterSystcsrType uint32

func (r *RegisterSystcsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSystcsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSystcsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSystcsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSystcsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSystcsrFieldEnableShift = 0
	RegisterSystcsrFieldEnableMask  = 0x1
)

// GetEnable Enable SysTick counter: 0 = Counter disabled. 1 = Counter enabled.
//
// Reading the register clears Countflag.
func (r *RegisterSystcsrType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSystcsrFieldEnableMask) != 0
}

// SetEnable Enable SysTick counter: 0 = Counter disabled. 1 = Counter enabled.
//
// Reading the register clears Countflag.
func (r *RegisterSystcsrType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSystcsrFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSystcsrFieldEnableMask)
	}
}

const (
	RegisterSystcsrFieldTickintShift = 1
	RegisterSystcsrFieldTickintMask  = 0x2
)

// GetTickint Enables SysTick exception request: 0 = Counting down to zero does not assert the SysTick exception request. 1 = Counting down to zero to asserts the SysTick exception request.
//
// Reading the register clears Countflag.
func (r *RegisterSystcsrType) GetTickint() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSystcsrFieldTickintMask) != 0
}

// SetTickint Enables SysTick exception request: 0 = Counting down to zero does not assert the SysTick exception request. 1 = Counting down to zero to asserts the SysTick exception request.
//
// Reading the register clears Countflag.
func (r *RegisterSystcsrType) SetTickint(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSystcsrFieldTickintMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSystcsrFieldTickintMask)
	}
}

const (
	RegisterSystcsrFieldClksourceShift = 2
	RegisterSystcsrFieldClksourceMask  = 0x4
)

// GetClksource SysTick clock source. Always reads as one if SYST_CALIB reports NOREF. Selects the SysTick timer clock source: 0 = External reference clock. 1 = Processor clock.
//
// Reading the register clears Countflag.
func (r *RegisterSystcsrType) GetClksource() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSystcsrFieldClksourceMask) != 0
}

// SetClksource SysTick clock source. Always reads as one if SYST_CALIB reports NOREF. Selects the SysTick timer clock source: 0 = External reference clock. 1 = Processor clock.
//
// Reading the register clears Countflag.
func (r *RegisterSystcsrType) SetClksource(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSystcsrFieldClksourceMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSystcsrFieldClksourceMask)
	}
}

const (
	RegisterSystcsrFieldCountflagShift = 16
	RegisterSystcsrFieldCountflagMask  = 0x10000
)

// GetCountflag Returns 1 if timer counted to 0 since last time this was read. Clears on read by application or debugger.
//
// Reading the register clears Countflag.
func (r *RegisterSystcsrType) GetCountflag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSystcsrFieldCountflagMask) != 0
}

// RegisterSystrvrType Use the SysTick Reload Value Register to specify the start value to load into the current value register when the counter reaches 0. It can be any value between 0 and 0x00FFFFFF. A start value of 0 is possible, but has no effect because the SysTick interrupt and COUNTFLAG are activated when counting from 1 to 0. The reset value of this register is UNKNOWN. To generate a multi-shot timer with a period of N processor clock cycles, use a RELOAD value of N-1. For example, if the SysTick interrupt is required every 100 clock pulses, set RELOAD to 99.
type RegisterSystrvrType uint32

func (r *RegisterSystrvrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSystrvrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSystrvrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSystrvrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSystrvrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSystrvrFieldReloadShift = 0
	RegisterSystrvrFieldReloadMask  = 0xffffff
)

// GetReload Value to load into the SysTick Current Value Register when the counter reaches 0.
func (r *RegisterSystrvrType) GetReload() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSystrvrFieldReloadMask) >> RegisterSystrvrFieldReloadShift)
}

// SetReload Value to load into the SysTick Current Value Register when the counter reaches 0.
func (r *RegisterSystrvrType) SetReload(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSystrvrFieldReloadMask)|(uint32(value)<<RegisterSystrvrFieldReloadShift))
}

// RegisterSystcvrType Use the SysTick Current Value Register to find the current value in the register. The reset value of this register is UNKNOWN.
type RegisterSystcvrType uint32

func (r *RegisterSystcvrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSystcvrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSystcvrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSystcvrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSystcvrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSystcvrFieldCurrentShift = 0
	RegisterSystcvrFieldCurrentMask  = 0xffffff
)

// GetCurrent Reads return the current value of the SysTick counter. This register is write-clear. Writing to it with any value clears the register to 0. Clearing this register also clears the COUNTFLAG bit of the SysTick Control and Status Register.
func (r *RegisterSystcvrType) GetCurrent() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSystcvrFieldCurrentMask) >> RegisterSystcvrFieldCurrentShift)
}

// SetCurrent Reads return the current value of the SysTick counter. This register is write-clear. Writing to it with any value clears the register to 0. Clearing this register also clears the COUNTFLAG bit of the SysTick Control and Status Register.
func (r *RegisterSystcvrType) SetCurrent(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSystcvrFieldCurrentMask)|(uint32(value)<<RegisterSystcvrFieldCurrentShift))
}

// RegisterSystcalibType Use the SysTick Calibration Value Register to enable software to scale to any required speed using divide and multiply.
type RegisterSystcalibType uint32

func (r *RegisterSystcalibType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSystcalibType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSystcalibType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSystcalibType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSystcalibType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSystcalibFieldTenmsShift = 0
	RegisterSystcalibFieldTenmsMask  = 0xffffff
)

// GetTenms An optional Reload value to be used for 10ms (100Hz) timing, subject to system clock skew errors. If the value reads as 0, the calibration value is not known.
func (r *RegisterSystcalibType) GetTenms() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSystcalibFieldTenmsMask) >> RegisterSystcalibFieldTenmsShift)
}

const (
	RegisterSystcalibFieldSkewShift = 30
	RegisterSystcalibFieldSkewMask  = 0x40000000
)

// GetSkew If reads as 1, the calibration value for 10ms is inexact (due to clock frequency).
func (r *RegisterSystcalibType) GetSkew() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSystcalibFieldSkewMask) != 0
}

const (
	RegisterSystcalibFieldNorefShift = 31
	RegisterSystcalibFieldNorefMask  = 0x80000000
)

// GetNoref If reads as 1, the Reference clock is not provided - the CLKSOURCE bit of the SysTick Control and Status register will be forced to 1 and cannot be cleared to 0.
func (r *RegisterSystcalibType) GetNoref() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSystcalibFieldNorefMask) != 0
}

// RegisterNviciser0Type Enables or reads the enabled state of each group of 32 interrupts
type RegisterNviciser0Type uint32

func (r *RegisterNviciser0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNviciser0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterNviciser0Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterNviciser0Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterNviciser0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNviciser0FieldSetenaShift = 0
	RegisterNviciser0FieldSetenaMask  = 0xffffffff
)

// GetSetena For SETENA[m] in NVIC_ISER*n, indicates whether interrupt 32*n + m is enabled
func (r *RegisterNviciser0Type) GetSetena() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNviciser0FieldSetenaMask) >> RegisterNviciser0FieldSetenaShift)
}

// SetSetena For SETENA[m] in NVIC_ISER*n, indicates whether interrupt 32*n + m is enabled
//
// SetSetena sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterNviciser0Type) SetSetena(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterNviciser0FieldSetenaShift) & RegisterNviciser0FieldSetenaMask))
}

// RegisterNviciser1Type Enables or reads the enabled state of each group of 32 interrupts
type RegisterNviciser1Type uint32

func (r *RegisterNviciser1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNviciser1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterNviciser1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterNviciser1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterNviciser1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNviciser1FieldSetenaShift = 0
	RegisterNviciser1FieldSetenaMask  = 0xffffffff
)

// GetSetena For SETENA[m] in NVIC_ISER*n, indicates whether interrupt 32*n + m is enabled
func (r *RegisterNviciser1Type) GetSetena() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNviciser1FieldSetenaMask) >> RegisterNviciser1FieldSetenaShift)
}

// SetSetena For SETENA[m] in NVIC_ISER*n, indicates whether interrupt 32*n + m is enabled
//
// SetSetena sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterNviciser1Type) SetSetena(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterNviciser1FieldSetenaShift) & RegisterNviciser1FieldSetenaMask))
}

// RegisterNvicicer0Type Clears or reads the enabled state of each group of 32 interrupts
type RegisterNvicicer0Type uint32

func (r *RegisterNvicicer0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicicer0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterNvicicer0Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterNvicicer0Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterNvicicer0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicicer0FieldClrenaShift = 0
	RegisterNvicicer0FieldClrenaMask  = 0xffffffff
)

// GetClrena For CLRENA[m] in NVIC_ICER*n, indicates whether interrupt 32*n + m is enabled
func (r *RegisterNvicicer0Type) GetClrena() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNvicicer0FieldClrenaMask) >> RegisterNvicicer0FieldClrenaShift)
}

// ClearClrena For CLRENA[m] in NVIC_ICER*n, indicates whether interrupt 32*n + m is enabled
//
// ClearClrena clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterNvicicer0Type) ClearClrena(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterNvicicer0FieldClrenaShift) & RegisterNvicicer0FieldClrenaMask))
}

// RegisterNvicicer1Type Clears or reads the enabled state of each group of 32 interrupts
type RegisterNvicicer1Type uint32

func (r *RegisterNvicicer1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicicer1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterNvicicer1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterNvicicer1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterNvicicer1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicicer1FieldClrenaShift = 0
	RegisterNvicicer1FieldClrenaMask  = 0xffffffff
)

// GetClrena For CLRENA[m] in NVIC_ICER*n, indicates whether interrupt 32*n + m is enabled
func (r *RegisterNvicicer1Type) GetClrena() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNvicicer1FieldClrenaMask) >> RegisterNvicicer1FieldClrenaShift)
}

// ClearClrena For CLRENA[m] in NVIC_ICER*n, indicates whether interrupt 32*n + m is enabled
//
// ClearClrena clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterNvicicer1Type) ClearClrena(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterNvicicer1FieldClrenaShift) & RegisterNvicicer1FieldClrenaMask))
}

// RegisterNvicispr0Type Enables or reads the pending state of each group of 32 interrupts
type RegisterNvicispr0Type uint32

func (r *RegisterNvicispr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicispr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterNvicispr0Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterNvicispr0Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterNvicispr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicispr0FieldSetpendShift = 0
	RegisterNvicispr0FieldSetpendMask  = 0xffffffff
)

// GetSetpend For SETPEND[m] in NVIC_ISPR*n, indicates whether interrupt 32*n + m is pending
func (r *RegisterNvicispr0Type) GetSetpend() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNvicispr0FieldSetpendMask) >> RegisterNvicispr0FieldSetpendShift)
}

// SetSetpend For SETPEND[m] in NVIC_ISPR*n, indicates whether interrupt 32*n + m is pending
//
// SetSetpend sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterNvicispr0Type) SetSetpend(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterNvicispr0FieldSetpendShift) & RegisterNvicispr0FieldSetpendMask))
}

// RegisterNvicispr1Type Enables or reads the pending state of each group of 32 interrupts
type RegisterNvicispr1Type uint32

func (r *RegisterNvicispr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicispr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterNvicispr1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterNvicispr1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterNvicispr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicispr1FieldSetpendShift = 0
	RegisterNvicispr1FieldSetpendMask  = 0xffffffff
)

// GetSetpend For SETPEND[m] in NVIC_ISPR*n, indicates whether interrupt 32*n + m is pending
func (r *RegisterNvicispr1Type) GetSetpend() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNvicispr1FieldSetpendMask) >> RegisterNvicispr1FieldSetpendShift)
}

// SetSetpend For SETPEND[m] in NVIC_ISPR*n, indicates whether interrupt 32*n + m is pending
//
// SetSetpend sets the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterNvicispr1Type) SetSetpend(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterNvicispr1FieldSetpendShift) & RegisterNvicispr1FieldSetpendMask))
}

// RegisterNvicicpr0Type Clears or reads the pending state of each group of 32 interrupts
type RegisterNvicicpr0Type uint32

func (r *RegisterNvicicpr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicicpr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterNvicicpr0Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterNvicicpr0Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterNvicicpr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicicpr0FieldClrpendShift = 0
	RegisterNvicicpr0FieldClrpendMask  = 0xffffffff
)

// GetClrpend For CLRPEND[m] in NVIC_ICPR*n, indicates whether interrupt 32*n + m is pending
func (r *RegisterNvicicpr0Type) GetClrpend() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNvicicpr0FieldClrpendMask) >> RegisterNvicicpr0FieldClrpendShift)
}

// ClearClrpend For CLRPEND[m] in NVIC_ICPR*n, indicates whether interrupt 32*n + m is pending
//
// ClearClrpend clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterNvicicpr0Type) ClearClrpend(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterNvicicpr0FieldClrpendShift) & RegisterNvicicpr0FieldClrpendMask))
}

// RegisterNvicicpr1Type Clears or reads the pending state of each group of 32 interrupts
type RegisterNvicicpr1Type uint32

func (r *RegisterNvicicpr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicicpr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterNvicicpr1Type) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterNvicicpr1Type) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterNvicicpr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicicpr1FieldClrpendShift = 0
	RegisterNvicicpr1FieldClrpendMask  = 0xffffffff
)

// GetClrpend For CLRPEND[m] in NVIC_ICPR*n, indicates whether interrupt 32*n + m is pending
func (r *RegisterNvicicpr1Type) GetClrpend() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNvicicpr1FieldClrpendMask) >> RegisterNvicicpr1FieldClrpendShift)
}

// ClearClrpend For CLRPEND[m] in NVIC_ICPR*n, indicates whether interrupt 32*n + m is pending
//
// ClearClrpend clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterNvicicpr1Type) ClearClrpend(bits uint32) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterNvicicpr1FieldClrpendShift) & RegisterNvicicpr1FieldClrpendMask))
}

// RegisterNviciabr0Type For each group of 32 interrupts, shows the active state of each interrupt
type RegisterNviciabr0Type uint32

func (r *RegisterNviciabr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNviciabr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNviciabr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNviciabr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNviciabr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNviciabr0FieldActiveShift = 0
	RegisterNviciabr0FieldActiveMask  = 0xffffffff
)

// GetActive For ACTIVE[m] in NVIC_IABR*n, indicates the active state for interrupt 32*n+m
func (r *RegisterNviciabr0Type) GetActive() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNviciabr0FieldActiveMask) >> RegisterNviciabr0FieldActiveShift)
}

// SetActive For ACTIVE[m] in NVIC_IABR*n, indicates the active state for interrupt 32*n+m
func (r *RegisterNviciabr0Type) SetActive(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNviciabr0FieldActiveMask)|(uint32(value)<<RegisterNviciabr0FieldActiveShift))
}

// RegisterNviciabr1Type For each group of 32 interrupts, shows the active state of each interrupt
type RegisterNviciabr1Type uint32

func (r *RegisterNviciabr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNviciabr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNviciabr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNviciabr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNviciabr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNviciabr1FieldActiveShift = 0
	RegisterNviciabr1FieldActiveMask  = 0xffffffff
)

// GetActive For ACTIVE[m] in NVIC_IABR*n, indicates the active state for interrupt 32*n+m
func (r *RegisterNviciabr1Type) GetActive() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNviciabr1FieldActiveMask) >> RegisterNviciabr1FieldActiveShift)
}

// SetActive For ACTIVE[m] in NVIC_IABR*n, indicates the active state for interrupt 32*n+m
func (r *RegisterNviciabr1Type) SetActive(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNviciabr1FieldActiveMask)|(uint32(value)<<RegisterNviciabr1FieldActiveShift))
}

// RegisterNvicitns0Type For each group of 32 interrupts, determines whether each interrupt targets Non-secure or Secure state
type RegisterNvicitns0Type uint32

func (r *RegisterNvicitns0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicitns0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicitns0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicitns0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicitns0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicitns0FieldItnsShift = 0
	RegisterNvicitns0FieldItnsMask  = 0xffffffff
)

// GetItns For ITNS[m] in NVIC_ITNS*n, `IAAMO the target Security state for interrupt 32*n+m
func (r *RegisterNvicitns0Type) GetItns() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNvicitns0FieldItnsMask) >> RegisterNvicitns0FieldItnsShift)
}

// SetItns For ITNS[m] in NVIC_ITNS*n, `IAAMO the target Security state for interrupt 32*n+m
func (r *RegisterNvicitns0Type) SetItns(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicitns0FieldItnsMask)|(uint32(value)<<RegisterNvicitns0FieldItnsShift))
}

// RegisterNvicitns1Type For each group of 32 interrupts, determines whether each interrupt targets Non-secure or Secure state
type RegisterNvicitns1Type uint32

func (r *RegisterNvicitns1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicitns1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicitns1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicitns1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicitns1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicitns1FieldItnsShift = 0
	RegisterNvicitns1FieldItnsMask  = 0xffffffff
)

// GetItns For ITNS[m] in NVIC_ITNS*n, `IAAMO the target Security state for interrupt 32*n+m
func (r *RegisterNvicitns1Type) GetItns() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterNvicitns1FieldItnsMask) >> RegisterNvicitns1FieldItnsShift)
}

// SetItns For ITNS[m] in NVIC_ITNS*n, `IAAMO the target Security state for interrupt 32*n+m
func (r *RegisterNvicitns1Type) SetItns(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicitns1FieldItnsMask)|(uint32(value)<<RegisterNvicitns1FieldItnsShift))
}

// RegisterNvicipr0Type Sets or reads interrupt priorities
type RegisterNvicipr0Type uint32

func (r *RegisterNvicipr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr0FieldPrin0Shift = 4
	RegisterNvicipr0FieldPrin0Mask  = 0xf0
)

// GetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr0Type) GetPrin0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr0FieldPrin0Mask) >> RegisterNvicipr0FieldPrin0Shift)
}

// SetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr0Type) SetPrin0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr0FieldPrin0Mask)|(uint32(value)<<RegisterNvicipr0FieldPrin0Shift))
}

const (
	RegisterNvicipr0FieldPrin1Shift = 12
	RegisterNvicipr0FieldPrin1Mask  = 0xf000
)

// GetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr0Type) GetPrin1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr0FieldPrin1Mask) >> RegisterNvicipr0FieldPrin1Shift)
}

// SetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr0Type) SetPrin1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr0FieldPrin1Mask)|(uint32(value)<<RegisterNvicipr0FieldPrin1Shift))
}

const (
	RegisterNvicipr0FieldPrin2Shift = 20
	RegisterNvicipr0FieldPrin2Mask  = 0xf00000
)

// GetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr0Type) GetPrin2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr0FieldPrin2Mask) >> RegisterNvicipr0FieldPrin2Shift)
}

// SetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr0Type) SetPrin2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr0FieldPrin2Mask)|(uint32(value)<<RegisterNvicipr0FieldPrin2Shift))
}

const (
	RegisterNvicipr0FieldPrin3Shift = 28
	RegisterNvicipr0FieldPrin3Mask  = 0xf0000000
)

// GetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr0Type) GetPrin3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr0FieldPrin3Mask) >> RegisterNvicipr0FieldPrin3Shift)
}

// SetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr0Type) SetPrin3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr0FieldPrin3Mask)|(uint32(value)<<RegisterNvicipr0FieldPrin3Shift))
}

// RegisterNvicipr1Type Sets or reads interrupt priorities
type RegisterNvicipr1Type uint32

func (r *RegisterNvicipr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr1FieldPrin0Shift = 4
	RegisterNvicipr1FieldPrin0Mask  = 0xf0
)

// GetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr1Type) GetPrin0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr1FieldPrin0Mask) >> RegisterNvicipr1FieldPrin0Shift)
}

// SetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr1Type) SetPrin0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr1FieldPrin0Mask)|(uint32(value)<<RegisterNvicipr1FieldPrin0Shift))
}

const (
	RegisterNvicipr1FieldPrin1Shift = 12
	RegisterNvicipr1FieldPrin1Mask  = 0xf000
)

// GetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr1Type) GetPrin1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr1FieldPrin1Mask) >> RegisterNvicipr1FieldPrin1Shift)
}

// SetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr1Type) SetPrin1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr1FieldPrin1Mask)|(uint32(value)<<RegisterNvicipr1FieldPrin1Shift))
}

const (
	RegisterNvicipr1FieldPrin2Shift = 20
	RegisterNvicipr1FieldPrin2Mask  = 0xf00000
)

// GetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr1Type) GetPrin2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr1FieldPrin2Mask) >> RegisterNvicipr1FieldPrin2Shift)
}

// SetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr1Type) SetPrin2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr1FieldPrin2Mask)|(uint32(value)<<RegisterNvicipr1FieldPrin2Shift))
}

const (
	RegisterNvicipr1FieldPrin3Shift = 28
	RegisterNvicipr1FieldPrin3Mask  = 0xf0000000
)

// GetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr1Type) GetPrin3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr1FieldPrin3Mask) >> RegisterNvicipr1FieldPrin3Shift)
}

// SetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr1Type) SetPrin3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr1FieldPrin3Mask)|(uint32(value)<<RegisterNvicipr1FieldPrin3Shift))
}

// RegisterNvicipr2Type Sets or reads interrupt priorities
type RegisterNvicipr2Type uint32

func (r *RegisterNvicipr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr2FieldPrin0Shift = 4
	RegisterNvicipr2FieldPrin0Mask  = 0xf0
)

// GetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr2Type) GetPrin0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr2FieldPrin0Mask) >> RegisterNvicipr2FieldPrin0Shift)
}

// SetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr2Type) SetPrin0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr2FieldPrin0Mask)|(uint32(value)<<RegisterNvicipr2FieldPrin0Shift))
}

const (
	RegisterNvicipr2FieldPrin1Shift = 12
	RegisterNvicipr2FieldPrin1Mask  = 0xf000
)

// GetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr2Type) GetPrin1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr2FieldPrin1Mask) >> RegisterNvicipr2FieldPrin1Shift)
}

// SetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr2Type) SetPrin1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr2FieldPrin1Mask)|(uint32(value)<<RegisterNvicipr2FieldPrin1Shift))
}

const (
	RegisterNvicipr2FieldPrin2Shift = 20
	RegisterNvicipr2FieldPrin2Mask  = 0xf00000
)

// GetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr2Type) GetPrin2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr2FieldPrin2Mask) >> RegisterNvicipr2FieldPrin2Shift)
}

// SetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr2Type) SetPrin2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr2FieldPrin2Mask)|(uint32(value)<<RegisterNvicipr2FieldPrin2Shift))
}

const (
	RegisterNvicipr2FieldPrin3Shift = 28
	RegisterNvicipr2FieldPrin3Mask  = 0xf0000000
)

// GetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr2Type) GetPrin3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr2FieldPrin3Mask) >> RegisterNvicipr2FieldPrin3Shift)
}

// SetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr2Type) SetPrin3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr2FieldPrin3Mask)|(uint32(value)<<RegisterNvicipr2FieldPrin3Shift))
}

// RegisterNvicipr3Type Sets or reads interrupt priorities
type RegisterNvicipr3Type uint32

func (r *RegisterNvicipr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr3FieldPrin0Shift = 4
	RegisterNvicipr3FieldPrin0Mask  = 0xf0
)

// GetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr3Type) GetPrin0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr3FieldPrin0Mask) >> RegisterNvicipr3FieldPrin0Shift)
}

// SetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr3Type) SetPrin0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr3FieldPrin0Mask)|(uint32(value)<<RegisterNvicipr3FieldPrin0Shift))
}

const (
	RegisterNvicipr3FieldPrin1Shift = 12
	RegisterNvicipr3FieldPrin1Mask  = 0xf000
)

// GetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr3Type) GetPrin1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr3FieldPrin1Mask) >> RegisterNvicipr3FieldPrin1Shift)
}

// SetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr3Type) SetPrin1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr3FieldPrin1Mask)|(uint32(value)<<RegisterNvicipr3FieldPrin1Shift))
}

const (
	RegisterNvicipr3FieldPrin2Shift = 20
	RegisterNvicipr3FieldPrin2Mask  = 0xf00000
)

// GetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr3Type) GetPrin2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr3FieldPrin2Mask) >> RegisterNvicipr3FieldPrin2Shift)
}

// SetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr3Type) SetPrin2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr3FieldPrin2Mask)|(uint32(value)<<RegisterNvicipr3FieldPrin2Shift))
}

const (
	RegisterNvicipr3FieldPrin3Shift = 28
	RegisterNvicipr3FieldPrin3Mask  = 0xf0000000
)

// GetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr3Type) GetPrin3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr3FieldPrin3Mask) >> RegisterNvicipr3FieldPrin3Shift)
}

// SetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr3Type) SetPrin3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr3FieldPrin3Mask)|(uint32(value)<<RegisterNvicipr3FieldPrin3Shift))
}

// RegisterNvicipr4Type Sets or reads interrupt priorities
type RegisterNvicipr4Type uint32

func (r *RegisterNvicipr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr4FieldPrin0Shift = 4
	RegisterNvicipr4FieldPrin0Mask  = 0xf0
)

// GetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr4Type) GetPrin0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr4FieldPrin0Mask) >> RegisterNvicipr4FieldPrin0Shift)
}

// SetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr4Type) SetPrin0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr4FieldPrin0Mask)|(uint32(value)<<RegisterNvicipr4FieldPrin0Shift))
}

const (
	RegisterNvicipr4FieldPrin1Shift = 12
	RegisterNvicipr4FieldPrin1Mask  = 0xf000
)

// GetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr4Type) GetPrin1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr4FieldPrin1Mask) >> RegisterNvicipr4FieldPrin1Shift)
}

// SetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr4Type) SetPrin1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr4FieldPrin1Mask)|(uint32(value)<<RegisterNvicipr4FieldPrin1Shift))
}

const (
	RegisterNvicipr4FieldPrin2Shift = 20
	RegisterNvicipr4FieldPrin2Mask  = 0xf00000
)

// GetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr4Type) GetPrin2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr4FieldPrin2Mask) >> RegisterNvicipr4FieldPrin2Shift)
}

// SetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr4Type) SetPrin2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr4FieldPrin2Mask)|(uint32(value)<<RegisterNvicipr4FieldPrin2Shift))
}

const (
	RegisterNvicipr4FieldPrin3Shift = 28
	RegisterNvicipr4FieldPrin3Mask  = 0xf0000000
)

// GetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr4Type) GetPrin3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr4FieldPrin3Mask) >> RegisterNvicipr4FieldPrin3Shift)
}

// SetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr4Type) SetPrin3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr4FieldPrin3Mask)|(uint32(value)<<RegisterNvicipr4FieldPrin3Shift))
}

// RegisterNvicipr5Type Sets or reads interrupt priorities
type RegisterNvicipr5Type uint32

func (r *RegisterNvicipr5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr5FieldPrin0Shift = 4
	RegisterNvicipr5FieldPrin0Mask  = 0xf0
)

// GetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr5Type) GetPrin0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr5FieldPrin0Mask) >> RegisterNvicipr5FieldPrin0Shift)
}

// SetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr5Type) SetPrin0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr5FieldPrin0Mask)|(uint32(value)<<RegisterNvicipr5FieldPrin0Shift))
}

const (
	RegisterNvicipr5FieldPrin1Shift = 12
	RegisterNvicipr5FieldPrin1Mask  = 0xf000
)

// GetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr5Type) GetPrin1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr5FieldPrin1Mask) >> RegisterNvicipr5FieldPrin1Shift)
}

// SetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr5Type) SetPrin1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr5FieldPrin1Mask)|(uint32(value)<<RegisterNvicipr5FieldPrin1Shift))
}

const (
	RegisterNvicipr5FieldPrin2Shift = 20
	RegisterNvicipr5FieldPrin2Mask  = 0xf00000
)

// GetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr5Type) GetPrin2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr5FieldPrin2Mask) >> RegisterNvicipr5FieldPrin2Shift)
}

// SetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr5Type) SetPrin2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr5FieldPrin2Mask)|(uint32(value)<<RegisterNvicipr5FieldPrin2Shift))
}

const (
	RegisterNvicipr5FieldPrin3Shift = 28
	RegisterNvicipr5FieldPrin3Mask  = 0xf0000000
)

// GetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr5Type) GetPrin3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr5FieldPrin3Mask) >> RegisterNvicipr5FieldPrin3Shift)
}

// SetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr5Type) SetPrin3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr5FieldPrin3Mask)|(uint32(value)<<RegisterNvicipr5FieldPrin3Shift))
}

// RegisterNvicipr6Type Sets or reads interrupt priorities
type RegisterNvicipr6Type uint32

func (r *RegisterNvicipr6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr6FieldPrin0Shift = 4
	RegisterNvicipr6FieldPrin0Mask  = 0xf0
)

// GetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr6Type) GetPrin0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr6FieldPrin0Mask) >> RegisterNvicipr6FieldPrin0Shift)
}

// SetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr6Type) SetPrin0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr6FieldPrin0Mask)|(uint32(value)<<RegisterNvicipr6FieldPrin0Shift))
}

const (
	RegisterNvicipr6FieldPrin1Shift = 12
	RegisterNvicipr6FieldPrin1Mask  = 0xf000
)

// GetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr6Type) GetPrin1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr6FieldPrin1Mask) >> RegisterNvicipr6FieldPrin1Shift)
}

// SetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr6Type) SetPrin1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr6FieldPrin1Mask)|(uint32(value)<<RegisterNvicipr6FieldPrin1Shift))
}

const (
	RegisterNvicipr6FieldPrin2Shift = 20
	RegisterNvicipr6FieldPrin2Mask  = 0xf00000
)

// GetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr6Type) GetPrin2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr6FieldPrin2Mask) >> RegisterNvicipr6FieldPrin2Shift)
}

// SetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr6Type) SetPrin2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr6FieldPrin2Mask)|(uint32(value)<<RegisterNvicipr6FieldPrin2Shift))
}

const (
	RegisterNvicipr6FieldPrin3Shift = 28
	RegisterNvicipr6FieldPrin3Mask  = 0xf0000000
)

// GetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr6Type) GetPrin3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr6FieldPrin3Mask) >> RegisterNvicipr6FieldPrin3Shift)
}

// SetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr6Type) SetPrin3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr6FieldPrin3Mask)|(uint32(value)<<RegisterNvicipr6FieldPrin3Shift))
}

// RegisterNvicipr7Type Sets or reads interrupt priorities
type RegisterNvicipr7Type uint32

func (r *RegisterNvicipr7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr7FieldPrin0Shift = 4
	RegisterNvicipr7FieldPrin0Mask  = 0xf0
)

// GetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr7Type) GetPrin0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr7FieldPrin0Mask) >> RegisterNvicipr7FieldPrin0Shift)
}

// SetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr7Type) SetPrin0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr7FieldPrin0Mask)|(uint32(value)<<RegisterNvicipr7FieldPrin0Shift))
}

const (
	RegisterNvicipr7FieldPrin1Shift = 12
	RegisterNvicipr7FieldPrin1Mask  = 0xf000
)

// GetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr7Type) GetPrin1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr7FieldPrin1Mask) >> RegisterNvicipr7FieldPrin1Shift)
}

// SetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr7Type) SetPrin1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr7FieldPrin1Mask)|(uint32(value)<<RegisterNvicipr7FieldPrin1Shift))
}

const (
	RegisterNvicipr7FieldPrin2Shift = 20
	RegisterNvicipr7FieldPrin2Mask  = 0xf00000
)

// GetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr7Type) GetPrin2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr7FieldPrin2Mask) >> RegisterNvicipr7FieldPrin2Shift)
}

// SetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr7Type) SetPrin2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr7FieldPrin2Mask)|(uint32(value)<<RegisterNvicipr7FieldPrin2Shift))
}

const (
	RegisterNvicipr7FieldPrin3Shift = 28
	RegisterNvicipr7FieldPrin3Mask  = 0xf0000000
)

// GetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr7Type) GetPrin3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr7FieldPrin3Mask) >> RegisterNvicipr7FieldPrin3Shift)
}

// SetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr7Type) SetPrin3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr7FieldPrin3Mask)|(uint32(value)<<RegisterNvicipr7FieldPrin3Shift))
}

// RegisterNvicipr8Type Sets or reads interrupt priorities
type RegisterNvicipr8Type uint32

func (r *RegisterNvicipr8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr8FieldPrin0Shift = 4
	RegisterNvicipr8FieldPrin0Mask  = 0xf0
)

// GetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr8Type) GetPrin0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr8FieldPrin0Mask) >> RegisterNvicipr8FieldPrin0Shift)
}

// SetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr8Type) SetPrin0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr8FieldPrin0Mask)|(uint32(value)<<RegisterNvicipr8FieldPrin0Shift))
}

const (
	RegisterNvicipr8FieldPrin1Shift = 12
	RegisterNvicipr8FieldPrin1Mask  = 0xf000
)

// GetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr8Type) GetPrin1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr8FieldPrin1Mask) >> RegisterNvicipr8FieldPrin1Shift)
}

// SetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr8Type) SetPrin1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr8FieldPrin1Mask)|(uint32(value)<<RegisterNvicipr8FieldPrin1Shift))
}

const (
	RegisterNvicipr8FieldPrin2Shift = 20
	RegisterNvicipr8FieldPrin2Mask  = 0xf00000
)

// GetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr8Type) GetPrin2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr8FieldPrin2Mask) >> RegisterNvicipr8FieldPrin2Shift)
}

// SetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr8Type) SetPrin2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr8FieldPrin2Mask)|(uint32(value)<<RegisterNvicipr8FieldPrin2Shift))
}

const (
	RegisterNvicipr8FieldPrin3Shift = 28
	RegisterNvicipr8FieldPrin3Mask  = 0xf0000000
)

// GetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr8Type) GetPrin3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr8FieldPrin3Mask) >> RegisterNvicipr8FieldPrin3Shift)
}

// SetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr8Type) SetPrin3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr8FieldPrin3Mask)|(uint32(value)<<RegisterNvicipr8FieldPrin3Shift))
}

// RegisterNvicipr9Type Sets or reads interrupt priorities
type RegisterNvicipr9Type uint32

func (r *RegisterNvicipr9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr9FieldPrin0Shift = 4
	RegisterNvicipr9FieldPrin0Mask  = 0xf0
)

// GetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr9Type) GetPrin0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr9FieldPrin0Mask) >> RegisterNvicipr9FieldPrin0Shift)
}

// SetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr9Type) SetPrin0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr9FieldPrin0Mask)|(uint32(value)<<RegisterNvicipr9FieldPrin0Shift))
}

const (
	RegisterNvicipr9FieldPrin1Shift = 12
	RegisterNvicipr9FieldPrin1Mask  = 0xf000
)

// GetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr9Type) GetPrin1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr9FieldPrin1Mask) >> RegisterNvicipr9FieldPrin1Shift)
}

// SetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr9Type) SetPrin1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr9FieldPrin1Mask)|(uint32(value)<<RegisterNvicipr9FieldPrin1Shift))
}

const (
	RegisterNvicipr9FieldPrin2Shift = 20
	RegisterNvicipr9FieldPrin2Mask  = 0xf00000
)

// GetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr9Type) GetPrin2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr9FieldPrin2Mask) >> RegisterNvicipr9FieldPrin2Shift)
}

// SetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr9Type) SetPrin2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr9FieldPrin2Mask)|(uint32(value)<<RegisterNvicipr9FieldPrin2Shift))
}

const (
	RegisterNvicipr9FieldPrin3Shift = 28
	RegisterNvicipr9FieldPrin3Mask  = 0xf0000000
)

// GetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr9Type) GetPrin3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr9FieldPrin3Mask) >> RegisterNvicipr9FieldPrin3Shift)
}

// SetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr9Type) SetPrin3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr9FieldPrin3Mask)|(uint32(value)<<RegisterNvicipr9FieldPrin3Shift))
}

// RegisterNvicipr10Type Sets or reads interrupt priorities
type RegisterNvicipr10Type uint32

func (r *RegisterNvicipr10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr10FieldPrin0Shift = 4
	RegisterNvicipr10FieldPrin0Mask  = 0xf0
)

// GetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr10Type) GetPrin0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr10FieldPrin0Mask) >> RegisterNvicipr10FieldPrin0Shift)
}

// SetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr10Type) SetPrin0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr10FieldPrin0Mask)|(uint32(value)<<RegisterNvicipr10FieldPrin0Shift))
}

const (
	RegisterNvicipr10FieldPrin1Shift = 12
	RegisterNvicipr10FieldPrin1Mask  = 0xf000
)

// GetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr10Type) GetPrin1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr10FieldPrin1Mask) >> RegisterNvicipr10FieldPrin1Shift)
}

// SetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr10Type) SetPrin1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr10FieldPrin1Mask)|(uint32(value)<<RegisterNvicipr10FieldPrin1Shift))
}

const (
	RegisterNvicipr10FieldPrin2Shift = 20
	RegisterNvicipr10FieldPrin2Mask  = 0xf00000
)

// GetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr10Type) GetPrin2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr10FieldPrin2Mask) >> RegisterNvicipr10FieldPrin2Shift)
}

// SetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr10Type) SetPrin2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr10FieldPrin2Mask)|(uint32(value)<<RegisterNvicipr10FieldPrin2Shift))
}

const (
	RegisterNvicipr10FieldPrin3Shift = 28
	RegisterNvicipr10FieldPrin3Mask  = 0xf0000000
)

// GetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr10Type) GetPrin3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr10FieldPrin3Mask) >> RegisterNvicipr10FieldPrin3Shift)
}

// SetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr10Type) SetPrin3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr10FieldPrin3Mask)|(uint32(value)<<RegisterNvicipr10FieldPrin3Shift))
}

// RegisterNvicipr11Type Sets or reads interrupt priorities
type RegisterNvicipr11Type uint32

func (r *RegisterNvicipr11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr11FieldPrin0Shift = 4
	RegisterNvicipr11FieldPrin0Mask  = 0xf0
)

// GetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr11Type) GetPrin0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr11FieldPrin0Mask) >> RegisterNvicipr11FieldPrin0Shift)
}

// SetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr11Type) SetPrin0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr11FieldPrin0Mask)|(uint32(value)<<RegisterNvicipr11FieldPrin0Shift))
}

const (
	RegisterNvicipr11FieldPrin1Shift = 12
	RegisterNvicipr11FieldPrin1Mask  = 0xf000
)

// GetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr11Type) GetPrin1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr11FieldPrin1Mask) >> RegisterNvicipr11FieldPrin1Shift)
}

// SetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr11Type) SetPrin1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr11FieldPrin1Mask)|(uint32(value)<<RegisterNvicipr11FieldPrin1Shift))
}

const (
	RegisterNvicipr11FieldPrin2Shift = 20
	RegisterNvicipr11FieldPrin2Mask  = 0xf00000
)

// GetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr11Type) GetPrin2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr11FieldPrin2Mask) >> RegisterNvicipr11FieldPrin2Shift)
}

// SetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr11Type) SetPrin2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr11FieldPrin2Mask)|(uint32(value)<<RegisterNvicipr11FieldPrin2Shift))
}

const (
	RegisterNvicipr11FieldPrin3Shift = 28
	RegisterNvicipr11FieldPrin3Mask  = 0xf0000000
)

// GetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr11Type) GetPrin3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr11FieldPrin3Mask) >> RegisterNvicipr11FieldPrin3Shift)
}

// SetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr11Type) SetPrin3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr11FieldPrin3Mask)|(uint32(value)<<RegisterNvicipr11FieldPrin3Shift))
}

// RegisterNvicipr12Type Sets or reads interrupt priorities
type RegisterNvicipr12Type uint32

func (r *RegisterNvicipr12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr12FieldPrin0Shift = 4
	RegisterNvicipr12FieldPrin0Mask  = 0xf0
)

// GetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr12Type) GetPrin0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr12FieldPrin0Mask) >> RegisterNvicipr12FieldPrin0Shift)
}

// SetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr12Type) SetPrin0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr12FieldPrin0Mask)|(uint32(value)<<RegisterNvicipr12FieldPrin0Shift))
}

const (
	RegisterNvicipr12FieldPrin1Shift = 12
	RegisterNvicipr12FieldPrin1Mask  = 0xf000
)

// GetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr12Type) GetPrin1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr12FieldPrin1Mask) >> RegisterNvicipr12FieldPrin1Shift)
}

// SetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr12Type) SetPrin1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr12FieldPrin1Mask)|(uint32(value)<<RegisterNvicipr12FieldPrin1Shift))
}

const (
	RegisterNvicipr12FieldPrin2Shift = 20
	RegisterNvicipr12FieldPrin2Mask  = 0xf00000
)

// GetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr12Type) GetPrin2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr12FieldPrin2Mask) >> RegisterNvicipr12FieldPrin2Shift)
}

// SetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr12Type) SetPrin2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr12FieldPrin2Mask)|(uint32(value)<<RegisterNvicipr12FieldPrin2Shift))
}

const (
	RegisterNvicipr12FieldPrin3Shift = 28
	RegisterNvicipr12FieldPrin3Mask  = 0xf0000000
)

// GetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr12Type) GetPrin3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr12FieldPrin3Mask) >> RegisterNvicipr12FieldPrin3Shift)
}

// SetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr12Type) SetPrin3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr12FieldPrin3Mask)|(uint32(value)<<RegisterNvicipr12FieldPrin3Shift))
}

// RegisterNvicipr13Type Sets or reads interrupt priorities
type RegisterNvicipr13Type uint32

func (r *RegisterNvicipr13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr13FieldPrin0Shift = 4
	RegisterNvicipr13FieldPrin0Mask  = 0xf0
)

// GetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr13Type) GetPrin0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr13FieldPrin0Mask) >> RegisterNvicipr13FieldPrin0Shift)
}

// SetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr13Type) SetPrin0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr13FieldPrin0Mask)|(uint32(value)<<RegisterNvicipr13FieldPrin0Shift))
}

const (
	RegisterNvicipr13FieldPrin1Shift = 12
	RegisterNvicipr13FieldPrin1Mask  = 0xf000
)

// GetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr13Type) GetPrin1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr13FieldPrin1Mask) >> RegisterNvicipr13FieldPrin1Shift)
}

// SetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr13Type) SetPrin1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr13FieldPrin1Mask)|(uint32(value)<<RegisterNvicipr13FieldPrin1Shift))
}

const (
	RegisterNvicipr13FieldPrin2Shift = 20
	RegisterNvicipr13FieldPrin2Mask  = 0xf00000
)

// GetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr13Type) GetPrin2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr13FieldPrin2Mask) >> RegisterNvicipr13FieldPrin2Shift)
}

// SetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr13Type) SetPrin2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr13FieldPrin2Mask)|(uint32(value)<<RegisterNvicipr13FieldPrin2Shift))
}

const (
	RegisterNvicipr13FieldPrin3Shift = 28
	RegisterNvicipr13FieldPrin3Mask  = 0xf0000000
)

// GetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr13Type) GetPrin3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr13FieldPrin3Mask) >> RegisterNvicipr13FieldPrin3Shift)
}

// SetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr13Type) SetPrin3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr13FieldPrin3Mask)|(uint32(value)<<RegisterNvicipr13FieldPrin3Shift))
}

// RegisterNvicipr14Type Sets or reads interrupt priorities
type RegisterNvicipr14Type uint32

func (r *RegisterNvicipr14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr14FieldPrin0Shift = 4
	RegisterNvicipr14FieldPrin0Mask  = 0xf0
)

// GetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr14Type) GetPrin0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr14FieldPrin0Mask) >> RegisterNvicipr14FieldPrin0Shift)
}

// SetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr14Type) SetPrin0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr14FieldPrin0Mask)|(uint32(value)<<RegisterNvicipr14FieldPrin0Shift))
}

const (
	RegisterNvicipr14FieldPrin1Shift = 12
	RegisterNvicipr14FieldPrin1Mask  = 0xf000
)

// GetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr14Type) GetPrin1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr14FieldPrin1Mask) >> RegisterNvicipr14FieldPrin1Shift)
}

// SetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr14Type) SetPrin1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr14FieldPrin1Mask)|(uint32(value)<<RegisterNvicipr14FieldPrin1Shift))
}

const (
	RegisterNvicipr14FieldPrin2Shift = 20
	RegisterNvicipr14FieldPrin2Mask  = 0xf00000
)

// GetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr14Type) GetPrin2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr14FieldPrin2Mask) >> RegisterNvicipr14FieldPrin2Shift)
}

// SetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr14Type) SetPrin2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr14FieldPrin2Mask)|(uint32(value)<<RegisterNvicipr14FieldPrin2Shift))
}

const (
	RegisterNvicipr14FieldPrin3Shift = 28
	RegisterNvicipr14FieldPrin3Mask  = 0xf0000000
)

// GetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr14Type) GetPrin3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr14FieldPrin3Mask) >> RegisterNvicipr14FieldPrin3Shift)
}

// SetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr14Type) SetPrin3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr14FieldPrin3Mask)|(uint32(value)<<RegisterNvicipr14FieldPrin3Shift))
}

// RegisterNvicipr15Type Sets or reads interrupt priorities
type RegisterNvicipr15Type uint32

func (r *RegisterNvicipr15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNvicipr15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNvicipr15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNvicipr15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNvicipr15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNvicipr15FieldPrin0Shift = 4
	RegisterNvicipr15FieldPrin0Mask  = 0xf0
)

// GetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr15Type) GetPrin0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr15FieldPrin0Mask) >> RegisterNvicipr15FieldPrin0Shift)
}

// SetPrin0 For register NVIC_IPRn, the priority of interrupt number 4*n+0, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr15Type) SetPrin0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr15FieldPrin0Mask)|(uint32(value)<<RegisterNvicipr15FieldPrin0Shift))
}

const (
	RegisterNvicipr15FieldPrin1Shift = 12
	RegisterNvicipr15FieldPrin1Mask  = 0xf000
)

// GetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr15Type) GetPrin1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr15FieldPrin1Mask) >> RegisterNvicipr15FieldPrin1Shift)
}

// SetPrin1 For register NVIC_IPRn, the priority of interrupt number 4*n+1, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr15Type) SetPrin1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr15FieldPrin1Mask)|(uint32(value)<<RegisterNvicipr15FieldPrin1Shift))
}

const (
	RegisterNvicipr15FieldPrin2Shift = 20
	RegisterNvicipr15FieldPrin2Mask  = 0xf00000
)

// GetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr15Type) GetPrin2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr15FieldPrin2Mask) >> RegisterNvicipr15FieldPrin2Shift)
}

// SetPrin2 For register NVIC_IPRn, the priority of interrupt number 4*n+2, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr15Type) SetPrin2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr15FieldPrin2Mask)|(uint32(value)<<RegisterNvicipr15FieldPrin2Shift))
}

const (
	RegisterNvicipr15FieldPrin3Shift = 28
	RegisterNvicipr15FieldPrin3Mask  = 0xf0000000
)

// GetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr15Type) GetPrin3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNvicipr15FieldPrin3Mask) >> RegisterNvicipr15FieldPrin3Shift)
}

// SetPrin3 For register NVIC_IPRn, the priority of interrupt number 4*n+3, or RES0 if the PE does not implement this interrupt
func (r *RegisterNvicipr15Type) SetPrin3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNvicipr15FieldPrin3Mask)|(uint32(value)<<RegisterNvicipr15FieldPrin3Shift))
}

// RegisterCpuidType Provides identification information for the PE, including an implementer code for the device and a device ID number
type RegisterCpuidType uint32

func (r *RegisterCpuidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuidFieldRevisionShift = 0
	RegisterCpuidFieldRevisionMask  = 0xf
)

// GetRevision IMPLEMENTATION DEFINED revision number for the device
func (r *RegisterCpuidType) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuidFieldRevisionMask) >> RegisterCpuidFieldRevisionShift)
}

const (
	RegisterCpuidFieldPartnoShift = 4
	RegisterCpuidFieldPartnoMask  = 0xfff0
)

// GetPartno IMPLEMENTATION DEFINED primary part number for the device
func (r *RegisterCpuidType) GetPartno() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCpuidFieldPartnoMask) >> RegisterCpuidFieldPartnoShift)
}

const (
	RegisterCpuidFieldArchitectureShift = 16
	RegisterCpuidFieldArchitectureMask  = 0xf0000
)

// GetArchitecture Defines the Architecture implemented by the PE
func (r *RegisterCpuidType) GetArchitecture() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuidFieldArchitectureMask) >> RegisterCpuidFieldArchitectureShift)
}

const (
	RegisterCpuidFieldVariantShift = 20
	RegisterCpuidFieldVariantMask  = 0xf00000
)

// GetVariant IMPLEMENTATION DEFINED variant number. Typically, this field is used to distinguish between different product variants, or major revisions of a product
func (r *RegisterCpuidType) GetVariant() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuidFieldVariantMask) >> RegisterCpuidFieldVariantShift)
}

const (
	RegisterCpuidFieldImplementerShift = 24
	RegisterCpuidFieldImplementerMask  = 0xff000000
)

// GetImplementer This field must hold an implementer code that has been assigned by ARM
func (r *RegisterCpuidType) GetImplementer() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuidFieldImplementerMask) >> RegisterCpuidFieldImplementerShift)
}

// RegisterIcsrType Controls and provides status information for NMI, PendSV, SysTick and interrupts
type RegisterIcsrType uint32

func (r *RegisterIcsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIcsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIcsrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1000000)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIcsrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1000000)&^mask)
}

func (r *RegisterIcsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIcsrFieldVectactiveShift = 0
	RegisterIcsrFieldVectactiveMask  = 0x1ff
)

// GetVectactive The exception number of the current executing exception
func (r *RegisterIcsrType) GetVectactive() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldVectactiveMask) >> RegisterIcsrFieldVectactiveShift)
}

const (
	RegisterIcsrFieldRettobaseShift = 11
	RegisterIcsrFieldRettobaseMask  = 0x800
)

// GetRettobase In Handler mode, indicates whether there is more than one active exception
func (r *RegisterIcsrType) GetRettobase() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldRettobaseMask) != 0
}

const (
	RegisterIcsrFieldVectpendingShift = 12
	RegisterIcsrFieldVectpendingMask  = 0x1ff000
)

// GetVectpending The exception number of the highest priority pending and enabled interrupt
func (r *RegisterIcsrType) GetVectpending() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldVectpendingMask) >> RegisterIcsrFieldVectpendingShift)
}

const (
	RegisterIcsrFieldIsrpendingShift = 22
	RegisterIcsrFieldIsrpendingMask  = 0x400000
)

// GetIsrpending Indicates whether an external interrupt, generated by the NVIC, is pending
func (r *RegisterIcsrType) GetIsrpending() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldIsrpendingMask) != 0
}

const (
	RegisterIcsrFieldIsrpreemptShift = 23
	RegisterIcsrFieldIsrpreemptMask  = 0x800000
)

// GetIsrpreempt Indicates whether a pending exception will be serviced on exit from debug halt state
func (r *RegisterIcsrType) GetIsrpreempt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldIsrpreemptMask) != 0
}

const (
	RegisterIcsrFieldSttnsShift = 24
	RegisterIcsrFieldSttnsMask  = 0x1000000
)

// GetSttns Controls whether in a single SysTick implementation, the SysTick is Secure or Non-secure
func (r *RegisterIcsrType) GetSttns() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldSttnsMask) != 0
}

// SetSttns Controls whether in a single SysTick implementation, the SysTick is Secure or Non-secure
func (r *RegisterIcsrType) SetSttns(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), RegisterIcsrFieldSttnsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), 0)
	}
}

const (
	RegisterIcsrFieldPendstclrShift = 25
	RegisterIcsrFieldPendstclrMask  = 0x2000000
)

// ClearPendstclr Allows the SysTick exception pend state to be cleared `FTSSS
//
// ClearPendstclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIcsrType) ClearPendstclr() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1000000)|RegisterIcsrFieldPendstclrMask)
}

const (
	RegisterIcsrFieldPendstsetShift = 26
	RegisterIcsrFieldPendstsetMask  = 0x4000000
)

// GetPendstset Indicates whether the SysTick `FTSSS exception is pending
func (r *RegisterIcsrType) GetPendstset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldPendstsetMask) != 0
}

// SetPendstset Indicates whether the SysTick `FTSSS exception is pending
//
// SetPendstset sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIcsrType) SetPendstset() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1000000)|RegisterIcsrFieldPendstsetMask)
}

const (
	RegisterIcsrFieldPendsvclrShift = 27
	RegisterIcsrFieldPendsvclrMask  = 0x8000000
)

// ClearPendsvclr Allows the PendSV exception pend state to be cleared `FTSSS
//
// ClearPendsvclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIcsrType) ClearPendsvclr() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1000000)|RegisterIcsrFieldPendsvclrMask)
}

const (
	RegisterIcsrFieldPendsvsetShift = 28
	RegisterIcsrFieldPendsvsetMask  = 0x10000000
)

// GetPendsvset Indicates whether the PendSV `FTSSS exception is pending
func (r *RegisterIcsrType) GetPendsvset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldPendsvsetMask) != 0
}

// SetPendsvset Indicates whether the PendSV `FTSSS exception is pending
//
// SetPendsvset sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIcsrType) SetPendsvset() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1000000)|RegisterIcsrFieldPendsvsetMask)
}

const (
	RegisterIcsrFieldPendnmiclrShift = 30
	RegisterIcsrFieldPendnmiclrMask  = 0x40000000
)

// ClearPendnmiclr Allows the NMI exception pend state to be cleared
//
// ClearPendnmiclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIcsrType) ClearPendnmiclr() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1000000)|RegisterIcsrFieldPendnmiclrMask)
}

const (
	RegisterIcsrFieldPendnmisetShift = 31
	RegisterIcsrFieldPendnmisetMask  = 0x80000000
)

// GetPendnmiset Indicates whether the NMI exception is pending
func (r *RegisterIcsrType) GetPendnmiset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIcsrFieldPendnmisetMask) != 0
}

// SetPendnmiset Indicates whether the NMI exception is pending
//
// SetPendnmiset sets the field, leaving the other action fields of the register as they are.
func (r *RegisterIcsrType) SetPendnmiset() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x1000000)|RegisterIcsrFieldPendnmisetMask)
}

// RegisterVtorType The VTOR indicates the offset of the vector table base address from memory address 0x00000000.
type RegisterVtorType uint32

func (r *RegisterVtorType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterVtorType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterVtorType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterVtorType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterVtorType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterVtorFieldTbloffShift = 7
	RegisterVtorFieldTbloffMask  = 0xffffff80
)

// GetTbloff Vector table base offset field. It contains bits[31:7] of the offset of the table base from the bottom of the memory map.
func (r *RegisterVtorType) GetTbloff() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterVtorFieldTbloffMask) >> RegisterVtorFieldTbloffShift)
}

// SetTbloff Vector table base offset field. It contains bits[31:7] of the offset of the table base from the bottom of the memory map.
func (r *RegisterVtorType) SetTbloff(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterVtorFieldTbloffMask)|(uint32(value)<<RegisterVtorFieldTbloffShift))
}

// RegisterAircrType Use the Application Interrupt and Reset Control Register to: determine data endianness, clear all active state information from debug halt mode, request a system reset.
type RegisterAircrType uint32

func (r *RegisterAircrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAircrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAircrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAircrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAircrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAircrFieldVectclractiveShift = 1
	RegisterAircrFieldVectclractiveMask  = 0x2
)

// GetVectclractive Clears all active state information for fixed and configurable exceptions. This bit: is self-clearing, can only be set by the DAP when the core is halted. When set: clears all active exception status of the processor, forces a return to Thread mode, forces an IPSR of 0. A debugger must re-initialize the stack.
func (r *RegisterAircrType) GetVectclractive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAircrFieldVectclractiveMask) != 0
}

// SetVectclractive Clears all active state information for fixed and configurable exceptions. This bit: is self-clearing, can only be set by the DAP when the core is halted. When set: clears all active exception status of the processor, forces a return to Thread mode, forces an IPSR of 0. A debugger must re-initialize the stack.
func (r *RegisterAircrType) SetVectclractive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAircrFieldVectclractiveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAircrFieldVectclractiveMask)
	}
}

const (
	RegisterAircrFieldSysresetreqShift = 2
	RegisterAircrFieldSysresetreqMask  = 0x4
)

// GetSysresetreq This resets only the core on which SYSRESETREQ is asserted, and not the wider system.
func (r *RegisterAircrType) GetSysresetreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAircrFieldSysresetreqMask) != 0
}

// SetSysresetreq This resets only the core on which SYSRESETREQ is asserted, and not the wider system.
func (r *RegisterAircrType) SetSysresetreq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAircrFieldSysresetreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAircrFieldSysresetreqMask)
	}
}

const (
	RegisterAircrFieldSysresetreqsShift = 3
	RegisterAircrFieldSysresetreqsMask  = 0x8
)

// GetSysresetreqs System reset request, Secure state only. 0 SYSRESETREQ functionality is available to both Security states. 1 SYSRESETREQ functionality is only available to Secure state.
func (r *RegisterAircrType) GetSysresetreqs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAircrFieldSysresetreqsMask) != 0
}

// SetSysresetreqs System reset request, Secure state only. 0 SYSRESETREQ functionality is available to both Security states. 1 SYSRESETREQ functionality is only available to Secure state.
func (r *RegisterAircrType) SetSysresetreqs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAircrFieldSysresetreqsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAircrFieldSysresetreqsMask)
	}
}

const (
	RegisterAircrFieldPrigroupShift = 8
	RegisterAircrFieldPrigroupMask  = 0x700
)

// GetPrigroup Interrupt priority grouping field. This field determines the split of group priority from subpriority. See https://developer.arm.com/documentation/100235/0004/the-cortex-m33-peripherals/system-control-block/application-interrupt-and-reset-control-register?lang=en
func (r *RegisterAircrType) GetPrigroup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAircrFieldPrigroupMask) >> RegisterAircrFieldPrigroupShift)
}

// SetPrigroup Interrupt priority grouping field. This field determines the split of group priority from subpriority. See https://developer.arm.com/documentation/100235/0004/the-cortex-m33-peripherals/system-control-block/application-interrupt-and-reset-control-register?lang=en
func (r *RegisterAircrType) SetPrigroup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAircrFieldPrigroupMask)|(uint32(value)<<RegisterAircrFieldPrigroupShift))
}

const (
	RegisterAircrFieldBfhfnminsShift = 13
	RegisterAircrFieldBfhfnminsMask  = 0x2000
)

// GetBfhfnmins BusFault, HardFault, and NMI Non-secure enable. 0 BusFault, HardFault, and NMI are Secure. 1 BusFault and NMI are Non-secure and exceptions can target Non-secure HardFault.
func (r *RegisterAircrType) GetBfhfnmins() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAircrFieldBfhfnminsMask) != 0
}

// SetBfhfnmins BusFault, HardFault, and NMI Non-secure enable. 0 BusFault, HardFault, and NMI are Secure. 1 BusFault and NMI are Non-secure and exceptions can target Non-secure HardFault.
func (r *RegisterAircrType) SetBfhfnmins(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAircrFieldBfhfnminsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAircrFieldBfhfnminsMask)
	}
}

const (
	RegisterAircrFieldPrisShift = 14
	RegisterAircrFieldPrisMask  = 0x4000
)

// GetPris Prioritize Secure exceptions. The value of this bit defines whether Secure exception priority boosting is enabled. 0 Priority ranges of Secure and Non-secure exceptions are identical. 1 Non-secure exceptions are de-prioritized.
func (r *RegisterAircrType) GetPris() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAircrFieldPrisMask) != 0
}

// SetPris Prioritize Secure exceptions. The value of this bit defines whether Secure exception priority boosting is enabled. 0 Priority ranges of Secure and Non-secure exceptions are identical. 1 Non-secure exceptions are de-prioritized.
func (r *RegisterAircrType) SetPris(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAircrFieldPrisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAircrFieldPrisMask)
	}
}

const (
	RegisterAircrFieldEndianessShift = 15
	RegisterAircrFieldEndianessMask  = 0x8000
)

// GetEndianess Data endianness implemented: 0 = Little-endian.
func (r *RegisterAircrType) GetEndianess() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAircrFieldEndianessMask) != 0
}

const (
	RegisterAircrFieldVectkeyShift = 16
	RegisterAircrFieldVectkeyMask  = 0xffff0000
)

// GetVectkey Register key: Reads as Unknown On writes, write 0x05FA to VECTKEY, otherwise the write is ignored.
func (r *RegisterAircrType) GetVectkey() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAircrFieldVectkeyMask) >> RegisterAircrFieldVectkeyShift)
}

// SetVectkey Register key: Reads as Unknown On writes, write 0x05FA to VECTKEY, otherwise the write is ignored.
func (r *RegisterAircrType) SetVectkey(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAircrFieldVectkeyMask)|(uint32(value)<<RegisterAircrFieldVectkeyShift))
}

// RegisterScrType System Control Register. Use the System Control Register for power-management functions: signal to the system when the processor can enter a low power state, control how the processor enters and exits low power states.
type RegisterScrType uint32

func (r *RegisterScrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterScrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterScrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterScrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterScrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterScrFieldSleeponexitShift = 1
	RegisterScrFieldSleeponexitMask  = 0x2
)

// GetSleeponexit Indicates sleep-on-exit when returning from Handler mode to Thread mode: 0 = Do not sleep when returning to Thread mode. 1 = Enter sleep, or deep sleep, on return from an ISR to Thread mode. Setting this bit to 1 enables an interrupt driven application to avoid returning to an empty main application.
func (r *RegisterScrType) GetSleeponexit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldSleeponexitMask) != 0
}

// SetSleeponexit Indicates sleep-on-exit when returning from Handler mode to Thread mode: 0 = Do not sleep when returning to Thread mode. 1 = Enter sleep, or deep sleep, on return from an ISR to Thread mode. Setting this bit to 1 enables an interrupt driven application to avoid returning to an empty main application.
func (r *RegisterScrType) SetSleeponexit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldSleeponexitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldSleeponexitMask)
	}
}

const (
	RegisterScrFieldSleepdeepShift = 2
	RegisterScrFieldSleepdeepMask  = 0x4
)

// GetSleepdeep Controls whether the processor uses sleep or deep sleep as its low power mode: 0 = Sleep. 1 = Deep sleep.
func (r *RegisterScrType) GetSleepdeep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldSleepdeepMask) != 0
}

// SetSleepdeep Controls whether the processor uses sleep or deep sleep as its low power mode: 0 = Sleep. 1 = Deep sleep.
func (r *RegisterScrType) SetSleepdeep(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldSleepdeepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldSleepdeepMask)
	}
}

const (
	RegisterScrFieldSleepdeepsShift = 3
	RegisterScrFieldSleepdeepsMask  = 0x8
)

// GetSleepdeeps 0 SLEEPDEEP is available to both security states 1 SLEEPDEEP is only available to Secure state
func (r *RegisterScrType) GetSleepdeeps() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldSleepdeepsMask) != 0
}

// SetSleepdeeps 0 SLEEPDEEP is available to both security states 1 SLEEPDEEP is only available to Secure state
func (r *RegisterScrType) SetSleepdeeps(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldSleepdeepsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldSleepdeepsMask)
	}
}

const (
	RegisterScrFieldSevonpendShift = 4
	RegisterScrFieldSevonpendMask  = 0x10
)

// GetSevonpend Send Event on Pending bit: 0 = Only enabled interrupts or events can wakeup the processor, disabled interrupts are excluded. 1 = Enabled events and all interrupts, including disabled interrupts, can wakeup the processor. When an event or interrupt becomes pending, the event signal wakes up the processor from WFE. If the processor is not waiting for an event, the event is registered and affects the next WFE. The processor also wakes up on execution of an SEV instruction or an external event.
func (r *RegisterScrType) GetSevonpend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterScrFieldSevonpendMask) != 0
}

// SetSevonpend Send Event on Pending bit: 0 = Only enabled interrupts or events can wakeup the processor, disabled interrupts are excluded. 1 = Enabled events and all interrupts, including disabled interrupts, can wakeup the processor. When an event or interrupt becomes pending, the event signal wakes up the processor from WFE. If the processor is not waiting for an event, the event is registered and affects the next WFE. The processor also wakes up on execution of an SEV instruction or an external event.
func (r *RegisterScrType) SetSevonpend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterScrFieldSevonpendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterScrFieldSevonpendMask)
	}
}

// RegisterCcrType Sets or returns configuration and control data
type RegisterCcrType uint32

func (r *RegisterCcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCcrFieldRes11Shift = 0
	RegisterCcrFieldRes11Mask  = 0x1
)

// GetRes11 Reserved, RES1
func (r *RegisterCcrType) GetRes11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldRes11Mask) != 0
}

const (
	RegisterCcrFieldUsersetmpendShift = 1
	RegisterCcrFieldUsersetmpendMask  = 0x2
)

// GetUsersetmpend Determines whether unprivileged accesses are permitted to pend interrupts via the STIR
func (r *RegisterCcrType) GetUsersetmpend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldUsersetmpendMask) != 0
}

// SetUsersetmpend Determines whether unprivileged accesses are permitted to pend interrupts via the STIR
func (r *RegisterCcrType) SetUsersetmpend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCcrFieldUsersetmpendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCcrFieldUsersetmpendMask)
	}
}

const (
	RegisterCcrFieldUnaligntrpShift = 3
	RegisterCcrFieldUnaligntrpMask  = 0x8
)

// GetUnaligntrp Controls the trapping of unaligned word or halfword accesses
func (r *RegisterCcrType) GetUnaligntrp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldUnaligntrpMask) != 0
}

// SetUnaligntrp Controls the trapping of unaligned word or halfword accesses
func (r *RegisterCcrType) SetUnaligntrp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCcrFieldUnaligntrpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCcrFieldUnaligntrpMask)
	}
}

const (
	RegisterCcrFieldDiv0trpShift = 4
	RegisterCcrFieldDiv0trpMask  = 0x10
)

// GetDiv0trp Controls the generation of a DIVBYZERO UsageFault when attempting to perform integer division by zero
func (r *RegisterCcrType) GetDiv0trp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldDiv0trpMask) != 0
}

// SetDiv0trp Controls the generation of a DIVBYZERO UsageFault when attempting to perform integer division by zero
func (r *RegisterCcrType) SetDiv0trp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCcrFieldDiv0trpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCcrFieldDiv0trpMask)
	}
}

const (
	RegisterCcrFieldBfhfnmignShift = 8
	RegisterCcrFieldBfhfnmignMask  = 0x100
)

// GetBfhfnmign Determines the effect of precise BusFaults on handlers running at a requested priority less than 0
func (r *RegisterCcrType) GetBfhfnmign() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldBfhfnmignMask) != 0
}

// SetBfhfnmign Determines the effect of precise BusFaults on handlers running at a requested priority less than 0
func (r *RegisterCcrType) SetBfhfnmign(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCcrFieldBfhfnmignMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCcrFieldBfhfnmignMask)
	}
}

const (
	RegisterCcrFieldRes1Shift = 9
	RegisterCcrFieldRes1Mask  = 0x200
)

// GetRes1 Reserved, RES1
func (r *RegisterCcrType) GetRes1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldRes1Mask) != 0
}

const (
	RegisterCcrFieldStkofhfnmignShift = 10
	RegisterCcrFieldStkofhfnmignMask  = 0x400
)

// GetStkofhfnmign Controls the effect of a stack limit violation while executing at a requested priority less than 0
func (r *RegisterCcrType) GetStkofhfnmign() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldStkofhfnmignMask) != 0
}

// SetStkofhfnmign Controls the effect of a stack limit violation while executing at a requested priority less than 0
func (r *RegisterCcrType) SetStkofhfnmign(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCcrFieldStkofhfnmignMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCcrFieldStkofhfnmignMask)
	}
}

const (
	RegisterCcrFieldDcShift = 16
	RegisterCcrFieldDcMask  = 0x10000
)

// GetDc Enables data caching of all data accesses to Normal memory `FTSSS
func (r *RegisterCcrType) GetDc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldDcMask) != 0
}

const (
	RegisterCcrFieldIcShift = 17
	RegisterCcrFieldIcMask  = 0x20000
)

// GetIc This is a global enable bit for instruction caches in the selected Security state
func (r *RegisterCcrType) GetIc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldIcMask) != 0
}

const (
	RegisterCcrFieldBpShift = 18
	RegisterCcrFieldBpMask  = 0x40000
)

// GetBp Enables program flow prediction `FTSSS
func (r *RegisterCcrType) GetBp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCcrFieldBpMask) != 0
}

// RegisterShpr1Type Sets or returns priority for system handlers 4 - 7
type RegisterShpr1Type uint32

func (r *RegisterShpr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShpr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShpr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShpr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShpr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShpr1FieldPri43Shift = 5
	RegisterShpr1FieldPri43Mask  = 0xe0
)

// GetPri43 Priority of system handler 4, SecureFault
func (r *RegisterShpr1Type) GetPri43() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShpr1FieldPri43Mask) >> RegisterShpr1FieldPri43Shift)
}

// SetPri43 Priority of system handler 4, SecureFault
func (r *RegisterShpr1Type) SetPri43(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShpr1FieldPri43Mask)|(uint32(value)<<RegisterShpr1FieldPri43Shift))
}

const (
	RegisterShpr1FieldPri53Shift = 13
	RegisterShpr1FieldPri53Mask  = 0xe000
)

// GetPri53 Priority of system handler 5, SecureFault
func (r *RegisterShpr1Type) GetPri53() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShpr1FieldPri53Mask) >> RegisterShpr1FieldPri53Shift)
}

// SetPri53 Priority of system handler 5, SecureFault
func (r *RegisterShpr1Type) SetPri53(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShpr1FieldPri53Mask)|(uint32(value)<<RegisterShpr1FieldPri53Shift))
}

const (
	RegisterShpr1FieldPri63Shift = 21
	RegisterShpr1FieldPri63Mask  = 0xe00000
)

// GetPri63 Priority of system handler 6, SecureFault
func (r *RegisterShpr1Type) GetPri63() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShpr1FieldPri63Mask) >> RegisterShpr1FieldPri63Shift)
}

// SetPri63 Priority of system handler 6, SecureFault
func (r *RegisterShpr1Type) SetPri63(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShpr1FieldPri63Mask)|(uint32(value)<<RegisterShpr1FieldPri63Shift))
}

const (
	RegisterShpr1FieldPri73Shift = 29
	RegisterShpr1FieldPri73Mask  = 0xe0000000
)

// GetPri73 Priority of system handler 7, SecureFault
func (r *RegisterShpr1Type) GetPri73() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShpr1FieldPri73Mask) >> RegisterShpr1FieldPri73Shift)
}

// SetPri73 Priority of system handler 7, SecureFault
func (r *RegisterShpr1Type) SetPri73(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShpr1FieldPri73Mask)|(uint32(value)<<RegisterShpr1FieldPri73Shift))
}

// RegisterShpr2Type Sets or returns priority for system handlers 8 - 11
type RegisterShpr2Type uint32

func (r *RegisterShpr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShpr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShpr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShpr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShpr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShpr2FieldPri8Shift = 0
	RegisterShpr2FieldPri8Mask  = 0xff
)

// GetPri8 Reserved, RES0
func (r *RegisterShpr2Type) GetPri8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShpr2FieldPri8Mask) >> RegisterShpr2FieldPri8Shift)
}

const (
	RegisterShpr2FieldPri9Shift = 8
	RegisterShpr2FieldPri9Mask  = 0xff00
)

// GetPri9 Reserved, RES0
func (r *RegisterShpr2Type) GetPri9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShpr2FieldPri9Mask) >> RegisterShpr2FieldPri9Shift)
}

const (
	RegisterShpr2FieldPri10Shift = 16
	RegisterShpr2FieldPri10Mask  = 0xff0000
)

// GetPri10 Reserved, RES0
func (r *RegisterShpr2Type) GetPri10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShpr2FieldPri10Mask) >> RegisterShpr2FieldPri10Shift)
}

const (
	RegisterShpr2FieldPri113Shift = 29
	RegisterShpr2FieldPri113Mask  = 0xe0000000
)

// GetPri113 Priority of system handler 11, SecureFault
func (r *RegisterShpr2Type) GetPri113() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShpr2FieldPri113Mask) >> RegisterShpr2FieldPri113Shift)
}

// SetPri113 Priority of system handler 11, SecureFault
func (r *RegisterShpr2Type) SetPri113(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShpr2FieldPri113Mask)|(uint32(value)<<RegisterShpr2FieldPri113Shift))
}

// RegisterShpr3Type Sets or returns priority for system handlers 12 - 15
type RegisterShpr3Type uint32

func (r *RegisterShpr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShpr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShpr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShpr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShpr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShpr3FieldPri123Shift = 5
	RegisterShpr3FieldPri123Mask  = 0xe0
)

// GetPri123 Priority of system handler 12, SecureFault
func (r *RegisterShpr3Type) GetPri123() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShpr3FieldPri123Mask) >> RegisterShpr3FieldPri123Shift)
}

// SetPri123 Priority of system handler 12, SecureFault
func (r *RegisterShpr3Type) SetPri123(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShpr3FieldPri123Mask)|(uint32(value)<<RegisterShpr3FieldPri123Shift))
}

const (
	RegisterShpr3FieldPri13Shift = 8
	RegisterShpr3FieldPri13Mask  = 0xff00
)

// GetPri13 Reserved, RES0
func (r *RegisterShpr3Type) GetPri13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShpr3FieldPri13Mask) >> RegisterShpr3FieldPri13Shift)
}

const (
	RegisterShpr3FieldPri143Shift = 21
	RegisterShpr3FieldPri143Mask  = 0xe00000
)

// GetPri143 Priority of system handler 14, SecureFault
func (r *RegisterShpr3Type) GetPri143() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShpr3FieldPri143Mask) >> RegisterShpr3FieldPri143Shift)
}

// SetPri143 Priority of system handler 14, SecureFault
func (r *RegisterShpr3Type) SetPri143(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShpr3FieldPri143Mask)|(uint32(value)<<RegisterShpr3FieldPri143Shift))
}

const (
	RegisterShpr3FieldPri153Shift = 29
	RegisterShpr3FieldPri153Mask  = 0xe0000000
)

// GetPri153 Priority of system handler 15, SecureFault
func (r *RegisterShpr3Type) GetPri153() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShpr3FieldPri153Mask) >> RegisterShpr3FieldPri153Shift)
}

// SetPri153 Priority of system handler 15, SecureFault
func (r *RegisterShpr3Type) SetPri153(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShpr3FieldPri153Mask)|(uint32(value)<<RegisterShpr3FieldPri153Shift))
}

// RegisterShcsrType Provides access to the active and pending status of system exceptions
type RegisterShcsrType uint32

func (r *RegisterShcsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShcsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShcsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShcsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShcsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShcsrFieldMemfaultactShift = 0
	RegisterShcsrFieldMemfaultactMask  = 0x1
)

// GetMemfaultact `IAAMO the active state of the MemManage exception `FTSSS
func (r *RegisterShcsrType) GetMemfaultact() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldMemfaultactMask) != 0
}

// SetMemfaultact `IAAMO the active state of the MemManage exception `FTSSS
func (r *RegisterShcsrType) SetMemfaultact(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldMemfaultactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldMemfaultactMask)
	}
}

const (
	RegisterShcsrFieldBusfaultactShift = 1
	RegisterShcsrFieldBusfaultactMask  = 0x2
)

// GetBusfaultact `IAAMO the active state of the BusFault exception
func (r *RegisterShcsrType) GetBusfaultact() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldBusfaultactMask) != 0
}

// SetBusfaultact `IAAMO the active state of the BusFault exception
func (r *RegisterShcsrType) SetBusfaultact(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldBusfaultactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldBusfaultactMask)
	}
}

const (
	RegisterShcsrFieldHardfaultactShift = 2
	RegisterShcsrFieldHardfaultactMask  = 0x4
)

// GetHardfaultact Indicates and allows limited modification of the active state of the HardFault exception `FTSSS
func (r *RegisterShcsrType) GetHardfaultact() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldHardfaultactMask) != 0
}

// SetHardfaultact Indicates and allows limited modification of the active state of the HardFault exception `FTSSS
func (r *RegisterShcsrType) SetHardfaultact(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldHardfaultactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldHardfaultactMask)
	}
}

const (
	RegisterShcsrFieldUsgfaultactShift = 3
	RegisterShcsrFieldUsgfaultactMask  = 0x8
)

// GetUsgfaultact `IAAMO the active state of the UsageFault exception `FTSSS
func (r *RegisterShcsrType) GetUsgfaultact() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldUsgfaultactMask) != 0
}

// SetUsgfaultact `IAAMO the active state of the UsageFault exception `FTSSS
func (r *RegisterShcsrType) SetUsgfaultact(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldUsgfaultactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldUsgfaultactMask)
	}
}

const (
	RegisterShcsrFieldSecurefaultactShift = 4
	RegisterShcsrFieldSecurefaultactMask  = 0x10
)

// GetSecurefaultact `IAAMO the active state of the SecureFault exception
func (r *RegisterShcsrType) GetSecurefaultact() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldSecurefaultactMask) != 0
}

// SetSecurefaultact `IAAMO the active state of the SecureFault exception
func (r *RegisterShcsrType) SetSecurefaultact(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldSecurefaultactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldSecurefaultactMask)
	}
}

const (
	RegisterShcsrFieldNmiactShift = 5
	RegisterShcsrFieldNmiactMask  = 0x20
)

// GetNmiact `IAAMO the active state of the NMI exception
func (r *RegisterShcsrType) GetNmiact() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldNmiactMask) != 0
}

// SetNmiact `IAAMO the active state of the NMI exception
func (r *RegisterShcsrType) SetNmiact(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldNmiactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldNmiactMask)
	}
}

const (
	RegisterShcsrFieldSvcallactShift = 7
	RegisterShcsrFieldSvcallactMask  = 0x80
)

// GetSvcallact `IAAMO the active state of the SVCall exception `FTSSS
func (r *RegisterShcsrType) GetSvcallact() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldSvcallactMask) != 0
}

// SetSvcallact `IAAMO the active state of the SVCall exception `FTSSS
func (r *RegisterShcsrType) SetSvcallact(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldSvcallactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldSvcallactMask)
	}
}

const (
	RegisterShcsrFieldMonitoractShift = 8
	RegisterShcsrFieldMonitoractMask  = 0x100
)

// GetMonitoract `IAAMO the active state of the DebugMonitor exception
func (r *RegisterShcsrType) GetMonitoract() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldMonitoractMask) != 0
}

// SetMonitoract `IAAMO the active state of the DebugMonitor exception
func (r *RegisterShcsrType) SetMonitoract(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldMonitoractMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldMonitoractMask)
	}
}

const (
	RegisterShcsrFieldPendsvactShift = 10
	RegisterShcsrFieldPendsvactMask  = 0x400
)

// GetPendsvact `IAAMO the active state of the PendSV exception `FTSSS
func (r *RegisterShcsrType) GetPendsvact() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldPendsvactMask) != 0
}

// SetPendsvact `IAAMO the active state of the PendSV exception `FTSSS
func (r *RegisterShcsrType) SetPendsvact(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldPendsvactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldPendsvactMask)
	}
}

const (
	RegisterShcsrFieldSystickactShift = 11
	RegisterShcsrFieldSystickactMask  = 0x800
)

// GetSystickact `IAAMO the active state of the SysTick exception `FTSSS
func (r *RegisterShcsrType) GetSystickact() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldSystickactMask) != 0
}

// SetSystickact `IAAMO the active state of the SysTick exception `FTSSS
func (r *RegisterShcsrType) SetSystickact(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldSystickactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldSystickactMask)
	}
}

const (
	RegisterShcsrFieldUsgfaultpendedShift = 12
	RegisterShcsrFieldUsgfaultpendedMask  = 0x1000
)

// GetUsgfaultpended The UsageFault exception is banked between Security states, `IAAMO the pending state of the UsageFault exception `FTSSS
func (r *RegisterShcsrType) GetUsgfaultpended() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldUsgfaultpendedMask) != 0
}

// SetUsgfaultpended The UsageFault exception is banked between Security states, `IAAMO the pending state of the UsageFault exception `FTSSS
func (r *RegisterShcsrType) SetUsgfaultpended(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldUsgfaultpendedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldUsgfaultpendedMask)
	}
}

const (
	RegisterShcsrFieldMemfaultpendedShift = 13
	RegisterShcsrFieldMemfaultpendedMask  = 0x2000
)

// GetMemfaultpended `IAAMO the pending state of the MemManage exception `FTSSS
func (r *RegisterShcsrType) GetMemfaultpended() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldMemfaultpendedMask) != 0
}

// SetMemfaultpended `IAAMO the pending state of the MemManage exception `FTSSS
func (r *RegisterShcsrType) SetMemfaultpended(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldMemfaultpendedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldMemfaultpendedMask)
	}
}

const (
	RegisterShcsrFieldBusfaultpendedShift = 14
	RegisterShcsrFieldBusfaultpendedMask  = 0x4000
)

// GetBusfaultpended `IAAMO the pending state of the BusFault exception
func (r *RegisterShcsrType) GetBusfaultpended() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldBusfaultpendedMask) != 0
}

// SetBusfaultpended `IAAMO the pending state of the BusFault exception
func (r *RegisterShcsrType) SetBusfaultpended(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldBusfaultpendedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldBusfaultpendedMask)
	}
}

const (
	RegisterShcsrFieldSvcallpendedShift = 15
	RegisterShcsrFieldSvcallpendedMask  = 0x8000
)

// GetSvcallpended `IAAMO the pending state of the SVCall exception `FTSSS
func (r *RegisterShcsrType) GetSvcallpended() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldSvcallpendedMask) != 0
}

// SetSvcallpended `IAAMO the pending state of the SVCall exception `FTSSS
func (r *RegisterShcsrType) SetSvcallpended(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldSvcallpendedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldSvcallpendedMask)
	}
}

const (
	RegisterShcsrFieldMemfaultenaShift = 16
	RegisterShcsrFieldMemfaultenaMask  = 0x10000
)

// GetMemfaultena `DW the MemManage exception is enabled `FTSSS
func (r *RegisterShcsrType) GetMemfaultena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldMemfaultenaMask) != 0
}

// SetMemfaultena `DW the MemManage exception is enabled `FTSSS
func (r *RegisterShcsrType) SetMemfaultena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldMemfaultenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldMemfaultenaMask)
	}
}

const (
	RegisterShcsrFieldBusfaultenaShift = 17
	RegisterShcsrFieldBusfaultenaMask  = 0x20000
)

// GetBusfaultena `DW the BusFault exception is enabled
func (r *RegisterShcsrType) GetBusfaultena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldBusfaultenaMask) != 0
}

// SetBusfaultena `DW the BusFault exception is enabled
func (r *RegisterShcsrType) SetBusfaultena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldBusfaultenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldBusfaultenaMask)
	}
}

const (
	RegisterShcsrFieldUsgfaultenaShift = 18
	RegisterShcsrFieldUsgfaultenaMask  = 0x40000
)

// GetUsgfaultena `DW the UsageFault exception is enabled `FTSSS
func (r *RegisterShcsrType) GetUsgfaultena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldUsgfaultenaMask) != 0
}

// SetUsgfaultena `DW the UsageFault exception is enabled `FTSSS
func (r *RegisterShcsrType) SetUsgfaultena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldUsgfaultenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldUsgfaultenaMask)
	}
}

const (
	RegisterShcsrFieldSecurefaultenaShift = 19
	RegisterShcsrFieldSecurefaultenaMask  = 0x80000
)

// GetSecurefaultena `DW the SecureFault exception is enabled
func (r *RegisterShcsrType) GetSecurefaultena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldSecurefaultenaMask) != 0
}

// SetSecurefaultena `DW the SecureFault exception is enabled
func (r *RegisterShcsrType) SetSecurefaultena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldSecurefaultenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldSecurefaultenaMask)
	}
}

const (
	RegisterShcsrFieldSecurefaultpendedShift = 20
	RegisterShcsrFieldSecurefaultpendedMask  = 0x100000
)

// GetSecurefaultpended `IAAMO the pending state of the SecureFault exception
func (r *RegisterShcsrType) GetSecurefaultpended() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldSecurefaultpendedMask) != 0
}

// SetSecurefaultpended `IAAMO the pending state of the SecureFault exception
func (r *RegisterShcsrType) SetSecurefaultpended(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldSecurefaultpendedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldSecurefaultpendedMask)
	}
}

const (
	RegisterShcsrFieldHardfaultpendedShift = 21
	RegisterShcsrFieldHardfaultpendedMask  = 0x200000
)

// GetHardfaultpended `IAAMO the pending state of the HardFault exception `CTTSSS
func (r *RegisterShcsrType) GetHardfaultpended() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterShcsrFieldHardfaultpendedMask) != 0
}

// SetHardfaultpended `IAAMO the pending state of the HardFault exception `CTTSSS
func (r *RegisterShcsrType) SetHardfaultpended(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterShcsrFieldHardfaultpendedMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterShcsrFieldHardfaultpendedMask)
	}
}

// RegisterCfsrType Contains the three Configurable Fault Status Registers. 31:16 UFSR: Provides information on UsageFault exceptions 15:8 BFSR: Provides information on BusFault exceptions 7:0 MMFSR: Provides information on MemManage exceptions
type RegisterCfsrType uint32

func (r *RegisterCfsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCfsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCfsrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCfsrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterCfsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCfsrFieldMmfsrShift = 0
	RegisterCfsrFieldMmfsrMask  = 0xff
)

// GetMmfsr Provides information on MemManage exceptions
func (r *RegisterCfsrType) GetMmfsr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCfsrFieldMmfsrMask) >> RegisterCfsrFieldMmfsrShift)
}

// ClearMmfsr Provides information on MemManage exceptions
//
// ClearMmfsr clears the bits of the field that are set in bits, leaving the other bits and the other action fields of the register as they are.
func (r *RegisterCfsrType) ClearMmfsr(bits uint8) {
	volatile.StoreUint32((*uint32)(r), ((uint32(bits) << RegisterCfsrFieldMmfsrShift) & RegisterCfsrFieldMmfsrMask))
}

const (
	RegisterCfsrFieldBfsribuserrShift = 8
	RegisterCfsrFieldBfsribuserrMask  = 0x100
)

// GetBfsribuserr Records whether a BusFault on an instruction prefetch has occurred
func (r *RegisterCfsrType) GetBfsribuserr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfsrFieldBfsribuserrMask) != 0
}

// ClearBfsribuserr Records whether a BusFault on an instruction prefetch has occurred
//
// ClearBfsribuserr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCfsrType) ClearBfsribuserr() {
	volatile.StoreUint32((*uint32)(r), RegisterCfsrFieldBfsribuserrMask)
}

const (
	RegisterCfsrFieldBfsrpreciserrShift = 9
	RegisterCfsrFieldBfsrpreciserrMask  = 0x200
)

// GetBfsrpreciserr Records whether a precise data access error has occurred
func (r *RegisterCfsrType) GetBfsrpreciserr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfsrFieldBfsrpreciserrMask) != 0
}

// ClearBfsrpreciserr Records whether a precise data access error has occurred
//
// ClearBfsrpreciserr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCfsrType) ClearBfsrpreciserr() {
	volatile.StoreUint32((*uint32)(r), RegisterCfsrFieldBfsrpreciserrMask)
}

const (
	RegisterCfsrFieldBfsrimpreciserrShift = 10
	RegisterCfsrFieldBfsrimpreciserrMask  = 0x400
)

// GetBfsrimpreciserr Records whether an imprecise data access error has occurred
func (r *RegisterCfsrType) GetBfsrimpreciserr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfsrFieldBfsrimpreciserrMask) != 0
}

// ClearBfsrimpreciserr Records whether an imprecise data access error has occurred
//
// ClearBfsrimpreciserr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCfsrType) ClearBfsrimpreciserr() {
	volatile.StoreUint32((*uint32)(r), RegisterCfsrFieldBfsrimpreciserrMask)
}

const (
	RegisterCfsrFieldBfsrunstkerrShift = 11
	RegisterCfsrFieldBfsrunstkerrMask  = 0x800
)

// GetBfsrunstkerr Records whether a derived BusFault occurred during exception return unstacking
func (r *RegisterCfsrType) GetBfsrunstkerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfsrFieldBfsrunstkerrMask) != 0
}

// ClearBfsrunstkerr Records whether a derived BusFault occurred during exception return unstacking
//
// ClearBfsrunstkerr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCfsrType) ClearBfsrunstkerr() {
	volatile.StoreUint32((*uint32)(r), RegisterCfsrFieldBfsrunstkerrMask)
}

const (
	RegisterCfsrFieldBfsrstkerrShift = 12
	RegisterCfsrFieldBfsrstkerrMask  = 0x1000
)

// GetBfsrstkerr Records whether a derived BusFault occurred during exception entry stacking
func (r *RegisterCfsrType) GetBfsrstkerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfsrFieldBfsrstkerrMask) != 0
}

// ClearBfsrstkerr Records whether a derived BusFault occurred during exception entry stacking
//
// ClearBfsrstkerr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCfsrType) ClearBfsrstkerr() {
	volatile.StoreUint32((*uint32)(r), RegisterCfsrFieldBfsrstkerrMask)
}

const (
	RegisterCfsrFieldBfsrlsperrShift = 13
	RegisterCfsrFieldBfsrlsperrMask  = 0x2000
)

// GetBfsrlsperr Records whether a BusFault occurred during FP lazy state preservation
func (r *RegisterCfsrType) GetBfsrlsperr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfsrFieldBfsrlsperrMask) != 0
}

// ClearBfsrlsperr Records whether a BusFault occurred during FP lazy state preservation
//
// ClearBfsrlsperr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCfsrType) ClearBfsrlsperr() {
	volatile.StoreUint32((*uint32)(r), RegisterCfsrFieldBfsrlsperrMask)
}

const (
	RegisterCfsrFieldBfsrbfarvalidShift = 15
	RegisterCfsrFieldBfsrbfarvalidMask  = 0x8000
)

// GetBfsrbfarvalid Indicates validity of the contents of the BFAR register
func (r *RegisterCfsrType) GetBfsrbfarvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfsrFieldBfsrbfarvalidMask) != 0
}

// ClearBfsrbfarvalid Indicates validity of the contents of the BFAR register
//
// ClearBfsrbfarvalid clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCfsrType) ClearBfsrbfarvalid() {
	volatile.StoreUint32((*uint32)(r), RegisterCfsrFieldBfsrbfarvalidMask)
}

const (
	RegisterCfsrFieldUfsrundefinstrShift = 16
	RegisterCfsrFieldUfsrundefinstrMask  = 0x10000
)

// GetUfsrundefinstr Sticky flag indicating whether an undefined instruction error has occurred
func (r *RegisterCfsrType) GetUfsrundefinstr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfsrFieldUfsrundefinstrMask) != 0
}

// ClearUfsrundefinstr Sticky flag indicating whether an undefined instruction error has occurred
//
// ClearUfsrundefinstr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCfsrType) ClearUfsrundefinstr() {
	volatile.StoreUint32((*uint32)(r), RegisterCfsrFieldUfsrundefinstrMask)
}

const (
	RegisterCfsrFieldUfsrinvstateShift = 17
	RegisterCfsrFieldUfsrinvstateMask  = 0x20000
)

// GetUfsrinvstate Sticky flag indicating whether an EPSR.T or EPSR.IT validity error has occurred
func (r *RegisterCfsrType) GetUfsrinvstate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfsrFieldUfsrinvstateMask) != 0
}

// ClearUfsrinvstate Sticky flag indicating whether an EPSR.T or EPSR.IT validity error has occurred
//
// ClearUfsrinvstate clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCfsrType) ClearUfsrinvstate() {
	volatile.StoreUint32((*uint32)(r), RegisterCfsrFieldUfsrinvstateMask)
}

const (
	RegisterCfsrFieldUfsrinvpcShift = 18
	RegisterCfsrFieldUfsrinvpcMask  = 0x40000
)

// GetUfsrinvpc Sticky flag indicating whether an integrity check error has occurred
func (r *RegisterCfsrType) GetUfsrinvpc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfsrFieldUfsrinvpcMask) != 0
}

// ClearUfsrinvpc Sticky flag indicating whether an integrity check error has occurred
//
// ClearUfsrinvpc clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCfsrType) ClearUfsrinvpc() {
	volatile.StoreUint32((*uint32)(r), RegisterCfsrFieldUfsrinvpcMask)
}

const (
	RegisterCfsrFieldUfsrnocpShift = 19
	RegisterCfsrFieldUfsrnocpMask  = 0x80000
)

// GetUfsrnocp Sticky flag indicating whether a coprocessor disabled or not present error has occurred
func (r *RegisterCfsrType) GetUfsrnocp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfsrFieldUfsrnocpMask) != 0
}

// ClearUfsrnocp Sticky flag indicating whether a coprocessor disabled or not present error has occurred
//
// ClearUfsrnocp clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCfsrType) ClearUfsrnocp() {
	volatile.StoreUint32((*uint32)(r), RegisterCfsrFieldUfsrnocpMask)
}

const (
	RegisterCfsrFieldUfsrstkofShift = 20
	RegisterCfsrFieldUfsrstkofMask  = 0x100000
)

// GetUfsrstkof Sticky flag indicating whether a stack overflow error has occurred
func (r *RegisterCfsrType) GetUfsrstkof() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfsrFieldUfsrstkofMask) != 0
}

// ClearUfsrstkof Sticky flag indicating whether a stack overflow error has occurred
//
// ClearUfsrstkof clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCfsrType) ClearUfsrstkof() {
	volatile.StoreUint32((*uint32)(r), RegisterCfsrFieldUfsrstkofMask)
}

const (
	RegisterCfsrFieldUfsrunalignedShift = 24
	RegisterCfsrFieldUfsrunalignedMask  = 0x1000000
)

// GetUfsrunaligned Sticky flag indicating whether an unaligned access error has occurred
func (r *RegisterCfsrType) GetUfsrunaligned() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfsrFieldUfsrunalignedMask) != 0
}

// ClearUfsrunaligned Sticky flag indicating whether an unaligned access error has occurred
//
// ClearUfsrunaligned clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCfsrType) ClearUfsrunaligned() {
	volatile.StoreUint32((*uint32)(r), RegisterCfsrFieldUfsrunalignedMask)
}

const (
	RegisterCfsrFieldUfsrdivbyzeroShift = 25
	RegisterCfsrFieldUfsrdivbyzeroMask  = 0x2000000
)

// GetUfsrdivbyzero Sticky flag indicating whether an integer division by zero error has occurred
func (r *RegisterCfsrType) GetUfsrdivbyzero() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCfsrFieldUfsrdivbyzeroMask) != 0
}

// ClearUfsrdivbyzero Sticky flag indicating whether an integer division by zero error has occurred
//
// ClearUfsrdivbyzero clears the field, leaving the other action fields of the register as they are.
func (r *RegisterCfsrType) ClearUfsrdivbyzero() {
	volatile.StoreUint32((*uint32)(r), RegisterCfsrFieldUfsrdivbyzeroMask)
}

// RegisterHfsrType Shows the cause of any HardFaults
type RegisterHfsrType uint32

func (r *RegisterHfsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHfsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterHfsrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterHfsrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterHfsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHfsrFieldVecttblShift = 1
	RegisterHfsrFieldVecttblMask  = 0x2
)

// GetVecttbl Indicates when a fault has occurred because of a vector table read error on exception processing
func (r *RegisterHfsrType) GetVecttbl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHfsrFieldVecttblMask) != 0
}

// ClearVecttbl Indicates when a fault has occurred because of a vector table read error on exception processing
//
// ClearVecttbl clears the field, leaving the other action fields of the register as they are.
func (r *RegisterHfsrType) ClearVecttbl() {
	volatile.StoreUint32((*uint32)(r), RegisterHfsrFieldVecttblMask)
}

const (
	RegisterHfsrFieldForcedShift = 30
	RegisterHfsrFieldForcedMask  = 0x40000000
)

// GetForced Indicates that a fault with configurable priority has been escalated to a HardFault exception, because it could not be made active, because of priority, or because it was disabled
func (r *RegisterHfsrType) GetForced() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHfsrFieldForcedMask) != 0
}

// ClearForced Indicates that a fault with configurable priority has been escalated to a HardFault exception, because it could not be made active, because of priority, or because it was disabled
//
// ClearForced clears the field, leaving the other action fields of the register as they are.
func (r *RegisterHfsrType) ClearForced() {
	volatile.StoreUint32((*uint32)(r), RegisterHfsrFieldForcedMask)
}

const (
	RegisterHfsrFieldDebugevtShift = 31
	RegisterHfsrFieldDebugevtMask  = 0x80000000
)

// GetDebugevt Indicates when a Debug event has occurred
func (r *RegisterHfsrType) GetDebugevt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterHfsrFieldDebugevtMask) != 0
}

// ClearDebugevt Indicates when a Debug event has occurred
//
// ClearDebugevt clears the field, leaving the other action fields of the register as they are.
func (r *RegisterHfsrType) ClearDebugevt() {
	volatile.StoreUint32((*uint32)(r), RegisterHfsrFieldDebugevtMask)
}

// RegisterDfsrType Shows which debug event occurred
type RegisterDfsrType uint32

func (r *RegisterDfsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDfsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterDfsrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterDfsrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterDfsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDfsrFieldHaltedShift = 0
	RegisterDfsrFieldHaltedMask  = 0x1
)

// GetHalted Sticky flag indicating that a Halt request debug event or Step debug event has occurred
func (r *RegisterDfsrType) GetHalted() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDfsrFieldHaltedMask) != 0
}

// ClearHalted Sticky flag indicating that a Halt request debug event or Step debug event has occurred
//
// ClearHalted clears the field, leaving the other action fields of the register as they are.
func (r *RegisterDfsrType) ClearHalted() {
	volatile.StoreUint32((*uint32)(r), RegisterDfsrFieldHaltedMask)
}

const (
	RegisterDfsrFieldBkptShift = 1
	RegisterDfsrFieldBkptMask  = 0x2
)

// GetBkpt Sticky flag indicating whether a Breakpoint debug event has occurred
func (r *RegisterDfsrType) GetBkpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDfsrFieldBkptMask) != 0
}

// ClearBkpt Sticky flag indicating whether a Breakpoint debug event has occurred
//
// ClearBkpt clears the field, leaving the other action fields of the register as they are.
func (r *RegisterDfsrType) ClearBkpt() {
	volatile.StoreUint32((*uint32)(r), RegisterDfsrFieldBkptMask)
}

const (
	RegisterDfsrFieldDwttrapShift = 2
	RegisterDfsrFieldDwttrapMask  = 0x4
)

// GetDwttrap Sticky flag indicating whether a Watchpoint debug event has occurred
func (r *RegisterDfsrType) GetDwttrap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDfsrFieldDwttrapMask) != 0
}

// ClearDwttrap Sticky flag indicating whether a Watchpoint debug event has occurred
//
// ClearDwttrap clears the field, leaving the other action fields of the register as they are.
func (r *RegisterDfsrType) ClearDwttrap() {
	volatile.StoreUint32((*uint32)(r), RegisterDfsrFieldDwttrapMask)
}

const (
	RegisterDfsrFieldVcatchShift = 3
	RegisterDfsrFieldVcatchMask  = 0x8
)

// GetVcatch Sticky flag indicating whether a Vector catch debug event has occurred
func (r *RegisterDfsrType) GetVcatch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDfsrFieldVcatchMask) != 0
}

// ClearVcatch Sticky flag indicating whether a Vector catch debug event has occurred
//
// ClearVcatch clears the field, leaving the other action fields of the register as they are.
func (r *RegisterDfsrType) ClearVcatch() {
	volatile.StoreUint32((*uint32)(r), RegisterDfsrFieldVcatchMask)
}

const (
	RegisterDfsrFieldExternalShift = 4
	RegisterDfsrFieldExternalMask  = 0x10
)

// GetExternal Sticky flag indicating whether an External debug request debug event has occurred
func (r *RegisterDfsrType) GetExternal() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDfsrFieldExternalMask) != 0
}

// ClearExternal Sticky flag indicating whether an External debug request debug event has occurred
//
// ClearExternal clears the field, leaving the other action fields of the register as they are.
func (r *RegisterDfsrType) ClearExternal() {
	volatile.StoreUint32((*uint32)(r), RegisterDfsrFieldExternalMask)
}

// RegisterMmfarType Shows the address of the memory location that caused an MPU fault
type RegisterMmfarType uint32

func (r *RegisterMmfarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMmfarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMmfarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMmfarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMmfarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMmfarFieldAddressShift = 0
	RegisterMmfarFieldAddressMask  = 0xffffffff
)

// GetAddress This register is updated with the address of a location that produced a MemManage fault. The MMFSR shows the cause of the fault, and whether this field is valid. This field is valid only when MMFSR.MMARVALID is set, otherwise it is UNKNOWN
func (r *RegisterMmfarType) GetAddress() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMmfarFieldAddressMask) >> RegisterMmfarFieldAddressShift)
}

// SetAddress This register is updated with the address of a location that produced a MemManage fault. The MMFSR shows the cause of the fault, and whether this field is valid. This field is valid only when MMFSR.MMARVALID is set, otherwise it is UNKNOWN
func (r *RegisterMmfarType) SetAddress(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMmfarFieldAddressMask)|(uint32(value)<<RegisterMmfarFieldAddressShift))
}

// RegisterBfarType Shows the address associated with a precise data access BusFault
type RegisterBfarType uint32

func (r *RegisterBfarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBfarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBfarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBfarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBfarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBfarFieldAddressShift = 0
	RegisterBfarFieldAddressMask  = 0xffffffff
)

// GetAddress This register is updated with the address of a location that produced a BusFault. The BFSR shows the reason for the fault. This field is valid only when BFSR.BFARVALID is set, otherwise it is UNKNOWN
func (r *RegisterBfarType) GetAddress() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBfarFieldAddressMask) >> RegisterBfarFieldAddressShift)
}

// SetAddress This register is updated with the address of a location that produced a BusFault. The BFSR shows the reason for the fault. This field is valid only when BFSR.BFARVALID is set, otherwise it is UNKNOWN
func (r *RegisterBfarType) SetAddress(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBfarFieldAddressMask)|(uint32(value)<<RegisterBfarFieldAddressShift))
}

// RegisterIdpfr0Type Gives top-level information about the instruction set supported by the PE
type RegisterIdpfr0Type uint32

func (r *RegisterIdpfr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdpfr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdpfr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdpfr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdpfr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdpfr0FieldState0Shift = 0
	RegisterIdpfr0FieldState0Mask  = 0xf
)

// GetState0 A32 instruction set support
func (r *RegisterIdpfr0Type) GetState0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdpfr0FieldState0Mask) >> RegisterIdpfr0FieldState0Shift)
}

const (
	RegisterIdpfr0FieldState1Shift = 4
	RegisterIdpfr0FieldState1Mask  = 0xf0
)

// GetState1 T32 instruction set support
func (r *RegisterIdpfr0Type) GetState1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdpfr0FieldState1Mask) >> RegisterIdpfr0FieldState1Shift)
}

// RegisterIdpfr1Type Gives information about the programmers' model and Extensions support
type RegisterIdpfr1Type uint32

func (r *RegisterIdpfr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdpfr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdpfr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdpfr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdpfr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdpfr1FieldSecurityShift = 4
	RegisterIdpfr1FieldSecurityMask  = 0xf0
)

// GetSecurity Identifies whether the Security Extension is implemented
func (r *RegisterIdpfr1Type) GetSecurity() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdpfr1FieldSecurityMask) >> RegisterIdpfr1FieldSecurityShift)
}

const (
	RegisterIdpfr1FieldMprogmodShift = 8
	RegisterIdpfr1FieldMprogmodMask  = 0xf00
)

// GetMprogmod Identifies support for the M-Profile programmers' model support
func (r *RegisterIdpfr1Type) GetMprogmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdpfr1FieldMprogmodMask) >> RegisterIdpfr1FieldMprogmodShift)
}

// RegisterIddfr0Type Provides top level information about the debug system
type RegisterIddfr0Type uint32

func (r *RegisterIddfr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIddfr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIddfr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIddfr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIddfr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIddfr0FieldMprofdbgShift = 20
	RegisterIddfr0FieldMprofdbgMask  = 0xf00000
)

// GetMprofdbg Indicates the supported M-profile debug architecture
func (r *RegisterIddfr0Type) GetMprofdbg() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIddfr0FieldMprofdbgMask) >> RegisterIddfr0FieldMprofdbgShift)
}

// RegisterIdafr0Type Provides information about the IMPLEMENTATION DEFINED features of the PE
type RegisterIdafr0Type uint32

func (r *RegisterIdafr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdafr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdafr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdafr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdafr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdafr0FieldImpdef0Shift = 0
	RegisterIdafr0FieldImpdef0Mask  = 0xf
)

// GetImpdef0 IMPLEMENTATION DEFINED meaning
func (r *RegisterIdafr0Type) GetImpdef0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdafr0FieldImpdef0Mask) >> RegisterIdafr0FieldImpdef0Shift)
}

const (
	RegisterIdafr0FieldImpdef1Shift = 4
	RegisterIdafr0FieldImpdef1Mask  = 0xf0
)

// GetImpdef1 IMPLEMENTATION DEFINED meaning
func (r *RegisterIdafr0Type) GetImpdef1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdafr0FieldImpdef1Mask) >> RegisterIdafr0FieldImpdef1Shift)
}

const (
	RegisterIdafr0FieldImpdef2Shift = 8
	RegisterIdafr0FieldImpdef2Mask  = 0xf00
)

// GetImpdef2 IMPLEMENTATION DEFINED meaning
func (r *RegisterIdafr0Type) GetImpdef2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdafr0FieldImpdef2Mask) >> RegisterIdafr0FieldImpdef2Shift)
}

const (
	RegisterIdafr0FieldImpdef3Shift = 12
	RegisterIdafr0FieldImpdef3Mask  = 0xf000
)

// GetImpdef3 IMPLEMENTATION DEFINED meaning
func (r *RegisterIdafr0Type) GetImpdef3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdafr0FieldImpdef3Mask) >> RegisterIdafr0FieldImpdef3Shift)
}

// RegisterIdmmfr0Type Provides information about the implemented memory model and memory management support
type RegisterIdmmfr0Type uint32

func (r *RegisterIdmmfr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdmmfr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdmmfr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdmmfr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdmmfr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdmmfr0FieldPmsaShift = 4
	RegisterIdmmfr0FieldPmsaMask  = 0xf0
)

// GetPmsa Indicates support for the protected memory system architecture (PMSA)
func (r *RegisterIdmmfr0Type) GetPmsa() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdmmfr0FieldPmsaMask) >> RegisterIdmmfr0FieldPmsaShift)
}

const (
	RegisterIdmmfr0FieldOutershrShift = 8
	RegisterIdmmfr0FieldOutershrMask  = 0xf00
)

// GetOutershr Indicates the outermost shareability domain implemented
func (r *RegisterIdmmfr0Type) GetOutershr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdmmfr0FieldOutershrMask) >> RegisterIdmmfr0FieldOutershrShift)
}

const (
	RegisterIdmmfr0FieldSharelvlShift = 12
	RegisterIdmmfr0FieldSharelvlMask  = 0xf000
)

// GetSharelvl Indicates the number of shareability levels implemented
func (r *RegisterIdmmfr0Type) GetSharelvl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdmmfr0FieldSharelvlMask) >> RegisterIdmmfr0FieldSharelvlShift)
}

const (
	RegisterIdmmfr0FieldTcmShift = 16
	RegisterIdmmfr0FieldTcmMask  = 0xf0000
)

// GetTcm Indicates support for tightly coupled memories (TCMs)
func (r *RegisterIdmmfr0Type) GetTcm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdmmfr0FieldTcmMask) >> RegisterIdmmfr0FieldTcmShift)
}

const (
	RegisterIdmmfr0FieldAuxregShift = 20
	RegisterIdmmfr0FieldAuxregMask  = 0xf00000
)

// GetAuxreg Indicates support for Auxiliary Control Registers
func (r *RegisterIdmmfr0Type) GetAuxreg() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdmmfr0FieldAuxregMask) >> RegisterIdmmfr0FieldAuxregShift)
}

// RegisterIdmmfr1Type Provides information about the implemented memory model and memory management support
type RegisterIdmmfr1Type uint32

func (r *RegisterIdmmfr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdmmfr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdmmfr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdmmfr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdmmfr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterIdmmfr2Type Provides information about the implemented memory model and memory management support
type RegisterIdmmfr2Type uint32

func (r *RegisterIdmmfr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdmmfr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdmmfr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdmmfr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdmmfr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdmmfr2FieldWfistallShift = 24
	RegisterIdmmfr2FieldWfistallMask  = 0xf000000
)

// GetWfistall Indicates the support for Wait For Interrupt (WFI) stalling
func (r *RegisterIdmmfr2Type) GetWfistall() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdmmfr2FieldWfistallMask) >> RegisterIdmmfr2FieldWfistallShift)
}

// RegisterIdmmfr3Type Provides information about the implemented memory model and memory management support
type RegisterIdmmfr3Type uint32

func (r *RegisterIdmmfr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdmmfr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdmmfr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdmmfr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdmmfr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdmmfr3FieldCmaintvaShift = 0
	RegisterIdmmfr3FieldCmaintvaMask  = 0xf
)

// GetCmaintva Indicates the supported cache maintenance operations by address
func (r *RegisterIdmmfr3Type) GetCmaintva() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdmmfr3FieldCmaintvaMask) >> RegisterIdmmfr3FieldCmaintvaShift)
}

const (
	RegisterIdmmfr3FieldCmaintswShift = 4
	RegisterIdmmfr3FieldCmaintswMask  = 0xf0
)

// GetCmaintsw Indicates the supported cache maintenance operations by set/way
func (r *RegisterIdmmfr3Type) GetCmaintsw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdmmfr3FieldCmaintswMask) >> RegisterIdmmfr3FieldCmaintswShift)
}

const (
	RegisterIdmmfr3FieldBpmaintShift = 8
	RegisterIdmmfr3FieldBpmaintMask  = 0xf00
)

// GetBpmaint Indicates the supported branch predictor maintenance
func (r *RegisterIdmmfr3Type) GetBpmaint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdmmfr3FieldBpmaintMask) >> RegisterIdmmfr3FieldBpmaintShift)
}

// RegisterIdisar0Type Provides information about the instruction set implemented by the PE
type RegisterIdisar0Type uint32

func (r *RegisterIdisar0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdisar0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdisar0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdisar0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdisar0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdisar0FieldBitcountShift = 4
	RegisterIdisar0FieldBitcountMask  = 0xf0
)

// GetBitcount Indicates the supported bit count instructions
func (r *RegisterIdisar0Type) GetBitcount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar0FieldBitcountMask) >> RegisterIdisar0FieldBitcountShift)
}

const (
	RegisterIdisar0FieldBitfieldShift = 8
	RegisterIdisar0FieldBitfieldMask  = 0xf00
)

// GetBitfield Indicates the supported bit field instructions
func (r *RegisterIdisar0Type) GetBitfield() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar0FieldBitfieldMask) >> RegisterIdisar0FieldBitfieldShift)
}

const (
	RegisterIdisar0FieldCmpbranchShift = 12
	RegisterIdisar0FieldCmpbranchMask  = 0xf000
)

// GetCmpbranch Indicates the supported combined Compare and Branch instructions
func (r *RegisterIdisar0Type) GetCmpbranch() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar0FieldCmpbranchMask) >> RegisterIdisar0FieldCmpbranchShift)
}

const (
	RegisterIdisar0FieldCoprocShift = 16
	RegisterIdisar0FieldCoprocMask  = 0xf0000
)

// GetCoproc Indicates the supported Coprocessor instructions
func (r *RegisterIdisar0Type) GetCoproc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar0FieldCoprocMask) >> RegisterIdisar0FieldCoprocShift)
}

const (
	RegisterIdisar0FieldDebugShift = 20
	RegisterIdisar0FieldDebugMask  = 0xf00000
)

// GetDebug Indicates the implemented Debug instructions
func (r *RegisterIdisar0Type) GetDebug() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar0FieldDebugMask) >> RegisterIdisar0FieldDebugShift)
}

const (
	RegisterIdisar0FieldDivideShift = 24
	RegisterIdisar0FieldDivideMask  = 0xf000000
)

// GetDivide Indicates the supported Divide instructions
func (r *RegisterIdisar0Type) GetDivide() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar0FieldDivideMask) >> RegisterIdisar0FieldDivideShift)
}

// RegisterIdisar1Type Provides information about the instruction set implemented by the PE
type RegisterIdisar1Type uint32

func (r *RegisterIdisar1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdisar1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdisar1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdisar1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdisar1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdisar1FieldExtendShift = 12
	RegisterIdisar1FieldExtendMask  = 0xf000
)

// GetExtend Indicates the implemented Extend instructions
func (r *RegisterIdisar1Type) GetExtend() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar1FieldExtendMask) >> RegisterIdisar1FieldExtendShift)
}

const (
	RegisterIdisar1FieldIfthenShift = 16
	RegisterIdisar1FieldIfthenMask  = 0xf0000
)

// GetIfthen Indicates the implemented If-Then instructions
func (r *RegisterIdisar1Type) GetIfthen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar1FieldIfthenMask) >> RegisterIdisar1FieldIfthenShift)
}

const (
	RegisterIdisar1FieldImmediateShift = 20
	RegisterIdisar1FieldImmediateMask  = 0xf00000
)

// GetImmediate Indicates the implemented for data-processing instructions with long immediates
func (r *RegisterIdisar1Type) GetImmediate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar1FieldImmediateMask) >> RegisterIdisar1FieldImmediateShift)
}

const (
	RegisterIdisar1FieldInterworkShift = 24
	RegisterIdisar1FieldInterworkMask  = 0xf000000
)

// GetInterwork Indicates the implemented Interworking instructions
func (r *RegisterIdisar1Type) GetInterwork() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar1FieldInterworkMask) >> RegisterIdisar1FieldInterworkShift)
}

// RegisterIdisar2Type Provides information about the instruction set implemented by the PE
type RegisterIdisar2Type uint32

func (r *RegisterIdisar2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdisar2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdisar2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdisar2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdisar2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdisar2FieldLoadstoreShift = 0
	RegisterIdisar2FieldLoadstoreMask  = 0xf
)

// GetLoadstore Indicates the implemented additional load/store instructions
func (r *RegisterIdisar2Type) GetLoadstore() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar2FieldLoadstoreMask) >> RegisterIdisar2FieldLoadstoreShift)
}

const (
	RegisterIdisar2FieldMemhintShift = 4
	RegisterIdisar2FieldMemhintMask  = 0xf0
)

// GetMemhint Indicates the implemented Memory Hint instructions
func (r *RegisterIdisar2Type) GetMemhint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar2FieldMemhintMask) >> RegisterIdisar2FieldMemhintShift)
}

const (
	RegisterIdisar2FieldMultiaccessintShift = 8
	RegisterIdisar2FieldMultiaccessintMask  = 0xf00
)

// GetMultiaccessint Indicates the support for interruptible multi-access instructions
func (r *RegisterIdisar2Type) GetMultiaccessint() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar2FieldMultiaccessintMask) >> RegisterIdisar2FieldMultiaccessintShift)
}

const (
	RegisterIdisar2FieldMultShift = 12
	RegisterIdisar2FieldMultMask  = 0xf000
)

// GetMult Indicates the implemented additional Multiply instructions
func (r *RegisterIdisar2Type) GetMult() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar2FieldMultMask) >> RegisterIdisar2FieldMultShift)
}

const (
	RegisterIdisar2FieldMultsShift = 16
	RegisterIdisar2FieldMultsMask  = 0xf0000
)

// GetMults Indicates the implemented advanced signed Multiply instructions
func (r *RegisterIdisar2Type) GetMults() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar2FieldMultsMask) >> RegisterIdisar2FieldMultsShift)
}

const (
	RegisterIdisar2FieldMultuShift = 20
	RegisterIdisar2FieldMultuMask  = 0xf00000
)

// GetMultu Indicates the implemented advanced unsigned Multiply instructions
func (r *RegisterIdisar2Type) GetMultu() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar2FieldMultuMask) >> RegisterIdisar2FieldMultuShift)
}

const (
	RegisterIdisar2FieldReversalShift = 28
	RegisterIdisar2FieldReversalMask  = 0xf0000000
)

// GetReversal Indicates the implemented Reversal instructions
func (r *RegisterIdisar2Type) GetReversal() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar2FieldReversalMask) >> RegisterIdisar2FieldReversalShift)
}

// RegisterIdisar3Type Provides information about the instruction set implemented by the PE
type RegisterIdisar3Type uint32

func (r *RegisterIdisar3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdisar3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdisar3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdisar3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdisar3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdisar3FieldSaturateShift = 0
	RegisterIdisar3FieldSaturateMask  = 0xf
)

// GetSaturate Indicates the implemented saturating instructions
func (r *RegisterIdisar3Type) GetSaturate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar3FieldSaturateMask) >> RegisterIdisar3FieldSaturateShift)
}

const (
	RegisterIdisar3FieldSimdShift = 4
	RegisterIdisar3FieldSimdMask  = 0xf0
)

// GetSimd Indicates the implemented SIMD instructions
func (r *RegisterIdisar3Type) GetSimd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar3FieldSimdMask) >> RegisterIdisar3FieldSimdShift)
}

const (
	RegisterIdisar3FieldSvcShift = 8
	RegisterIdisar3FieldSvcMask  = 0xf00
)

// GetSvc Indicates the implemented SVC instructions
func (r *RegisterIdisar3Type) GetSvc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar3FieldSvcMask) >> RegisterIdisar3FieldSvcShift)
}

const (
	RegisterIdisar3FieldSynchprimShift = 12
	RegisterIdisar3FieldSynchprimMask  = 0xf000
)

// GetSynchprim Used in conjunction with ID_ISAR4.SynchPrim_frac to indicate the implemented Synchronization Primitive instructions
func (r *RegisterIdisar3Type) GetSynchprim() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar3FieldSynchprimMask) >> RegisterIdisar3FieldSynchprimShift)
}

const (
	RegisterIdisar3FieldTabbranchShift = 16
	RegisterIdisar3FieldTabbranchMask  = 0xf0000
)

// GetTabbranch Indicates the implemented Table Branch instructions
func (r *RegisterIdisar3Type) GetTabbranch() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar3FieldTabbranchMask) >> RegisterIdisar3FieldTabbranchShift)
}

const (
	RegisterIdisar3FieldT32copyShift = 20
	RegisterIdisar3FieldT32copyMask  = 0xf00000
)

// GetT32copy Indicates the support for T32 non flag-setting MOV instructions
func (r *RegisterIdisar3Type) GetT32copy() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar3FieldT32copyMask) >> RegisterIdisar3FieldT32copyShift)
}

const (
	RegisterIdisar3FieldTruenopShift = 24
	RegisterIdisar3FieldTruenopMask  = 0xf000000
)

// GetTruenop Indicates the implemented true NOP instructions
func (r *RegisterIdisar3Type) GetTruenop() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar3FieldTruenopMask) >> RegisterIdisar3FieldTruenopShift)
}

// RegisterIdisar4Type Provides information about the instruction set implemented by the PE
type RegisterIdisar4Type uint32

func (r *RegisterIdisar4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdisar4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdisar4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdisar4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdisar4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIdisar4FieldUnprivShift = 0
	RegisterIdisar4FieldUnprivMask  = 0xf
)

// GetUnpriv Indicates the implemented unprivileged instructions
func (r *RegisterIdisar4Type) GetUnpriv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar4FieldUnprivMask) >> RegisterIdisar4FieldUnprivShift)
}

const (
	RegisterIdisar4FieldWithshiftsShift = 4
	RegisterIdisar4FieldWithshiftsMask  = 0xf0
)

// GetWithshifts Indicates the support for writeback addressing modes
func (r *RegisterIdisar4Type) GetWithshifts() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar4FieldWithshiftsMask) >> RegisterIdisar4FieldWithshiftsShift)
}

const (
	RegisterIdisar4FieldWritebackShift = 8
	RegisterIdisar4FieldWritebackMask  = 0xf00
)

// GetWriteback Indicates the support for writeback addressing modes
func (r *RegisterIdisar4Type) GetWriteback() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar4FieldWritebackMask) >> RegisterIdisar4FieldWritebackShift)
}

const (
	RegisterIdisar4FieldBarrierShift = 16
	RegisterIdisar4FieldBarrierMask  = 0xf0000
)

// GetBarrier Indicates the implemented Barrier instructions
func (r *RegisterIdisar4Type) GetBarrier() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar4FieldBarrierMask) >> RegisterIdisar4FieldBarrierShift)
}

const (
	RegisterIdisar4FieldSyncprimfracShift = 20
	RegisterIdisar4FieldSyncprimfracMask  = 0xf00000
)

// GetSyncprimfrac Used in conjunction with ID_ISAR3.SynchPrim to indicate the implemented Synchronization Primitive instructions
func (r *RegisterIdisar4Type) GetSyncprimfrac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar4FieldSyncprimfracMask) >> RegisterIdisar4FieldSyncprimfracShift)
}

const (
	RegisterIdisar4FieldPsrmShift = 24
	RegisterIdisar4FieldPsrmMask  = 0xf000000
)

// GetPsrm Indicates the implemented M profile instructions to modify the PSRs
func (r *RegisterIdisar4Type) GetPsrm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIdisar4FieldPsrmMask) >> RegisterIdisar4FieldPsrmShift)
}

// RegisterIdisar5Type Provides information about the instruction set implemented by the PE
type RegisterIdisar5Type uint32

func (r *RegisterIdisar5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIdisar5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIdisar5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIdisar5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIdisar5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterCtrType Provides information about the architecture of the caches. CTR is RES0 if CLIDR is zero.
type RegisterCtrType uint32

func (r *RegisterCtrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrFieldIminlineShift = 0
	RegisterCtrFieldIminlineMask  = 0xf
)

// GetIminline Log2 of the number of words in the smallest cache line of all the instruction caches that are controlled by the PE
func (r *RegisterCtrType) GetIminline() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldIminlineMask) >> RegisterCtrFieldIminlineShift)
}

const (
	RegisterCtrFieldRes11Shift = 14
	RegisterCtrFieldRes11Mask  = 0xc000
)

// GetRes11 Reserved, RES1
func (r *RegisterCtrType) GetRes11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldRes11Mask) >> RegisterCtrFieldRes11Shift)
}

const (
	RegisterCtrFieldDminlineShift = 16
	RegisterCtrFieldDminlineMask  = 0xf0000
)

// GetDminline Log2 of the number of words in the smallest cache line of all the data caches and unified caches that are controlled by the PE
func (r *RegisterCtrType) GetDminline() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldDminlineMask) >> RegisterCtrFieldDminlineShift)
}

const (
	RegisterCtrFieldErgShift = 20
	RegisterCtrFieldErgMask  = 0xf00000
)

// GetErg Log2 of the number of words of the maximum size of the reservation granule that has been implemented for the Load-Exclusive and Store-Exclusive instructions
func (r *RegisterCtrType) GetErg() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldErgMask) >> RegisterCtrFieldErgShift)
}

const (
	RegisterCtrFieldCwgShift = 24
	RegisterCtrFieldCwgMask  = 0xf000000
)

// GetCwg Log2 of the number of words of the maximum size of memory that can be overwritten as a result of the eviction of a cache entry that has had a memory location in it modified
func (r *RegisterCtrType) GetCwg() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldCwgMask) >> RegisterCtrFieldCwgShift)
}

const (
	RegisterCtrFieldRes1Shift = 31
	RegisterCtrFieldRes1Mask  = 0x80000000
)

// GetRes1 Reserved, RES1
func (r *RegisterCtrType) GetRes1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrFieldRes1Mask) != 0
}

// RegisterCpacrType Specifies the access privileges for coprocessors and the FP Extension
type RegisterCpacrType uint32

func (r *RegisterCpacrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpacrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpacrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpacrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpacrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpacrFieldCp0Shift = 0
	RegisterCpacrFieldCp0Mask  = 0x3
)

// GetCp0 Controls access privileges for coprocessor 0
func (r *RegisterCpacrType) GetCp0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpacrFieldCp0Mask) >> RegisterCpacrFieldCp0Shift)
}

// SetCp0 Controls access privileges for coprocessor 0
func (r *RegisterCpacrType) SetCp0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpacrFieldCp0Mask)|(uint32(value)<<RegisterCpacrFieldCp0Shift))
}

const (
	RegisterCpacrFieldCp1Shift = 2
	RegisterCpacrFieldCp1Mask  = 0xc
)

// GetCp1 Controls access privileges for coprocessor 1
func (r *RegisterCpacrType) GetCp1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpacrFieldCp1Mask) >> RegisterCpacrFieldCp1Shift)
}

// SetCp1 Controls access privileges for coprocessor 1
func (r *RegisterCpacrType) SetCp1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpacrFieldCp1Mask)|(uint32(value)<<RegisterCpacrFieldCp1Shift))
}

const (
	RegisterCpacrFieldCp2Shift = 4
	RegisterCpacrFieldCp2Mask  = 0x30
)

// GetCp2 Controls access privileges for coprocessor 2
func (r *RegisterCpacrType) GetCp2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpacrFieldCp2Mask) >> RegisterCpacrFieldCp2Shift)
}

// SetCp2 Controls access privileges for coprocessor 2
func (r *RegisterCpacrType) SetCp2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpacrFieldCp2Mask)|(uint32(value)<<RegisterCpacrFieldCp2Shift))
}

const (
	RegisterCpacrFieldCp3Shift = 6
	RegisterCpacrFieldCp3Mask  = 0xc0
)

// GetCp3 Controls access privileges for coprocessor 3
func (r *RegisterCpacrType) GetCp3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpacrFieldCp3Mask) >> RegisterCpacrFieldCp3Shift)
}

// SetCp3 Controls access privileges for coprocessor 3
func (r *RegisterCpacrType) SetCp3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpacrFieldCp3Mask)|(uint32(value)<<RegisterCpacrFieldCp3Shift))
}

const (
	RegisterCpacrFieldCp4Shift = 8
	RegisterCpacrFieldCp4Mask  = 0x300
)

// GetCp4 Controls access privileges for coprocessor 4
func (r *RegisterCpacrType) GetCp4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpacrFieldCp4Mask) >> RegisterCpacrFieldCp4Shift)
}

// SetCp4 Controls access privileges for coprocessor 4
func (r *RegisterCpacrType) SetCp4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpacrFieldCp4Mask)|(uint32(value)<<RegisterCpacrFieldCp4Shift))
}

const (
	RegisterCpacrFieldCp5Shift = 10
	RegisterCpacrFieldCp5Mask  = 0xc00
)

// GetCp5 Controls access privileges for coprocessor 5
func (r *RegisterCpacrType) GetCp5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpacrFieldCp5Mask) >> RegisterCpacrFieldCp5Shift)
}

// SetCp5 Controls access privileges for coprocessor 5
func (r *RegisterCpacrType) SetCp5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpacrFieldCp5Mask)|(uint32(value)<<RegisterCpacrFieldCp5Shift))
}

const (
	RegisterCpacrFieldCp6Shift = 12
	RegisterCpacrFieldCp6Mask  = 0x3000
)

// GetCp6 Controls access privileges for coprocessor 6
func (r *RegisterCpacrType) GetCp6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpacrFieldCp6Mask) >> RegisterCpacrFieldCp6Shift)
}

// SetCp6 Controls access privileges for coprocessor 6
func (r *RegisterCpacrType) SetCp6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpacrFieldCp6Mask)|(uint32(value)<<RegisterCpacrFieldCp6Shift))
}

const (
	RegisterCpacrFieldCp7Shift = 14
	RegisterCpacrFieldCp7Mask  = 0xc000
)

// GetCp7 Controls access privileges for coprocessor 7
func (r *RegisterCpacrType) GetCp7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpacrFieldCp7Mask) >> RegisterCpacrFieldCp7Shift)
}

// SetCp7 Controls access privileges for coprocessor 7
func (r *RegisterCpacrType) SetCp7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpacrFieldCp7Mask)|(uint32(value)<<RegisterCpacrFieldCp7Shift))
}

const (
	RegisterCpacrFieldCp10Shift = 20
	RegisterCpacrFieldCp10Mask  = 0x300000
)

// GetCp10 Defines the access rights for the floating-point functionality
func (r *RegisterCpacrType) GetCp10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpacrFieldCp10Mask) >> RegisterCpacrFieldCp10Shift)
}

// SetCp10 Defines the access rights for the floating-point functionality
func (r *RegisterCpacrType) SetCp10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpacrFieldCp10Mask)|(uint32(value)<<RegisterCpacrFieldCp10Shift))
}

const (
	RegisterCpacrFieldCp11Shift = 22
	RegisterCpacrFieldCp11Mask  = 0xc00000
)

// GetCp11 The value in this field is ignored. If the implementation does not include the FP Extension, this field is RAZ/WI. If the value of this bit is not programmed to the same value as the CP10 field, then the value is UNKNOWN
func (r *RegisterCpacrType) GetCp11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpacrFieldCp11Mask) >> RegisterCpacrFieldCp11Shift)
}

// SetCp11 The value in this field is ignored. If the implementation does not include the FP Extension, this field is RAZ/WI. If the value of this bit is not programmed to the same value as the CP10 field, then the value is UNKNOWN
func (r *RegisterCpacrType) SetCp11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpacrFieldCp11Mask)|(uint32(value)<<RegisterCpacrFieldCp11Shift))
}

// RegisterNsacrType Defines the Non-secure access permissions for both the FP Extension and coprocessors CP0 to CP7
type RegisterNsacrType uint32

func (r *RegisterNsacrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNsacrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNsacrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNsacrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNsacrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNsacrFieldCp0Shift = 0
	RegisterNsacrFieldCp0Mask  = 0x1
)

// GetCp0 Enables Non-secure access to coprocessor CP0
func (r *RegisterNsacrType) GetCp0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNsacrFieldCp0Mask) != 0
}

// SetCp0 Enables Non-secure access to coprocessor CP0
func (r *RegisterNsacrType) SetCp0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNsacrFieldCp0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNsacrFieldCp0Mask)
	}
}

const (
	RegisterNsacrFieldCp1Shift = 1
	RegisterNsacrFieldCp1Mask  = 0x2
)

// GetCp1 Enables Non-secure access to coprocessor CP1
func (r *RegisterNsacrType) GetCp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNsacrFieldCp1Mask) != 0
}

// SetCp1 Enables Non-secure access to coprocessor CP1
func (r *RegisterNsacrType) SetCp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNsacrFieldCp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNsacrFieldCp1Mask)
	}
}

const (
	RegisterNsacrFieldCp2Shift = 2
	RegisterNsacrFieldCp2Mask  = 0x4
)

// GetCp2 Enables Non-secure access to coprocessor CP2
func (r *RegisterNsacrType) GetCp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNsacrFieldCp2Mask) != 0
}

// SetCp2 Enables Non-secure access to coprocessor CP2
func (r *RegisterNsacrType) SetCp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNsacrFieldCp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNsacrFieldCp2Mask)
	}
}

const (
	RegisterNsacrFieldCp3Shift = 3
	RegisterNsacrFieldCp3Mask  = 0x8
)

// GetCp3 Enables Non-secure access to coprocessor CP3
func (r *RegisterNsacrType) GetCp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNsacrFieldCp3Mask) != 0
}

// SetCp3 Enables Non-secure access to coprocessor CP3
func (r *RegisterNsacrType) SetCp3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNsacrFieldCp3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNsacrFieldCp3Mask)
	}
}

const (
	RegisterNsacrFieldCp4Shift = 4
	RegisterNsacrFieldCp4Mask  = 0x10
)

// GetCp4 Enables Non-secure access to coprocessor CP4
func (r *RegisterNsacrType) GetCp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNsacrFieldCp4Mask) != 0
}

// SetCp4 Enables Non-secure access to coprocessor CP4
func (r *RegisterNsacrType) SetCp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNsacrFieldCp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNsacrFieldCp4Mask)
	}
}

const (
	RegisterNsacrFieldCp5Shift = 5
	RegisterNsacrFieldCp5Mask  = 0x20
)

// GetCp5 Enables Non-secure access to coprocessor CP5
func (r *RegisterNsacrType) GetCp5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNsacrFieldCp5Mask) != 0
}

// SetCp5 Enables Non-secure access to coprocessor CP5
func (r *RegisterNsacrType) SetCp5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNsacrFieldCp5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNsacrFieldCp5Mask)
	}
}

const (
	RegisterNsacrFieldCp6Shift = 6
	RegisterNsacrFieldCp6Mask  = 0x40
)

// GetCp6 Enables Non-secure access to coprocessor CP6
func (r *RegisterNsacrType) GetCp6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNsacrFieldCp6Mask) != 0
}

// SetCp6 Enables Non-secure access to coprocessor CP6
func (r *RegisterNsacrType) SetCp6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNsacrFieldCp6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNsacrFieldCp6Mask)
	}
}

const (
	RegisterNsacrFieldCp7Shift = 7
	RegisterNsacrFieldCp7Mask  = 0x80
)

// GetCp7 Enables Non-secure access to coprocessor CP7
func (r *RegisterNsacrType) GetCp7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNsacrFieldCp7Mask) != 0
}

// SetCp7 Enables Non-secure access to coprocessor CP7
func (r *RegisterNsacrType) SetCp7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNsacrFieldCp7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNsacrFieldCp7Mask)
	}
}

const (
	RegisterNsacrFieldCp10Shift = 10
	RegisterNsacrFieldCp10Mask  = 0x400
)

// GetCp10 Enables Non-secure access to the Floating-point Extension
func (r *RegisterNsacrType) GetCp10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNsacrFieldCp10Mask) != 0
}

// SetCp10 Enables Non-secure access to the Floating-point Extension
func (r *RegisterNsacrType) SetCp10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNsacrFieldCp10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNsacrFieldCp10Mask)
	}
}

const (
	RegisterNsacrFieldCp11Shift = 11
	RegisterNsacrFieldCp11Mask  = 0x800
)

// GetCp11 Enables Non-secure access to the Floating-point Extension
func (r *RegisterNsacrType) GetCp11() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNsacrFieldCp11Mask) != 0
}

// SetCp11 Enables Non-secure access to the Floating-point Extension
func (r *RegisterNsacrType) SetCp11(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNsacrFieldCp11Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNsacrFieldCp11Mask)
	}
}

// RegisterMputypeType The MPU Type Register indicates how many regions the MPU `FTSSS supports
type RegisterMputypeType uint32

func (r *RegisterMputypeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMputypeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMputypeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMputypeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMputypeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMputypeFieldSeparateShift = 0
	RegisterMputypeFieldSeparateMask  = 0x1
)

// GetSeparate Indicates support for separate instructions and data address regions
func (r *RegisterMputypeType) GetSeparate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMputypeFieldSeparateMask) != 0
}

const (
	RegisterMputypeFieldDregionShift = 8
	RegisterMputypeFieldDregionMask  = 0xff00
)

// GetDregion Number of regions supported by the MPU
func (r *RegisterMputypeType) GetDregion() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMputypeFieldDregionMask) >> RegisterMputypeFieldDregionShift)
}

// RegisterMpuctrlType Enables the MPU and, when the MPU is enabled, controls whether the default memory map is enabled as a background region for privileged accesses, and whether the MPU is enabled for HardFaults, NMIs, and exception handlers when FAULTMASK is set to 1
type RegisterMpuctrlType uint32

func (r *RegisterMpuctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMpuctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMpuctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMpuctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMpuctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMpuctrlFieldEnableShift = 0
	RegisterMpuctrlFieldEnableMask  = 0x1
)

// GetEnable Enables the MPU
func (r *RegisterMpuctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMpuctrlFieldEnableMask) != 0
}

// SetEnable Enables the MPU
func (r *RegisterMpuctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMpuctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMpuctrlFieldEnableMask)
	}
}

const (
	RegisterMpuctrlFieldHfnmienaShift = 1
	RegisterMpuctrlFieldHfnmienaMask  = 0x2
)

// GetHfnmiena Controls whether handlers executing with priority less than 0 access memory with the MPU enabled or disabled. This applies to HardFaults, NMIs, and exception handlers when FAULTMASK is set to 1
func (r *RegisterMpuctrlType) GetHfnmiena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMpuctrlFieldHfnmienaMask) != 0
}

// SetHfnmiena Controls whether handlers executing with priority less than 0 access memory with the MPU enabled or disabled. This applies to HardFaults, NMIs, and exception handlers when FAULTMASK is set to 1
func (r *RegisterMpuctrlType) SetHfnmiena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMpuctrlFieldHfnmienaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMpuctrlFieldHfnmienaMask)
	}
}

const (
	RegisterMpuctrlFieldPrivdefenaShift = 2
	RegisterMpuctrlFieldPrivdefenaMask  = 0x4
)

// GetPrivdefena Controls whether the default memory map is enabled for privileged software
func (r *RegisterMpuctrlType) GetPrivdefena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMpuctrlFieldPrivdefenaMask) != 0
}

// SetPrivdefena Controls whether the default memory map is enabled for privileged software
func (r *RegisterMpuctrlType) SetPrivdefena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMpuctrlFieldPrivdefenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMpuctrlFieldPrivdefenaMask)
	}
}

// RegisterMpurnrType Selects the region currently accessed by MPU_RBAR and MPU_RLAR
type RegisterMpurnrType uint32

func (r *RegisterMpurnrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMpurnrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMpurnrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMpurnrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMpurnrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMpurnrFieldRegionShift = 0
	RegisterMpurnrFieldRegionMask  = 0x7
)

// GetRegion Indicates the memory region accessed by MPU_RBAR and MPU_RLAR
func (r *RegisterMpurnrType) GetRegion() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpurnrFieldRegionMask) >> RegisterMpurnrFieldRegionShift)
}

// SetRegion Indicates the memory region accessed by MPU_RBAR and MPU_RLAR
func (r *RegisterMpurnrType) SetRegion(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurnrFieldRegionMask)|(uint32(value)<<RegisterMpurnrFieldRegionShift))
}

// RegisterMpurbarType Provides indirect read and write access to the base address of the currently selected MPU region `FTSSS
type RegisterMpurbarType uint32

func (r *RegisterMpurbarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMpurbarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMpurbarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMpurbarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMpurbarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMpurbarFieldXnShift = 0
	RegisterMpurbarFieldXnMask  = 0x1
)

// GetXn Defines whether code can be executed from this region
func (r *RegisterMpurbarType) GetXn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMpurbarFieldXnMask) != 0
}

// SetXn Defines whether code can be executed from this region
func (r *RegisterMpurbarType) SetXn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMpurbarFieldXnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMpurbarFieldXnMask)
	}
}

const (
	RegisterMpurbarFieldApShift = 1
	RegisterMpurbarFieldApMask  = 0x6
)

// GetAp Defines the access permissions for this region
func (r *RegisterMpurbarType) GetAp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpurbarFieldApMask) >> RegisterMpurbarFieldApShift)
}

// SetAp Defines the access permissions for this region
func (r *RegisterMpurbarType) SetAp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurbarFieldApMask)|(uint32(value)<<RegisterMpurbarFieldApShift))
}

const (
	RegisterMpurbarFieldShShift = 3
	RegisterMpurbarFieldShMask  = 0x18
)

// GetSh Defines the Shareability domain of this region for Normal memory
func (r *RegisterMpurbarType) GetSh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpurbarFieldShMask) >> RegisterMpurbarFieldShShift)
}

// SetSh Defines the Shareability domain of this region for Normal memory
func (r *RegisterMpurbarType) SetSh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurbarFieldShMask)|(uint32(value)<<RegisterMpurbarFieldShShift))
}

const (
	RegisterMpurbarFieldBaseShift = 5
	RegisterMpurbarFieldBaseMask  = 0xffffffe0
)

// GetBase Contains bits [31:5] of the lower inclusive limit of the selected MPU memory region. This value is zero extended to provide the base address to be checked against
func (r *RegisterMpurbarType) GetBase() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMpurbarFieldBaseMask) >> RegisterMpurbarFieldBaseShift)
}

// SetBase Contains bits [31:5] of the lower inclusive limit of the selected MPU memory region. This value is zero extended to provide the base address to be checked against
func (r *RegisterMpurbarType) SetBase(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurbarFieldBaseMask)|(uint32(value)<<RegisterMpurbarFieldBaseShift))
}

// RegisterMpurlarType Provides indirect read and write access to the limit address of the currently selected MPU region `FTSSS
type RegisterMpurlarType uint32

func (r *RegisterMpurlarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMpurlarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMpurlarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMpurlarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMpurlarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMpurlarFieldEnShift = 0
	RegisterMpurlarFieldEnMask  = 0x1
)

// GetEn Region enable
func (r *RegisterMpurlarType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMpurlarFieldEnMask) != 0
}

// SetEn Region enable
func (r *RegisterMpurlarType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMpurlarFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMpurlarFieldEnMask)
	}
}

const (
	RegisterMpurlarFieldAttrindxShift = 1
	RegisterMpurlarFieldAttrindxMask  = 0xe
)

// GetAttrindx Associates a set of attributes in the MPU_MAIR0 and MPU_MAIR1 fields
func (r *RegisterMpurlarType) GetAttrindx() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpurlarFieldAttrindxMask) >> RegisterMpurlarFieldAttrindxShift)
}

// SetAttrindx Associates a set of attributes in the MPU_MAIR0 and MPU_MAIR1 fields
func (r *RegisterMpurlarType) SetAttrindx(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurlarFieldAttrindxMask)|(uint32(value)<<RegisterMpurlarFieldAttrindxShift))
}

const (
	RegisterMpurlarFieldLimitShift = 5
	RegisterMpurlarFieldLimitMask  = 0xffffffe0
)

// GetLimit Contains bits [31:5] of the upper inclusive limit of the selected MPU memory region. This value is postfixed with 0x1F to provide the limit address to be checked against
func (r *RegisterMpurlarType) GetLimit() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMpurlarFieldLimitMask) >> RegisterMpurlarFieldLimitShift)
}

// SetLimit Contains bits [31:5] of the upper inclusive limit of the selected MPU memory region. This value is postfixed with 0x1F to provide the limit address to be checked against
func (r *RegisterMpurlarType) SetLimit(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurlarFieldLimitMask)|(uint32(value)<<RegisterMpurlarFieldLimitShift))
}

// RegisterMpurbara1Type Provides indirect read and write access to the base address of the MPU region selected by MPU_RNR[7:2]:(1[1:0]) `FTSSS
type RegisterMpurbara1Type uint32

func (r *RegisterMpurbara1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMpurbara1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMpurbara1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMpurbara1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMpurbara1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMpurbara1FieldXnShift = 0
	RegisterMpurbara1FieldXnMask  = 0x1
)

// GetXn Defines whether code can be executed from this region
func (r *RegisterMpurbara1Type) GetXn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMpurbara1FieldXnMask) != 0
}

// SetXn Defines whether code can be executed from this region
func (r *RegisterMpurbara1Type) SetXn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMpurbara1FieldXnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMpurbara1FieldXnMask)
	}
}

const (
	RegisterMpurbara1FieldApShift = 1
	RegisterMpurbara1FieldApMask  = 0x6
)

// GetAp Defines the access permissions for this region
func (r *RegisterMpurbara1Type) GetAp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpurbara1FieldApMask) >> RegisterMpurbara1FieldApShift)
}

// SetAp Defines the access permissions for this region
func (r *RegisterMpurbara1Type) SetAp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurbara1FieldApMask)|(uint32(value)<<RegisterMpurbara1FieldApShift))
}

const (
	RegisterMpurbara1FieldShShift = 3
	RegisterMpurbara1FieldShMask  = 0x18
)

// GetSh Defines the Shareability domain of this region for Normal memory
func (r *RegisterMpurbara1Type) GetSh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpurbara1FieldShMask) >> RegisterMpurbara1FieldShShift)
}

// SetSh Defines the Shareability domain of this region for Normal memory
func (r *RegisterMpurbara1Type) SetSh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurbara1FieldShMask)|(uint32(value)<<RegisterMpurbara1FieldShShift))
}

const (
	RegisterMpurbara1FieldBaseShift = 5
	RegisterMpurbara1FieldBaseMask  = 0xffffffe0
)

// GetBase Contains bits [31:5] of the lower inclusive limit of the selected MPU memory region. This value is zero extended to provide the base address to be checked against
func (r *RegisterMpurbara1Type) GetBase() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMpurbara1FieldBaseMask) >> RegisterMpurbara1FieldBaseShift)
}

// SetBase Contains bits [31:5] of the lower inclusive limit of the selected MPU memory region. This value is zero extended to provide the base address to be checked against
func (r *RegisterMpurbara1Type) SetBase(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurbara1FieldBaseMask)|(uint32(value)<<RegisterMpurbara1FieldBaseShift))
}

// RegisterMpurlara1Type Provides indirect read and write access to the limit address of the currently selected MPU region selected by MPU_RNR[7:2]:(1[1:0]) `FTSSS
type RegisterMpurlara1Type uint32

func (r *RegisterMpurlara1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMpurlara1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMpurlara1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMpurlara1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMpurlara1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMpurlara1FieldEnShift = 0
	RegisterMpurlara1FieldEnMask  = 0x1
)

// GetEn Region enable
func (r *RegisterMpurlara1Type) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMpurlara1FieldEnMask) != 0
}

// SetEn Region enable
func (r *RegisterMpurlara1Type) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMpurlara1FieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMpurlara1FieldEnMask)
	}
}

const (
	RegisterMpurlara1FieldAttrindxShift = 1
	RegisterMpurlara1FieldAttrindxMask  = 0xe
)

// GetAttrindx Associates a set of attributes in the MPU_MAIR0 and MPU_MAIR1 fields
func (r *RegisterMpurlara1Type) GetAttrindx() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpurlara1FieldAttrindxMask) >> RegisterMpurlara1FieldAttrindxShift)
}

// SetAttrindx Associates a set of attributes in the MPU_MAIR0 and MPU_MAIR1 fields
func (r *RegisterMpurlara1Type) SetAttrindx(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurlara1FieldAttrindxMask)|(uint32(value)<<RegisterMpurlara1FieldAttrindxShift))
}

const (
	RegisterMpurlara1FieldLimitShift = 5
	RegisterMpurlara1FieldLimitMask  = 0xffffffe0
)

// GetLimit Contains bits [31:5] of the upper inclusive limit of the selected MPU memory region. This value is postfixed with 0x1F to provide the limit address to be checked against
func (r *RegisterMpurlara1Type) GetLimit() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMpurlara1FieldLimitMask) >> RegisterMpurlara1FieldLimitShift)
}

// SetLimit Contains bits [31:5] of the upper inclusive limit of the selected MPU memory region. This value is postfixed with 0x1F to provide the limit address to be checked against
func (r *RegisterMpurlara1Type) SetLimit(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurlara1FieldLimitMask)|(uint32(value)<<RegisterMpurlara1FieldLimitShift))
}

// RegisterMpurbara2Type Provides indirect read and write access to the base address of the MPU region selected by MPU_RNR[7:2]:(2[1:0]) `FTSSS
type RegisterMpurbara2Type uint32

func (r *RegisterMpurbara2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMpurbara2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMpurbara2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMpurbara2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMpurbara2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMpurbara2FieldXnShift = 0
	RegisterMpurbara2FieldXnMask  = 0x1
)

// GetXn Defines whether code can be executed from this region
func (r *RegisterMpurbara2Type) GetXn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMpurbara2FieldXnMask) != 0
}

// SetXn Defines whether code can be executed from this region
func (r *RegisterMpurbara2Type) SetXn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMpurbara2FieldXnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMpurbara2FieldXnMask)
	}
}

const (
	RegisterMpurbara2FieldApShift = 1
	RegisterMpurbara2FieldApMask  = 0x6
)

// GetAp Defines the access permissions for this region
func (r *RegisterMpurbara2Type) GetAp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpurbara2FieldApMask) >> RegisterMpurbara2FieldApShift)
}

// SetAp Defines the access permissions for this region
func (r *RegisterMpurbara2Type) SetAp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurbara2FieldApMask)|(uint32(value)<<RegisterMpurbara2FieldApShift))
}

const (
	RegisterMpurbara2FieldShShift = 3
	RegisterMpurbara2FieldShMask  = 0x18
)

// GetSh Defines the Shareability domain of this region for Normal memory
func (r *RegisterMpurbara2Type) GetSh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpurbara2FieldShMask) >> RegisterMpurbara2FieldShShift)
}

// SetSh Defines the Shareability domain of this region for Normal memory
func (r *RegisterMpurbara2Type) SetSh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurbara2FieldShMask)|(uint32(value)<<RegisterMpurbara2FieldShShift))
}

const (
	RegisterMpurbara2FieldBaseShift = 5
	RegisterMpurbara2FieldBaseMask  = 0xffffffe0
)

// GetBase Contains bits [31:5] of the lower inclusive limit of the selected MPU memory region. This value is zero extended to provide the base address to be checked against
func (r *RegisterMpurbara2Type) GetBase() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMpurbara2FieldBaseMask) >> RegisterMpurbara2FieldBaseShift)
}

// SetBase Contains bits [31:5] of the lower inclusive limit of the selected MPU memory region. This value is zero extended to provide the base address to be checked against
func (r *RegisterMpurbara2Type) SetBase(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurbara2FieldBaseMask)|(uint32(value)<<RegisterMpurbara2FieldBaseShift))
}

// RegisterMpurlara2Type Provides indirect read and write access to the limit address of the currently selected MPU region selected by MPU_RNR[7:2]:(2[1:0]) `FTSSS
type RegisterMpurlara2Type uint32

func (r *RegisterMpurlara2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMpurlara2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMpurlara2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMpurlara2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMpurlara2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMpurlara2FieldEnShift = 0
	RegisterMpurlara2FieldEnMask  = 0x1
)

// GetEn Region enable
func (r *RegisterMpurlara2Type) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMpurlara2FieldEnMask) != 0
}

// SetEn Region enable
func (r *RegisterMpurlara2Type) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMpurlara2FieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMpurlara2FieldEnMask)
	}
}

const (
	RegisterMpurlara2FieldAttrindxShift = 1
	RegisterMpurlara2FieldAttrindxMask  = 0xe
)

// GetAttrindx Associates a set of attributes in the MPU_MAIR0 and MPU_MAIR1 fields
func (r *RegisterMpurlara2Type) GetAttrindx() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpurlara2FieldAttrindxMask) >> RegisterMpurlara2FieldAttrindxShift)
}

// SetAttrindx Associates a set of attributes in the MPU_MAIR0 and MPU_MAIR1 fields
func (r *RegisterMpurlara2Type) SetAttrindx(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurlara2FieldAttrindxMask)|(uint32(value)<<RegisterMpurlara2FieldAttrindxShift))
}

const (
	RegisterMpurlara2FieldLimitShift = 5
	RegisterMpurlara2FieldLimitMask  = 0xffffffe0
)

// GetLimit Contains bits [31:5] of the upper inclusive limit of the selected MPU memory region. This value is postfixed with 0x1F to provide the limit address to be checked against
func (r *RegisterMpurlara2Type) GetLimit() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMpurlara2FieldLimitMask) >> RegisterMpurlara2FieldLimitShift)
}

// SetLimit Contains bits [31:5] of the upper inclusive limit of the selected MPU memory region. This value is postfixed with 0x1F to provide the limit address to be checked against
func (r *RegisterMpurlara2Type) SetLimit(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurlara2FieldLimitMask)|(uint32(value)<<RegisterMpurlara2FieldLimitShift))
}

// RegisterMpurbara3Type Provides indirect read and write access to the base address of the MPU region selected by MPU_RNR[7:2]:(3[1:0]) `FTSSS
type RegisterMpurbara3Type uint32

func (r *RegisterMpurbara3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMpurbara3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMpurbara3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMpurbara3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMpurbara3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMpurbara3FieldXnShift = 0
	RegisterMpurbara3FieldXnMask  = 0x1
)

// GetXn Defines whether code can be executed from this region
func (r *RegisterMpurbara3Type) GetXn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMpurbara3FieldXnMask) != 0
}

// SetXn Defines whether code can be executed from this region
func (r *RegisterMpurbara3Type) SetXn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMpurbara3FieldXnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMpurbara3FieldXnMask)
	}
}

const (
	RegisterMpurbara3FieldApShift = 1
	RegisterMpurbara3FieldApMask  = 0x6
)

// GetAp Defines the access permissions for this region
func (r *RegisterMpurbara3Type) GetAp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpurbara3FieldApMask) >> RegisterMpurbara3FieldApShift)
}

// SetAp Defines the access permissions for this region
func (r *RegisterMpurbara3Type) SetAp(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurbara3FieldApMask)|(uint32(value)<<RegisterMpurbara3FieldApShift))
}

const (
	RegisterMpurbara3FieldShShift = 3
	RegisterMpurbara3FieldShMask  = 0x18
)

// GetSh Defines the Shareability domain of this region for Normal memory
func (r *RegisterMpurbara3Type) GetSh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpurbara3FieldShMask) >> RegisterMpurbara3FieldShShift)
}

// SetSh Defines the Shareability domain of this region for Normal memory
func (r *RegisterMpurbara3Type) SetSh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurbara3FieldShMask)|(uint32(value)<<RegisterMpurbara3FieldShShift))
}

const (
	RegisterMpurbara3FieldBaseShift = 5
	RegisterMpurbara3FieldBaseMask  = 0xffffffe0
)

// GetBase Contains bits [31:5] of the lower inclusive limit of the selected MPU memory region. This value is zero extended to provide the base address to be checked against
func (r *RegisterMpurbara3Type) GetBase() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMpurbara3FieldBaseMask) >> RegisterMpurbara3FieldBaseShift)
}

// SetBase Contains bits [31:5] of the lower inclusive limit of the selected MPU memory region. This value is zero extended to provide the base address to be checked against
func (r *RegisterMpurbara3Type) SetBase(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurbara3FieldBaseMask)|(uint32(value)<<RegisterMpurbara3FieldBaseShift))
}

// RegisterMpurlara3Type Provides indirect read and write access to the limit address of the currently selected MPU region selected by MPU_RNR[7:2]:(3[1:0]) `FTSSS
type RegisterMpurlara3Type uint32

func (r *RegisterMpurlara3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMpurlara3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMpurlara3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMpurlara3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMpurlara3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMpurlara3FieldEnShift = 0
	RegisterMpurlara3FieldEnMask  = 0x1
)

// GetEn Region enable
func (r *RegisterMpurlara3Type) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMpurlara3FieldEnMask) != 0
}

// SetEn Region enable
func (r *RegisterMpurlara3Type) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMpurlara3FieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMpurlara3FieldEnMask)
	}
}

const (
	RegisterMpurlara3FieldAttrindxShift = 1
	RegisterMpurlara3FieldAttrindxMask  = 0xe
)

// GetAttrindx Associates a set of attributes in the MPU_MAIR0 and MPU_MAIR1 fields
func (r *RegisterMpurlara3Type) GetAttrindx() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpurlara3FieldAttrindxMask) >> RegisterMpurlara3FieldAttrindxShift)
}

// SetAttrindx Associates a set of attributes in the MPU_MAIR0 and MPU_MAIR1 fields
func (r *RegisterMpurlara3Type) SetAttrindx(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurlara3FieldAttrindxMask)|(uint32(value)<<RegisterMpurlara3FieldAttrindxShift))
}

const (
	RegisterMpurlara3FieldLimitShift = 5
	RegisterMpurlara3FieldLimitMask  = 0xffffffe0
)

// GetLimit Contains bits [31:5] of the upper inclusive limit of the selected MPU memory region. This value is postfixed with 0x1F to provide the limit address to be checked against
func (r *RegisterMpurlara3Type) GetLimit() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMpurlara3FieldLimitMask) >> RegisterMpurlara3FieldLimitShift)
}

// SetLimit Contains bits [31:5] of the upper inclusive limit of the selected MPU memory region. This value is postfixed with 0x1F to provide the limit address to be checked against
func (r *RegisterMpurlara3Type) SetLimit(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpurlara3FieldLimitMask)|(uint32(value)<<RegisterMpurlara3FieldLimitShift))
}

// RegisterMpumair0Type Along with MPU_MAIR1, provides the memory attribute encodings corresponding to the AttrIndex values
type RegisterMpumair0Type uint32

func (r *RegisterMpumair0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMpumair0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMpumair0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMpumair0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMpumair0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMpumair0FieldAttr0Shift = 0
	RegisterMpumair0FieldAttr0Mask  = 0xff
)

// GetAttr0 Memory attribute encoding for MPU regions with an AttrIndex of 0
func (r *RegisterMpumair0Type) GetAttr0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpumair0FieldAttr0Mask) >> RegisterMpumair0FieldAttr0Shift)
}

// SetAttr0 Memory attribute encoding for MPU regions with an AttrIndex of 0
func (r *RegisterMpumair0Type) SetAttr0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpumair0FieldAttr0Mask)|(uint32(value)<<RegisterMpumair0FieldAttr0Shift))
}

const (
	RegisterMpumair0FieldAttr1Shift = 8
	RegisterMpumair0FieldAttr1Mask  = 0xff00
)

// GetAttr1 Memory attribute encoding for MPU regions with an AttrIndex of 1
func (r *RegisterMpumair0Type) GetAttr1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpumair0FieldAttr1Mask) >> RegisterMpumair0FieldAttr1Shift)
}

// SetAttr1 Memory attribute encoding for MPU regions with an AttrIndex of 1
func (r *RegisterMpumair0Type) SetAttr1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpumair0FieldAttr1Mask)|(uint32(value)<<RegisterMpumair0FieldAttr1Shift))
}

const (
	RegisterMpumair0FieldAttr2Shift = 16
	RegisterMpumair0FieldAttr2Mask  = 0xff0000
)

// GetAttr2 Memory attribute encoding for MPU regions with an AttrIndex of 2
func (r *RegisterMpumair0Type) GetAttr2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpumair0FieldAttr2Mask) >> RegisterMpumair0FieldAttr2Shift)
}

// SetAttr2 Memory attribute encoding for MPU regions with an AttrIndex of 2
func (r *RegisterMpumair0Type) SetAttr2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpumair0FieldAttr2Mask)|(uint32(value)<<RegisterMpumair0FieldAttr2Shift))
}

const (
	RegisterMpumair0FieldAttr3Shift = 24
	RegisterMpumair0FieldAttr3Mask  = 0xff000000
)

// GetAttr3 Memory attribute encoding for MPU regions with an AttrIndex of 3
func (r *RegisterMpumair0Type) GetAttr3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpumair0FieldAttr3Mask) >> RegisterMpumair0FieldAttr3Shift)
}

// SetAttr3 Memory attribute encoding for MPU regions with an AttrIndex of 3
func (r *RegisterMpumair0Type) SetAttr3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpumair0FieldAttr3Mask)|(uint32(value)<<RegisterMpumair0FieldAttr3Shift))
}

// RegisterMpumair1Type Along with MPU_MAIR0, provides the memory attribute encodings corresponding to the AttrIndex values
type RegisterMpumair1Type uint32

func (r *RegisterMpumair1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMpumair1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMpumair1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMpumair1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMpumair1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMpumair1FieldAttr4Shift = 0
	RegisterMpumair1FieldAttr4Mask  = 0xff
)

// GetAttr4 Memory attribute encoding for MPU regions with an AttrIndex of 4
func (r *RegisterMpumair1Type) GetAttr4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpumair1FieldAttr4Mask) >> RegisterMpumair1FieldAttr4Shift)
}

// SetAttr4 Memory attribute encoding for MPU regions with an AttrIndex of 4
func (r *RegisterMpumair1Type) SetAttr4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpumair1FieldAttr4Mask)|(uint32(value)<<RegisterMpumair1FieldAttr4Shift))
}

const (
	RegisterMpumair1FieldAttr5Shift = 8
	RegisterMpumair1FieldAttr5Mask  = 0xff00
)

// GetAttr5 Memory attribute encoding for MPU regions with an AttrIndex of 5
func (r *RegisterMpumair1Type) GetAttr5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpumair1FieldAttr5Mask) >> RegisterMpumair1FieldAttr5Shift)
}

// SetAttr5 Memory attribute encoding for MPU regions with an AttrIndex of 5
func (r *RegisterMpumair1Type) SetAttr5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpumair1FieldAttr5Mask)|(uint32(value)<<RegisterMpumair1FieldAttr5Shift))
}

const (
	RegisterMpumair1FieldAttr6Shift = 16
	RegisterMpumair1FieldAttr6Mask  = 0xff0000
)

// GetAttr6 Memory attribute encoding for MPU regions with an AttrIndex of 6
func (r *RegisterMpumair1Type) GetAttr6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpumair1FieldAttr6Mask) >> RegisterMpumair1FieldAttr6Shift)
}

// SetAttr6 Memory attribute encoding for MPU regions with an AttrIndex of 6
func (r *RegisterMpumair1Type) SetAttr6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpumair1FieldAttr6Mask)|(uint32(value)<<RegisterMpumair1FieldAttr6Shift))
}

const (
	RegisterMpumair1FieldAttr7Shift = 24
	RegisterMpumair1FieldAttr7Mask  = 0xff000000
)

// GetAttr7 Memory attribute encoding for MPU regions with an AttrIndex of 7
func (r *RegisterMpumair1Type) GetAttr7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMpumair1FieldAttr7Mask) >> RegisterMpumair1FieldAttr7Shift)
}

// SetAttr7 Memory attribute encoding for MPU regions with an AttrIndex of 7
func (r *RegisterMpumair1Type) SetAttr7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpumair1FieldAttr7Mask)|(uint32(value)<<RegisterMpumair1FieldAttr7Shift))
}

// RegisterSauctrlType Allows enabling of the Security Attribution Unit
type RegisterSauctrlType uint32

func (r *RegisterSauctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSauctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSauctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSauctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSauctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSauctrlFieldEnableShift = 0
	RegisterSauctrlFieldEnableMask  = 0x1
)

// GetEnable Enables the SAU
func (r *RegisterSauctrlType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSauctrlFieldEnableMask) != 0
}

// SetEnable Enables the SAU
func (r *RegisterSauctrlType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSauctrlFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSauctrlFieldEnableMask)
	}
}

const (
	RegisterSauctrlFieldAllnsShift = 1
	RegisterSauctrlFieldAllnsMask  = 0x2
)

// GetAllns When SAU_CTRL.ENABLE is 0 this bit controls if the memory is marked as Non-secure or Secure
func (r *RegisterSauctrlType) GetAllns() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSauctrlFieldAllnsMask) != 0
}

// SetAllns When SAU_CTRL.ENABLE is 0 this bit controls if the memory is marked as Non-secure or Secure
func (r *RegisterSauctrlType) SetAllns(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSauctrlFieldAllnsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSauctrlFieldAllnsMask)
	}
}

// RegisterSautypeType Indicates the number of regions implemented by the Security Attribution Unit
type RegisterSautypeType uint32

func (r *RegisterSautypeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSautypeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSautypeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSautypeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSautypeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSautypeFieldSregionShift = 0
	RegisterSautypeFieldSregionMask  = 0xff
)

// GetSregion The number of implemented SAU regions
func (r *RegisterSautypeType) GetSregion() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSautypeFieldSregionMask) >> RegisterSautypeFieldSregionShift)
}

// RegisterSaurnrType Selects the region currently accessed by SAU_RBAR and SAU_RLAR
type RegisterSaurnrType uint32

func (r *RegisterSaurnrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSaurnrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSaurnrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSaurnrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSaurnrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSaurnrFieldRegionShift = 0
	RegisterSaurnrFieldRegionMask  = 0xff
)

// GetRegion Indicates the SAU region accessed by SAU_RBAR and SAU_RLAR
func (r *RegisterSaurnrType) GetRegion() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSaurnrFieldRegionMask) >> RegisterSaurnrFieldRegionShift)
}

// SetRegion Indicates the SAU region accessed by SAU_RBAR and SAU_RLAR
func (r *RegisterSaurnrType) SetRegion(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSaurnrFieldRegionMask)|(uint32(value)<<RegisterSaurnrFieldRegionShift))
}

// RegisterSaurbarType Provides indirect read and write access to the base address of the currently selected SAU region
type RegisterSaurbarType uint32

func (r *RegisterSaurbarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSaurbarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSaurbarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSaurbarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSaurbarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSaurbarFieldBaddrShift = 5
	RegisterSaurbarFieldBaddrMask  = 0xffffffe0
)

// GetBaddr Holds bits [31:5] of the base address for the selected SAU region
func (r *RegisterSaurbarType) GetBaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSaurbarFieldBaddrMask) >> RegisterSaurbarFieldBaddrShift)
}

// SetBaddr Holds bits [31:5] of the base address for the selected SAU region
func (r *RegisterSaurbarType) SetBaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSaurbarFieldBaddrMask)|(uint32(value)<<RegisterSaurbarFieldBaddrShift))
}

// RegisterSaurlarType Provides indirect read and write access to the limit address of the currently selected SAU region
type RegisterSaurlarType uint32

func (r *RegisterSaurlarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSaurlarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSaurlarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSaurlarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSaurlarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSaurlarFieldEnableShift = 0
	RegisterSaurlarFieldEnableMask  = 0x1
)

// GetEnable SAU region enable
func (r *RegisterSaurlarType) GetEnable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaurlarFieldEnableMask) != 0
}

// SetEnable SAU region enable
func (r *RegisterSaurlarType) SetEnable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaurlarFieldEnableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaurlarFieldEnableMask)
	}
}

const (
	RegisterSaurlarFieldNscShift = 1
	RegisterSaurlarFieldNscMask  = 0x2
)

// GetNsc Controls whether Non-secure state is permitted to execute an SG instruction from this region
func (r *RegisterSaurlarType) GetNsc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSaurlarFieldNscMask) != 0
}

// SetNsc Controls whether Non-secure state is permitted to execute an SG instruction from this region
func (r *RegisterSaurlarType) SetNsc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSaurlarFieldNscMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSaurlarFieldNscMask)
	}
}

const (
	RegisterSaurlarFieldLaddrShift = 5
	RegisterSaurlarFieldLaddrMask  = 0xffffffe0
)

// GetLaddr Holds bits [31:5] of the limit address for the selected SAU region
func (r *RegisterSaurlarType) GetLaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSaurlarFieldLaddrMask) >> RegisterSaurlarFieldLaddrShift)
}

// SetLaddr Holds bits [31:5] of the limit address for the selected SAU region
func (r *RegisterSaurlarType) SetLaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSaurlarFieldLaddrMask)|(uint32(value)<<RegisterSaurlarFieldLaddrShift))
}

// RegisterSfsrType Provides information about any security related faults
type RegisterSfsrType uint32

func (r *RegisterSfsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSfsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterSfsrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterSfsrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterSfsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSfsrFieldInvepShift = 0
	RegisterSfsrFieldInvepMask  = 0x1
)

// GetInvep This bit is set if a function call from the Non-secure state or exception targets a non-SG instruction in the Secure state. This bit is also set if the target address is a SG instruction, but there is no matching SAU/IDAU region with the NSC flag set
func (r *RegisterSfsrType) GetInvep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSfsrFieldInvepMask) != 0
}

// ClearInvep This bit is set if a function call from the Non-secure state or exception targets a non-SG instruction in the Secure state. This bit is also set if the target address is a SG instruction, but there is no matching SAU/IDAU region with the NSC flag set
//
// ClearInvep clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSfsrType) ClearInvep() {
	volatile.StoreUint32((*uint32)(r), RegisterSfsrFieldInvepMask)
}

const (
	RegisterSfsrFieldInvisShift = 1
	RegisterSfsrFieldInvisMask  = 0x2
)

// GetInvis This bit is set if the integrity signature in an exception stack frame is found to be invalid during the unstacking operation
func (r *RegisterSfsrType) GetInvis() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSfsrFieldInvisMask) != 0
}

// ClearInvis This bit is set if the integrity signature in an exception stack frame is found to be invalid during the unstacking operation
//
// ClearInvis clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSfsrType) ClearInvis() {
	volatile.StoreUint32((*uint32)(r), RegisterSfsrFieldInvisMask)
}

const (
	RegisterSfsrFieldInverShift = 2
	RegisterSfsrFieldInverMask  = 0x4
)

// GetInver This can be caused by EXC_RETURN.DCRS being set to 0 when returning from an exception in the Non-secure state, or by EXC_RETURN.ES being set to 1 when returning from an exception in the Non-secure state
func (r *RegisterSfsrType) GetInver() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSfsrFieldInverMask) != 0
}

// ClearInver This can be caused by EXC_RETURN.DCRS being set to 0 when returning from an exception in the Non-secure state, or by EXC_RETURN.ES being set to 1 when returning from an exception in the Non-secure state
//
// ClearInver clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSfsrType) ClearInver() {
	volatile.StoreUint32((*uint32)(r), RegisterSfsrFieldInverMask)
}

const (
	RegisterSfsrFieldAuviolShift = 3
	RegisterSfsrFieldAuviolMask  = 0x8
)

// GetAuviol Sticky flag indicating that an attempt was made to access parts of the address space that are marked as Secure with NS-Req for the transaction set to Non-secure. This bit is not set if the violation occurred during lazy state preservation. See LSPERR
func (r *RegisterSfsrType) GetAuviol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSfsrFieldAuviolMask) != 0
}

// ClearAuviol Sticky flag indicating that an attempt was made to access parts of the address space that are marked as Secure with NS-Req for the transaction set to Non-secure. This bit is not set if the violation occurred during lazy state preservation. See LSPERR
//
// ClearAuviol clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSfsrType) ClearAuviol() {
	volatile.StoreUint32((*uint32)(r), RegisterSfsrFieldAuviolMask)
}

const (
	RegisterSfsrFieldInvtranShift = 4
	RegisterSfsrFieldInvtranMask  = 0x10
)

// GetInvtran Sticky flag indicating that an exception was raised due to a branch that was not flagged as being domain crossing causing a transition from Secure to Non-secure memory
func (r *RegisterSfsrType) GetInvtran() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSfsrFieldInvtranMask) != 0
}

// ClearInvtran Sticky flag indicating that an exception was raised due to a branch that was not flagged as being domain crossing causing a transition from Secure to Non-secure memory
//
// ClearInvtran clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSfsrType) ClearInvtran() {
	volatile.StoreUint32((*uint32)(r), RegisterSfsrFieldInvtranMask)
}

const (
	RegisterSfsrFieldLsperrShift = 5
	RegisterSfsrFieldLsperrMask  = 0x20
)

// GetLsperr Stick flag indicating that an SAU or IDAU violation occurred during the lazy preservation of floating-point state
func (r *RegisterSfsrType) GetLsperr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSfsrFieldLsperrMask) != 0
}

// ClearLsperr Stick flag indicating that an SAU or IDAU violation occurred during the lazy preservation of floating-point state
//
// ClearLsperr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSfsrType) ClearLsperr() {
	volatile.StoreUint32((*uint32)(r), RegisterSfsrFieldLsperrMask)
}

const (
	RegisterSfsrFieldSfarvalidShift = 6
	RegisterSfsrFieldSfarvalidMask  = 0x40
)

// GetSfarvalid This bit is set when the SFAR register contains a valid value. As with similar fields, such as BFSR.BFARVALID and MMFSR.MMARVALID, this bit can be cleared by other exceptions, such as BusFault
func (r *RegisterSfsrType) GetSfarvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSfsrFieldSfarvalidMask) != 0
}

// ClearSfarvalid This bit is set when the SFAR register contains a valid value. As with similar fields, such as BFSR.BFARVALID and MMFSR.MMARVALID, this bit can be cleared by other exceptions, such as BusFault
//
// ClearSfarvalid clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSfsrType) ClearSfarvalid() {
	volatile.StoreUint32((*uint32)(r), RegisterSfsrFieldSfarvalidMask)
}

const (
	RegisterSfsrFieldLserrShift = 7
	RegisterSfsrFieldLserrMask  = 0x80
)

// GetLserr Sticky flag indicating that an error occurred during lazy state activation or deactivation
func (r *RegisterSfsrType) GetLserr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSfsrFieldLserrMask) != 0
}

// ClearLserr Sticky flag indicating that an error occurred during lazy state activation or deactivation
//
// ClearLserr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterSfsrType) ClearLserr() {
	volatile.StoreUint32((*uint32)(r), RegisterSfsrFieldLserrMask)
}

// RegisterSfarType Shows the address of the memory location that caused a Security violation
type RegisterSfarType uint32

func (r *RegisterSfarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSfarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSfarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSfarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSfarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSfarFieldAddressShift = 0
	RegisterSfarFieldAddressMask  = 0xffffffff
)

// GetAddress The address of an access that caused a attribution unit violation. This field is only valid when SFSR.SFARVALID is set. This allows the actual flip flops associated with this register to be shared with other fault address registers. If an implementation chooses to share the storage in this way, care must be taken to not leak Secure address information to the Non-secure state. One way of achieving this is to share the SFAR register with the MMFAR_S register, which is not accessible to the Non-secure state
func (r *RegisterSfarType) GetAddress() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSfarFieldAddressMask) >> RegisterSfarFieldAddressShift)
}

// SetAddress The address of an access that caused a attribution unit violation. This field is only valid when SFSR.SFARVALID is set. This allows the actual flip flops associated with this register to be shared with other fault address registers. If an implementation chooses to share the storage in this way, care must be taken to not leak Secure address information to the Non-secure state. One way of achieving this is to share the SFAR register with the MMFAR_S register, which is not accessible to the Non-secure state
func (r *RegisterSfarType) SetAddress(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSfarFieldAddressMask)|(uint32(value)<<RegisterSfarFieldAddressShift))
}

// RegisterDhcsrType Controls halting debug
type RegisterDhcsrType uint32

func (r *RegisterDhcsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDhcsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDhcsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDhcsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDhcsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDhcsrFieldCdebugenShift = 0
	RegisterDhcsrFieldCdebugenMask  = 0x1
)

// GetCdebugen Enable Halting debug
func (r *RegisterDhcsrType) GetCdebugen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDhcsrFieldCdebugenMask) != 0
}

// SetCdebugen Enable Halting debug
func (r *RegisterDhcsrType) SetCdebugen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDhcsrFieldCdebugenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDhcsrFieldCdebugenMask)
	}
}

const (
	RegisterDhcsrFieldChaltShift = 1
	RegisterDhcsrFieldChaltMask  = 0x2
)

// GetChalt PE enter Debug state halt request
func (r *RegisterDhcsrType) GetChalt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDhcsrFieldChaltMask) != 0
}

// SetChalt PE enter Debug state halt request
func (r *RegisterDhcsrType) SetChalt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDhcsrFieldChaltMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDhcsrFieldChaltMask)
	}
}

const (
	RegisterDhcsrFieldCstepShift = 2
	RegisterDhcsrFieldCstepMask  = 0x4
)

// GetCstep Enable single instruction step
func (r *RegisterDhcsrType) GetCstep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDhcsrFieldCstepMask) != 0
}

// SetCstep Enable single instruction step
func (r *RegisterDhcsrType) SetCstep(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDhcsrFieldCstepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDhcsrFieldCstepMask)
	}
}

const (
	RegisterDhcsrFieldCmaskintsShift = 3
	RegisterDhcsrFieldCmaskintsMask  = 0x8
)

// GetCmaskints When debug is enabled, the debugger can write to this bit to mask PendSV, SysTick and external configurable interrupts
func (r *RegisterDhcsrType) GetCmaskints() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDhcsrFieldCmaskintsMask) != 0
}

// SetCmaskints When debug is enabled, the debugger can write to this bit to mask PendSV, SysTick and external configurable interrupts
func (r *RegisterDhcsrType) SetCmaskints(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDhcsrFieldCmaskintsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDhcsrFieldCmaskintsMask)
	}
}

const (
	RegisterDhcsrFieldCsnapstallShift = 5
	RegisterDhcsrFieldCsnapstallMask  = 0x20
)

// GetCsnapstall Allow imprecise entry to Debug state
func (r *RegisterDhcsrType) GetCsnapstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDhcsrFieldCsnapstallMask) != 0
}

// SetCsnapstall Allow imprecise entry to Debug state
func (r *RegisterDhcsrType) SetCsnapstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDhcsrFieldCsnapstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDhcsrFieldCsnapstallMask)
	}
}

const (
	RegisterDhcsrFieldSregrdyShift = 16
	RegisterDhcsrFieldSregrdyMask  = 0x10000
)

// GetSregrdy Handshake flag to transfers through the DCRDR
func (r *RegisterDhcsrType) GetSregrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDhcsrFieldSregrdyMask) != 0
}

const (
	RegisterDhcsrFieldShaltShift = 17
	RegisterDhcsrFieldShaltMask  = 0x20000
)

// GetShalt Indicates whether the PE is in Debug state
func (r *RegisterDhcsrType) GetShalt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDhcsrFieldShaltMask) != 0
}

const (
	RegisterDhcsrFieldSsleepShift = 18
	RegisterDhcsrFieldSsleepMask  = 0x40000
)

// GetSsleep Indicates whether the PE is sleeping
func (r *RegisterDhcsrType) GetSsleep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDhcsrFieldSsleepMask) != 0
}

const (
	RegisterDhcsrFieldSlockupShift = 19
	RegisterDhcsrFieldSlockupMask  = 0x80000
)

// GetSlockup Indicates whether the PE is in Lockup state
func (r *RegisterDhcsrType) GetSlockup() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDhcsrFieldSlockupMask) != 0
}

const (
	RegisterDhcsrFieldSsdeShift = 20
	RegisterDhcsrFieldSsdeMask  = 0x100000
)

// GetSsde Indicates whether Secure invasive debug is allowed
func (r *RegisterDhcsrType) GetSsde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDhcsrFieldSsdeMask) != 0
}

const (
	RegisterDhcsrFieldSretirestShift = 24
	RegisterDhcsrFieldSretirestMask  = 0x1000000
)

// GetSretirest Set to 1 every time the PE retires one of more instructions
func (r *RegisterDhcsrType) GetSretirest() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDhcsrFieldSretirestMask) != 0
}

const (
	RegisterDhcsrFieldSresetstShift = 25
	RegisterDhcsrFieldSresetstMask  = 0x2000000
)

// GetSresetst Indicates whether the PE has been reset since the last read of the DHCSR
func (r *RegisterDhcsrType) GetSresetst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDhcsrFieldSresetstMask) != 0
}

const (
	RegisterDhcsrFieldSrestartstShift = 26
	RegisterDhcsrFieldSrestartstMask  = 0x4000000
)

// GetSrestartst Indicates the PE has processed a request to clear DHCSR.C_HALT to 0. That is, either a write to DHCSR that clears DHCSR.C_HALT from 1 to 0, or an External Restart Request
func (r *RegisterDhcsrType) GetSrestartst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDhcsrFieldSrestartstMask) != 0
}

// RegisterDcrsrType With the DCRDR, provides debug access to the general-purpose registers, special-purpose registers, and the FP extension registers. A write to the DCRSR specifies the register to transfer, whether the transfer is a read or write, and starts the transfer
type RegisterDcrsrType uint32

func (r *RegisterDcrsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcrsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcrsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcrsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcrsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcrsrFieldRegselShift = 0
	RegisterDcrsrFieldRegselMask  = 0x7f
)

// GetRegsel Specifies the general-purpose register, special-purpose register, or FP register to transfer
func (r *RegisterDcrsrType) GetRegsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcrsrFieldRegselMask) >> RegisterDcrsrFieldRegselShift)
}

// SetRegsel Specifies the general-purpose register, special-purpose register, or FP register to transfer
func (r *RegisterDcrsrType) SetRegsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcrsrFieldRegselMask)|(uint32(value)<<RegisterDcrsrFieldRegselShift))
}

const (
	RegisterDcrsrFieldRegwnrShift = 16
	RegisterDcrsrFieldRegwnrMask  = 0x10000
)

// GetRegwnr Specifies the access type for the transfer
func (r *RegisterDcrsrType) GetRegwnr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDcrsrFieldRegwnrMask) != 0
}

// SetRegwnr Specifies the access type for the transfer
func (r *RegisterDcrsrType) SetRegwnr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDcrsrFieldRegwnrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDcrsrFieldRegwnrMask)
	}
}

// RegisterDcrdrType With the DCRSR, provides debug access to the general-purpose registers, special-purpose registers, and the FP Extension registers. If the Main Extension is implemented, it can also be used for message passing between an external debugger and a debug agent running on the PE
type RegisterDcrdrType uint32

func (r *RegisterDcrdrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcrdrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcrdrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcrdrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcrdrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcrdrFieldDbgtmpShift = 0
	RegisterDcrdrFieldDbgtmpMask  = 0xffffffff
)

// GetDbgtmp Provides debug access for reading and writing the general-purpose registers, special-purpose registers, and Floating-point Extension registers
func (r *RegisterDcrdrType) GetDbgtmp() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDcrdrFieldDbgtmpMask) >> RegisterDcrdrFieldDbgtmpShift)
}

// SetDbgtmp Provides debug access for reading and writing the general-purpose registers, special-purpose registers, and Floating-point Extension registers
func (r *RegisterDcrdrType) SetDbgtmp(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDcrdrFieldDbgtmpMask)|(uint32(value)<<RegisterDcrdrFieldDbgtmpShift))
}

// RegisterDemcrType Manages vector catch behavior and DebugMonitor handling when debugging
type RegisterDemcrType uint32

func (r *RegisterDemcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDemcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDemcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDemcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDemcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDemcrFieldVccoreresetShift = 0
	RegisterDemcrFieldVccoreresetMask  = 0x1
)

// GetVccorereset Enable Reset Vector Catch. This causes a warm reset to halt a running system
func (r *RegisterDemcrType) GetVccorereset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDemcrFieldVccoreresetMask) != 0
}

// SetVccorereset Enable Reset Vector Catch. This causes a warm reset to halt a running system
func (r *RegisterDemcrType) SetVccorereset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDemcrFieldVccoreresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDemcrFieldVccoreresetMask)
	}
}

const (
	RegisterDemcrFieldVcmmerrShift = 4
	RegisterDemcrFieldVcmmerrMask  = 0x10
)

// GetVcmmerr Enable halting debug trap on a MemManage exception
func (r *RegisterDemcrType) GetVcmmerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDemcrFieldVcmmerrMask) != 0
}

// SetVcmmerr Enable halting debug trap on a MemManage exception
func (r *RegisterDemcrType) SetVcmmerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDemcrFieldVcmmerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDemcrFieldVcmmerrMask)
	}
}

const (
	RegisterDemcrFieldVcnocperrShift = 5
	RegisterDemcrFieldVcnocperrMask  = 0x20
)

// GetVcnocperr Enable halting debug trap on a UsageFault caused by an access to a coprocessor
func (r *RegisterDemcrType) GetVcnocperr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDemcrFieldVcnocperrMask) != 0
}

// SetVcnocperr Enable halting debug trap on a UsageFault caused by an access to a coprocessor
func (r *RegisterDemcrType) SetVcnocperr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDemcrFieldVcnocperrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDemcrFieldVcnocperrMask)
	}
}

const (
	RegisterDemcrFieldVcchkerrShift = 6
	RegisterDemcrFieldVcchkerrMask  = 0x40
)

// GetVcchkerr Enable halting debug trap on a UsageFault exception caused by a checking error, for example an alignment check error
func (r *RegisterDemcrType) GetVcchkerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDemcrFieldVcchkerrMask) != 0
}

// SetVcchkerr Enable halting debug trap on a UsageFault exception caused by a checking error, for example an alignment check error
func (r *RegisterDemcrType) SetVcchkerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDemcrFieldVcchkerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDemcrFieldVcchkerrMask)
	}
}

const (
	RegisterDemcrFieldVcstaterrShift = 7
	RegisterDemcrFieldVcstaterrMask  = 0x80
)

// GetVcstaterr Enable halting debug trap on a UsageFault exception caused by a state information error, for example an Undefined Instruction exception
func (r *RegisterDemcrType) GetVcstaterr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDemcrFieldVcstaterrMask) != 0
}

// SetVcstaterr Enable halting debug trap on a UsageFault exception caused by a state information error, for example an Undefined Instruction exception
func (r *RegisterDemcrType) SetVcstaterr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDemcrFieldVcstaterrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDemcrFieldVcstaterrMask)
	}
}

const (
	RegisterDemcrFieldVcbuserrShift = 8
	RegisterDemcrFieldVcbuserrMask  = 0x100
)

// GetVcbuserr BusFault exception halting debug vector catch enable
func (r *RegisterDemcrType) GetVcbuserr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDemcrFieldVcbuserrMask) != 0
}

// SetVcbuserr BusFault exception halting debug vector catch enable
func (r *RegisterDemcrType) SetVcbuserr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDemcrFieldVcbuserrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDemcrFieldVcbuserrMask)
	}
}

const (
	RegisterDemcrFieldVcinterrShift = 9
	RegisterDemcrFieldVcinterrMask  = 0x200
)

// GetVcinterr Enable halting debug vector catch for faults during exception entry and return
func (r *RegisterDemcrType) GetVcinterr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDemcrFieldVcinterrMask) != 0
}

// SetVcinterr Enable halting debug vector catch for faults during exception entry and return
func (r *RegisterDemcrType) SetVcinterr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDemcrFieldVcinterrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDemcrFieldVcinterrMask)
	}
}

const (
	RegisterDemcrFieldVcharderrShift = 10
	RegisterDemcrFieldVcharderrMask  = 0x400
)

// GetVcharderr HardFault exception halting debug vector catch enable
func (r *RegisterDemcrType) GetVcharderr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDemcrFieldVcharderrMask) != 0
}

// SetVcharderr HardFault exception halting debug vector catch enable
func (r *RegisterDemcrType) SetVcharderr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDemcrFieldVcharderrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDemcrFieldVcharderrMask)
	}
}

const (
	RegisterDemcrFieldVcsferrShift = 11
	RegisterDemcrFieldVcsferrMask  = 0x800
)

// GetVcsferr SecureFault exception halting debug vector catch enable
func (r *RegisterDemcrType) GetVcsferr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDemcrFieldVcsferrMask) != 0
}

// SetVcsferr SecureFault exception halting debug vector catch enable
func (r *RegisterDemcrType) SetVcsferr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDemcrFieldVcsferrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDemcrFieldVcsferrMask)
	}
}

const (
	RegisterDemcrFieldMonenShift = 16
	RegisterDemcrFieldMonenMask  = 0x10000
)

// GetMonen Enable the DebugMonitor exception
func (r *RegisterDemcrType) GetMonen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDemcrFieldMonenMask) != 0
}

// SetMonen Enable the DebugMonitor exception
func (r *RegisterDemcrType) SetMonen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDemcrFieldMonenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDemcrFieldMonenMask)
	}
}

const (
	RegisterDemcrFieldMonpendShift = 17
	RegisterDemcrFieldMonpendMask  = 0x20000
)

// GetMonpend Sets or clears the pending state of the DebugMonitor exception
func (r *RegisterDemcrType) GetMonpend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDemcrFieldMonpendMask) != 0
}

// SetMonpend Sets or clears the pending state of the DebugMonitor exception
func (r *RegisterDemcrType) SetMonpend(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDemcrFieldMonpendMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDemcrFieldMonpendMask)
	}
}

const (
	RegisterDemcrFieldMonstepShift = 18
	RegisterDemcrFieldMonstepMask  = 0x40000
)

// GetMonstep Enable DebugMonitor stepping
func (r *RegisterDemcrType) GetMonstep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDemcrFieldMonstepMask) != 0
}

// SetMonstep Enable DebugMonitor stepping
func (r *RegisterDemcrType) SetMonstep(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDemcrFieldMonstepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDemcrFieldMonstepMask)
	}
}

const (
	RegisterDemcrFieldMonreqShift = 19
	RegisterDemcrFieldMonreqMask  = 0x80000
)

// GetMonreq DebugMonitor semaphore bit
func (r *RegisterDemcrType) GetMonreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDemcrFieldMonreqMask) != 0
}

// SetMonreq DebugMonitor semaphore bit
func (r *RegisterDemcrType) SetMonreq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDemcrFieldMonreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDemcrFieldMonreqMask)
	}
}

const (
	RegisterDemcrFieldSdmeShift = 20
	RegisterDemcrFieldSdmeMask  = 0x100000
)

// GetSdme Indicates whether the DebugMonitor targets the Secure or the Non-secure state and whether debug events are allowed in Secure state
func (r *RegisterDemcrType) GetSdme() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDemcrFieldSdmeMask) != 0
}

const (
	RegisterDemcrFieldTrcenaShift = 24
	RegisterDemcrFieldTrcenaMask  = 0x1000000
)

// GetTrcena Global enable for all DWT and ITM features
func (r *RegisterDemcrType) GetTrcena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDemcrFieldTrcenaMask) != 0
}

// SetTrcena Global enable for all DWT and ITM features
func (r *RegisterDemcrType) SetTrcena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDemcrFieldTrcenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDemcrFieldTrcenaMask)
	}
}

// RegisterDscsrType Provides control and status information for Secure debug
type RegisterDscsrType uint32

func (r *RegisterDscsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDscsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDscsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDscsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDscsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDscsrFieldSbrselenShift = 0
	RegisterDscsrFieldSbrselenMask  = 0x1
)

// GetSbrselen Controls whether the SBRSEL field or the current Security state of the processor selects which version of the memory-mapped Banked registers are accessed to the debugger
func (r *RegisterDscsrType) GetSbrselen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDscsrFieldSbrselenMask) != 0
}

// SetSbrselen Controls whether the SBRSEL field or the current Security state of the processor selects which version of the memory-mapped Banked registers are accessed to the debugger
func (r *RegisterDscsrType) SetSbrselen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDscsrFieldSbrselenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDscsrFieldSbrselenMask)
	}
}

const (
	RegisterDscsrFieldSbrselShift = 1
	RegisterDscsrFieldSbrselMask  = 0x2
)

// GetSbrsel If SBRSELEN is 1 this bit selects whether the Non-secure or the Secure version of the memory-mapped Banked registers are accessible to the debugger
func (r *RegisterDscsrType) GetSbrsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDscsrFieldSbrselMask) != 0
}

// SetSbrsel If SBRSELEN is 1 this bit selects whether the Non-secure or the Secure version of the memory-mapped Banked registers are accessible to the debugger
func (r *RegisterDscsrType) SetSbrsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDscsrFieldSbrselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDscsrFieldSbrselMask)
	}
}

const (
	RegisterDscsrFieldCdsShift = 16
	RegisterDscsrFieldCdsMask  = 0x10000
)

// GetCds This field indicates the current Security state of the processor
func (r *RegisterDscsrType) GetCds() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDscsrFieldCdsMask) != 0
}

// SetCds This field indicates the current Security state of the processor
func (r *RegisterDscsrType) SetCds(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDscsrFieldCdsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDscsrFieldCdsMask)
	}
}

const (
	RegisterDscsrFieldCdskeyShift = 17
	RegisterDscsrFieldCdskeyMask  = 0x20000
)

// GetCdskey Writes to the CDS bit are ignored unless CDSKEY is concurrently written to zero
func (r *RegisterDscsrType) GetCdskey() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDscsrFieldCdskeyMask) != 0
}

// SetCdskey Writes to the CDS bit are ignored unless CDSKEY is concurrently written to zero
func (r *RegisterDscsrType) SetCdskey(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDscsrFieldCdskeyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDscsrFieldCdskeyMask)
	}
}

// RegisterStirType Provides a mechanism for software to generate an interrupt
type RegisterStirType uint32

func (r *RegisterStirType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStirType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStirType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStirType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStirType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStirFieldIntidShift = 0
	RegisterStirFieldIntidMask  = 0x1ff
)

// GetIntid Indicates the interrupt to be pended. The value written is (ExceptionNumber - 16)
func (r *RegisterStirType) GetIntid() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterStirFieldIntidMask) >> RegisterStirFieldIntidShift)
}

// SetIntid Indicates the interrupt to be pended. The value written is (ExceptionNumber - 16)
func (r *RegisterStirType) SetIntid(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterStirFieldIntidMask)|(uint32(value)<<RegisterStirFieldIntidShift))
}

// RegisterFpccrType Holds control data for the Floating-point extension
type RegisterFpccrType uint32

func (r *RegisterFpccrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpccrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpccrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpccrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpccrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpccrFieldLspactShift = 0
	RegisterFpccrFieldLspactMask  = 0x1
)

// GetLspact Indicates whether lazy preservation of the floating-point state is active
func (r *RegisterFpccrType) GetLspact() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpccrFieldLspactMask) != 0
}

// SetLspact Indicates whether lazy preservation of the floating-point state is active
func (r *RegisterFpccrType) SetLspact(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpccrFieldLspactMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpccrFieldLspactMask)
	}
}

const (
	RegisterFpccrFieldUserShift = 1
	RegisterFpccrFieldUserMask  = 0x2
)

// GetUser Indicates the privilege level of the software executing when the PE allocated the floating-point stack frame
func (r *RegisterFpccrType) GetUser() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpccrFieldUserMask) != 0
}

// SetUser Indicates the privilege level of the software executing when the PE allocated the floating-point stack frame
func (r *RegisterFpccrType) SetUser(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpccrFieldUserMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpccrFieldUserMask)
	}
}

const (
	RegisterFpccrFieldSShift = 2
	RegisterFpccrFieldSMask  = 0x4
)

// GetS Security status of the floating-point context. This bit is only present in the Secure version of the register, and behaves as RAZ/WI when accessed from the Non-secure state. This bit is updated whenever lazy state preservation is activated, or when a floating-point instruction is executed
func (r *RegisterFpccrType) GetS() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpccrFieldSMask) != 0
}

// SetS Security status of the floating-point context. This bit is only present in the Secure version of the register, and behaves as RAZ/WI when accessed from the Non-secure state. This bit is updated whenever lazy state preservation is activated, or when a floating-point instruction is executed
func (r *RegisterFpccrType) SetS(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpccrFieldSMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpccrFieldSMask)
	}
}

const (
	RegisterFpccrFieldThreadShift = 3
	RegisterFpccrFieldThreadMask  = 0x8
)

// GetThread Indicates the PE mode when it allocated the floating-point stack frame
func (r *RegisterFpccrType) GetThread() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpccrFieldThreadMask) != 0
}

// SetThread Indicates the PE mode when it allocated the floating-point stack frame
func (r *RegisterFpccrType) SetThread(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpccrFieldThreadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpccrFieldThreadMask)
	}
}

const (
	RegisterFpccrFieldHfrdyShift = 4
	RegisterFpccrFieldHfrdyMask  = 0x10
)

// GetHfrdy Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the HardFault exception to pending
func (r *RegisterFpccrType) GetHfrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpccrFieldHfrdyMask) != 0
}

// SetHfrdy Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the HardFault exception to pending
func (r *RegisterFpccrType) SetHfrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpccrFieldHfrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpccrFieldHfrdyMask)
	}
}

const (
	RegisterFpccrFieldMmrdyShift = 5
	RegisterFpccrFieldMmrdyMask  = 0x20
)

// GetMmrdy Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the MemManage exception to pending
func (r *RegisterFpccrType) GetMmrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpccrFieldMmrdyMask) != 0
}

// SetMmrdy Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the MemManage exception to pending
func (r *RegisterFpccrType) SetMmrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpccrFieldMmrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpccrFieldMmrdyMask)
	}
}

const (
	RegisterFpccrFieldBfrdyShift = 6
	RegisterFpccrFieldBfrdyMask  = 0x40
)

// GetBfrdy Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the BusFault exception to pending
func (r *RegisterFpccrType) GetBfrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpccrFieldBfrdyMask) != 0
}

// SetBfrdy Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the BusFault exception to pending
func (r *RegisterFpccrType) SetBfrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpccrFieldBfrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpccrFieldBfrdyMask)
	}
}

const (
	RegisterFpccrFieldSfrdyShift = 7
	RegisterFpccrFieldSfrdyMask  = 0x80
)

// GetSfrdy Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the SecureFault exception to pending. This bit is only present in the Secure version of the register, and behaves as RAZ/WI when accessed from the Non-secure state
func (r *RegisterFpccrType) GetSfrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpccrFieldSfrdyMask) != 0
}

// SetSfrdy Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the SecureFault exception to pending. This bit is only present in the Secure version of the register, and behaves as RAZ/WI when accessed from the Non-secure state
func (r *RegisterFpccrType) SetSfrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpccrFieldSfrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpccrFieldSfrdyMask)
	}
}

const (
	RegisterFpccrFieldMonrdyShift = 8
	RegisterFpccrFieldMonrdyMask  = 0x100
)

// GetMonrdy Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the DebugMonitor exception to pending
func (r *RegisterFpccrType) GetMonrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpccrFieldMonrdyMask) != 0
}

// SetMonrdy Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the DebugMonitor exception to pending
func (r *RegisterFpccrType) SetMonrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpccrFieldMonrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpccrFieldMonrdyMask)
	}
}

const (
	RegisterFpccrFieldSplimviolShift = 9
	RegisterFpccrFieldSplimviolMask  = 0x200
)

// GetSplimviol This bit is banked between the Security states and indicates whether the floating-point context violates the stack pointer limit that was active when lazy state preservation was activated. SPLIMVIOL modifies the lazy floating-point state preservation behavior
func (r *RegisterFpccrType) GetSplimviol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpccrFieldSplimviolMask) != 0
}

// SetSplimviol This bit is banked between the Security states and indicates whether the floating-point context violates the stack pointer limit that was active when lazy state preservation was activated. SPLIMVIOL modifies the lazy floating-point state preservation behavior
func (r *RegisterFpccrType) SetSplimviol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpccrFieldSplimviolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpccrFieldSplimviolMask)
	}
}

const (
	RegisterFpccrFieldUfrdyShift = 10
	RegisterFpccrFieldUfrdyMask  = 0x400
)

// GetUfrdy Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the UsageFault exception to pending
func (r *RegisterFpccrType) GetUfrdy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpccrFieldUfrdyMask) != 0
}

// SetUfrdy Indicates whether the software executing when the PE allocated the floating-point stack frame was able to set the UsageFault exception to pending
func (r *RegisterFpccrType) SetUfrdy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpccrFieldUfrdyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpccrFieldUfrdyMask)
	}
}

const (
	RegisterFpccrFieldTsShift = 26
	RegisterFpccrFieldTsMask  = 0x4000000
)

// GetTs Treat floating-point registers as Secure enable
func (r *RegisterFpccrType) GetTs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpccrFieldTsMask) != 0
}

// SetTs Treat floating-point registers as Secure enable
func (r *RegisterFpccrType) SetTs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpccrFieldTsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpccrFieldTsMask)
	}
}

const (
	RegisterFpccrFieldClronretsShift = 27
	RegisterFpccrFieldClronretsMask  = 0x8000000
)

// GetClronrets This bit controls whether the CLRONRET bit is writeable from the Non-secure state
func (r *RegisterFpccrType) GetClronrets() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpccrFieldClronretsMask) != 0
}

// SetClronrets This bit controls whether the CLRONRET bit is writeable from the Non-secure state
func (r *RegisterFpccrType) SetClronrets(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpccrFieldClronretsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpccrFieldClronretsMask)
	}
}

const (
	RegisterFpccrFieldClronretShift = 28
	RegisterFpccrFieldClronretMask  = 0x10000000
)

// GetClronret Clear floating-point caller saved registers on exception return
func (r *RegisterFpccrType) GetClronret() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpccrFieldClronretMask) != 0
}

// SetClronret Clear floating-point caller saved registers on exception return
func (r *RegisterFpccrType) SetClronret(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpccrFieldClronretMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpccrFieldClronretMask)
	}
}

const (
	RegisterFpccrFieldLspensShift = 29
	RegisterFpccrFieldLspensMask  = 0x20000000
)

// GetLspens This bit controls whether the LSPEN bit is writeable from the Non-secure state
func (r *RegisterFpccrType) GetLspens() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpccrFieldLspensMask) != 0
}

// SetLspens This bit controls whether the LSPEN bit is writeable from the Non-secure state
func (r *RegisterFpccrType) SetLspens(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpccrFieldLspensMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpccrFieldLspensMask)
	}
}

const (
	RegisterFpccrFieldLspenShift = 30
	RegisterFpccrFieldLspenMask  = 0x40000000
)

// GetLspen Enables lazy context save of floating-point state
func (r *RegisterFpccrType) GetLspen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpccrFieldLspenMask) != 0
}

// SetLspen Enables lazy context save of floating-point state
func (r *RegisterFpccrType) SetLspen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpccrFieldLspenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpccrFieldLspenMask)
	}
}

const (
	RegisterFpccrFieldAspenShift = 31
	RegisterFpccrFieldAspenMask  = 0x80000000
)

// GetAspen When this bit is set to 1, execution of a floating-point instruction sets the CONTROL.FPCA bit to 1
func (r *RegisterFpccrType) GetAspen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpccrFieldAspenMask) != 0
}

// SetAspen When this bit is set to 1, execution of a floating-point instruction sets the CONTROL.FPCA bit to 1
func (r *RegisterFpccrType) SetAspen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpccrFieldAspenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpccrFieldAspenMask)
	}
}

// RegisterFpcarType Holds the location of the unpopulated floating-point register space allocated on an exception stack frame
type RegisterFpcarType uint32

func (r *RegisterFpcarType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpcarType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpcarType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpcarType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpcarType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpcarFieldAddressShift = 3
	RegisterFpcarFieldAddressMask  = 0xfffffff8
)

// GetAddress The location of the unpopulated floating-point register space allocated on an exception stack frame
func (r *RegisterFpcarType) GetAddress() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterFpcarFieldAddressMask) >> RegisterFpcarFieldAddressShift)
}

// SetAddress The location of the unpopulated floating-point register space allocated on an exception stack frame
func (r *RegisterFpcarType) SetAddress(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFpcarFieldAddressMask)|(uint32(value)<<RegisterFpcarFieldAddressShift))
}

// RegisterFpdscrType Holds the default values for the floating-point status control data that the PE assigns to the FPSCR when it creates a new floating-point context
type RegisterFpdscrType uint32

func (r *RegisterFpdscrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFpdscrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFpdscrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFpdscrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFpdscrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFpdscrFieldRmodeShift = 22
	RegisterFpdscrFieldRmodeMask  = 0xc00000
)

// GetRmode Default value for FPSCR.RMode
func (r *RegisterFpdscrType) GetRmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterFpdscrFieldRmodeMask) >> RegisterFpdscrFieldRmodeShift)
}

// SetRmode Default value for FPSCR.RMode
func (r *RegisterFpdscrType) SetRmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterFpdscrFieldRmodeMask)|(uint32(value)<<RegisterFpdscrFieldRmodeShift))
}

const (
	RegisterFpdscrFieldFzShift = 24
	RegisterFpdscrFieldFzMask  = 0x1000000
)

// GetFz Default value for FPSCR.FZ
func (r *RegisterFpdscrType) GetFz() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpdscrFieldFzMask) != 0
}

// SetFz Default value for FPSCR.FZ
func (r *RegisterFpdscrType) SetFz(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpdscrFieldFzMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpdscrFieldFzMask)
	}
}

const (
	RegisterFpdscrFieldDnShift = 25
	RegisterFpdscrFieldDnMask  = 0x2000000
)

// GetDn Default value for FPSCR.DN
func (r *RegisterFpdscrType) GetDn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpdscrFieldDnMask) != 0
}

// SetDn Default value for FPSCR.DN
func (r *RegisterFpdscrType) SetDn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpdscrFieldDnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpdscrFieldDnMask)
	}
}

const (
	RegisterFpdscrFieldAhpShift = 26
	RegisterFpdscrFieldAhpMask  = 0x4000000
)

// GetAhp Default value for FPSCR.AHP
func (r *RegisterFpdscrType) GetAhp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFpdscrFieldAhpMask) != 0
}

// SetAhp Default value for FPSCR.AHP
func (r *RegisterFpdscrType) SetAhp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFpdscrFieldAhpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFpdscrFieldAhpMask)
	}
}

// RegisterMvfr0Type Describes the features provided by the Floating-point Extension
type RegisterMvfr0Type uint32

func (r *RegisterMvfr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMvfr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMvfr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMvfr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMvfr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMvfr0FieldSimdregShift = 0
	RegisterMvfr0FieldSimdregMask  = 0xf
)

// GetSimdreg Indicates size of FP register file
func (r *RegisterMvfr0Type) GetSimdreg() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMvfr0FieldSimdregMask) >> RegisterMvfr0FieldSimdregShift)
}

const (
	RegisterMvfr0FieldFpspShift = 4
	RegisterMvfr0FieldFpspMask  = 0xf0
)

// GetFpsp Indicates support for FP single-precision operations
func (r *RegisterMvfr0Type) GetFpsp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMvfr0FieldFpspMask) >> RegisterMvfr0FieldFpspShift)
}

const (
	RegisterMvfr0FieldFpdpShift = 8
	RegisterMvfr0FieldFpdpMask  = 0xf00
)

// GetFpdp Indicates support for FP double-precision operations
func (r *RegisterMvfr0Type) GetFpdp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMvfr0FieldFpdpMask) >> RegisterMvfr0FieldFpdpShift)
}

const (
	RegisterMvfr0FieldFpdivideShift = 16
	RegisterMvfr0FieldFpdivideMask  = 0xf0000
)

// GetFpdivide Indicates the support for FP divide operations
func (r *RegisterMvfr0Type) GetFpdivide() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMvfr0FieldFpdivideMask) >> RegisterMvfr0FieldFpdivideShift)
}

const (
	RegisterMvfr0FieldFpsqrtShift = 20
	RegisterMvfr0FieldFpsqrtMask  = 0xf00000
)

// GetFpsqrt Indicates the support for FP square root operations
func (r *RegisterMvfr0Type) GetFpsqrt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMvfr0FieldFpsqrtMask) >> RegisterMvfr0FieldFpsqrtShift)
}

const (
	RegisterMvfr0FieldFproundShift = 28
	RegisterMvfr0FieldFproundMask  = 0xf0000000
)

// GetFpround Indicates the rounding modes supported by the FP Extension
func (r *RegisterMvfr0Type) GetFpround() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMvfr0FieldFproundMask) >> RegisterMvfr0FieldFproundShift)
}

// RegisterMvfr1Type Describes the features provided by the Floating-point Extension
type RegisterMvfr1Type uint32

func (r *RegisterMvfr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMvfr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMvfr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMvfr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMvfr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMvfr1FieldFpftzShift = 0
	RegisterMvfr1FieldFpftzMask  = 0xf
)

// GetFpftz Indicates whether subnormals are always flushed-to-zero
func (r *RegisterMvfr1Type) GetFpftz() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMvfr1FieldFpftzMask) >> RegisterMvfr1FieldFpftzShift)
}

const (
	RegisterMvfr1FieldFpdnanShift = 4
	RegisterMvfr1FieldFpdnanMask  = 0xf0
)

// GetFpdnan Indicates whether the FP hardware implementation supports NaN propagation
func (r *RegisterMvfr1Type) GetFpdnan() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMvfr1FieldFpdnanMask) >> RegisterMvfr1FieldFpdnanShift)
}

const (
	RegisterMvfr1FieldFphpShift = 24
	RegisterMvfr1FieldFphpMask  = 0xf000000
)

// GetFphp Indicates whether the FP Extension implements half-precision FP conversion instructions
func (r *RegisterMvfr1Type) GetFphp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMvfr1FieldFphpMask) >> RegisterMvfr1FieldFphpShift)
}

const (
	RegisterMvfr1FieldFmacShift = 28
	RegisterMvfr1FieldFmacMask  = 0xf0000000
)

// GetFmac Indicates whether the FP Extension implements the fused multiply accumulate instructions
func (r *RegisterMvfr1Type) GetFmac() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMvfr1FieldFmacMask) >> RegisterMvfr1FieldFmacShift)
}

// RegisterMvfr2Type Describes the features provided by the Floating-point Extension
type RegisterMvfr2Type uint32

func (r *RegisterMvfr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMvfr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMvfr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMvfr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMvfr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMvfr2FieldFpmiscShift = 4
	RegisterMvfr2FieldFpmiscMask  = 0xf0
)

// GetFpmisc Indicates support for miscellaneous FP features
func (r *RegisterMvfr2Type) GetFpmisc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMvfr2FieldFpmiscMask) >> RegisterMvfr2FieldFpmiscShift)
}

// RegisterDdevarchType Provides CoreSight discovery information for the SCS
type RegisterDdevarchType uint32

func (r *RegisterDdevarchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDdevarchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDdevarchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDdevarchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDdevarchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDdevarchFieldArchpartShift = 0
	RegisterDdevarchFieldArchpartMask  = 0xfff
)

// GetArchpart Defines the architecture of the component
func (r *RegisterDdevarchType) GetArchpart() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDdevarchFieldArchpartMask) >> RegisterDdevarchFieldArchpartShift)
}

const (
	RegisterDdevarchFieldArchverShift = 12
	RegisterDdevarchFieldArchverMask  = 0xf000
)

// GetArchver Defines the architecture version of the component
func (r *RegisterDdevarchType) GetArchver() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDdevarchFieldArchverMask) >> RegisterDdevarchFieldArchverShift)
}

const (
	RegisterDdevarchFieldRevisionShift = 16
	RegisterDdevarchFieldRevisionMask  = 0xf0000
)

// GetRevision Defines the architecture revision of the component
func (r *RegisterDdevarchType) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDdevarchFieldRevisionMask) >> RegisterDdevarchFieldRevisionShift)
}

const (
	RegisterDdevarchFieldPresentShift = 20
	RegisterDdevarchFieldPresentMask  = 0x100000
)

// GetPresent Defines that the DEVARCH register is present
func (r *RegisterDdevarchType) GetPresent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDdevarchFieldPresentMask) != 0
}

const (
	RegisterDdevarchFieldArchitectShift = 21
	RegisterDdevarchFieldArchitectMask  = 0xffe00000
)

// GetArchitect Defines the architect of the component. Bits [31:28] are the JEP106 continuation code (JEP106 bank ID, minus 1) and bits [27:21] are the JEP106 ID code.
func (r *RegisterDdevarchType) GetArchitect() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDdevarchFieldArchitectMask) >> RegisterDdevarchFieldArchitectShift)
}

// RegisterDdevtypeType Provides CoreSight discovery information for the SCS
type RegisterDdevtypeType uint32

func (r *RegisterDdevtypeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDdevtypeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDdevtypeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDdevtypeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDdevtypeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDdevtypeFieldMajorShift = 0
	RegisterDdevtypeFieldMajorMask  = 0xf
)

// GetMajor CoreSight major type
func (r *RegisterDdevtypeType) GetMajor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDdevtypeFieldMajorMask) >> RegisterDdevtypeFieldMajorShift)
}

const (
	RegisterDdevtypeFieldSubShift = 4
	RegisterDdevtypeFieldSubMask  = 0xf0
)

// GetSub Component sub-type
func (r *RegisterDdevtypeType) GetSub() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDdevtypeFieldSubMask) >> RegisterDdevtypeFieldSubShift)
}

// RegisterDpidr4Type Provides CoreSight discovery information for the SCS
type RegisterDpidr4Type uint32

func (r *RegisterDpidr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDpidr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDpidr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDpidr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDpidr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDpidr4FieldDes2Shift = 0
	RegisterDpidr4FieldDes2Mask  = 0xf
)

// GetDes2 See CoreSight Architecture Specification
func (r *RegisterDpidr4Type) GetDes2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDpidr4FieldDes2Mask) >> RegisterDpidr4FieldDes2Shift)
}

const (
	RegisterDpidr4FieldSizeShift = 4
	RegisterDpidr4FieldSizeMask  = 0xf0
)

// GetSize See CoreSight Architecture Specification
func (r *RegisterDpidr4Type) GetSize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDpidr4FieldSizeMask) >> RegisterDpidr4FieldSizeShift)
}

// RegisterDpidr5Type Provides CoreSight discovery information for the SCS
type RegisterDpidr5Type uint32

func (r *RegisterDpidr5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDpidr5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDpidr5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDpidr5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDpidr5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDpidr6Type Provides CoreSight discovery information for the SCS
type RegisterDpidr6Type uint32

func (r *RegisterDpidr6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDpidr6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDpidr6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDpidr6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDpidr6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDpidr7Type Provides CoreSight discovery information for the SCS
type RegisterDpidr7Type uint32

func (r *RegisterDpidr7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDpidr7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDpidr7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDpidr7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDpidr7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDpidr0Type Provides CoreSight discovery information for the SCS
type RegisterDpidr0Type uint32

func (r *RegisterDpidr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDpidr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDpidr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDpidr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDpidr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDpidr0FieldPart0Shift = 0
	RegisterDpidr0FieldPart0Mask  = 0xff
)

// GetPart0 See CoreSight Architecture Specification
func (r *RegisterDpidr0Type) GetPart0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDpidr0FieldPart0Mask) >> RegisterDpidr0FieldPart0Shift)
}

// RegisterDpidr1Type Provides CoreSight discovery information for the SCS
type RegisterDpidr1Type uint32

func (r *RegisterDpidr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDpidr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDpidr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDpidr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDpidr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDpidr1FieldPart1Shift = 0
	RegisterDpidr1FieldPart1Mask  = 0xf
)

// GetPart1 See CoreSight Architecture Specification
func (r *RegisterDpidr1Type) GetPart1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDpidr1FieldPart1Mask) >> RegisterDpidr1FieldPart1Shift)
}

const (
	RegisterDpidr1FieldDes0Shift = 4
	RegisterDpidr1FieldDes0Mask  = 0xf0
)

// GetDes0 See CoreSight Architecture Specification
func (r *RegisterDpidr1Type) GetDes0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDpidr1FieldDes0Mask) >> RegisterDpidr1FieldDes0Shift)
}

// RegisterDpidr2Type Provides CoreSight discovery information for the SCS
type RegisterDpidr2Type uint32

func (r *RegisterDpidr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDpidr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDpidr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDpidr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDpidr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDpidr2FieldDes1Shift = 0
	RegisterDpidr2FieldDes1Mask  = 0x7
)

// GetDes1 See CoreSight Architecture Specification
func (r *RegisterDpidr2Type) GetDes1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDpidr2FieldDes1Mask) >> RegisterDpidr2FieldDes1Shift)
}

const (
	RegisterDpidr2FieldJedecShift = 3
	RegisterDpidr2FieldJedecMask  = 0x8
)

// GetJedec See CoreSight Architecture Specification
func (r *RegisterDpidr2Type) GetJedec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDpidr2FieldJedecMask) != 0
}

const (
	RegisterDpidr2FieldRevisionShift = 4
	RegisterDpidr2FieldRevisionMask  = 0xf0
)

// GetRevision See CoreSight Architecture Specification
func (r *RegisterDpidr2Type) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDpidr2FieldRevisionMask) >> RegisterDpidr2FieldRevisionShift)
}

// RegisterDpidr3Type Provides CoreSight discovery information for the SCS
type RegisterDpidr3Type uint32

func (r *RegisterDpidr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDpidr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDpidr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDpidr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDpidr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDpidr3FieldCmodShift = 0
	RegisterDpidr3FieldCmodMask  = 0xf
)

// GetCmod See CoreSight Architecture Specification
func (r *RegisterDpidr3Type) GetCmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDpidr3FieldCmodMask) >> RegisterDpidr3FieldCmodShift)
}

const (
	RegisterDpidr3FieldRevandShift = 4
	RegisterDpidr3FieldRevandMask  = 0xf0
)

// GetRevand See CoreSight Architecture Specification
func (r *RegisterDpidr3Type) GetRevand() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDpidr3FieldRevandMask) >> RegisterDpidr3FieldRevandShift)
}

// RegisterDcidr0Type Provides CoreSight discovery information for the SCS
type RegisterDcidr0Type uint32

func (r *RegisterDcidr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcidr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcidr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcidr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcidr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcidr0FieldPrmbl0Shift = 0
	RegisterDcidr0FieldPrmbl0Mask  = 0xff
)

// GetPrmbl0 See CoreSight Architecture Specification
func (r *RegisterDcidr0Type) GetPrmbl0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcidr0FieldPrmbl0Mask) >> RegisterDcidr0FieldPrmbl0Shift)
}

// RegisterDcidr1Type Provides CoreSight discovery information for the SCS
type RegisterDcidr1Type uint32

func (r *RegisterDcidr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcidr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcidr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcidr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcidr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcidr1FieldPrmbl1Shift = 0
	RegisterDcidr1FieldPrmbl1Mask  = 0xf
)

// GetPrmbl1 See CoreSight Architecture Specification
func (r *RegisterDcidr1Type) GetPrmbl1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcidr1FieldPrmbl1Mask) >> RegisterDcidr1FieldPrmbl1Shift)
}

const (
	RegisterDcidr1FieldClassShift = 4
	RegisterDcidr1FieldClassMask  = 0xf0
)

// GetClass See CoreSight Architecture Specification
func (r *RegisterDcidr1Type) GetClass() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcidr1FieldClassMask) >> RegisterDcidr1FieldClassShift)
}

// RegisterDcidr2Type Provides CoreSight discovery information for the SCS
type RegisterDcidr2Type uint32

func (r *RegisterDcidr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcidr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcidr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcidr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcidr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcidr2FieldPrmbl2Shift = 0
	RegisterDcidr2FieldPrmbl2Mask  = 0xff
)

// GetPrmbl2 See CoreSight Architecture Specification
func (r *RegisterDcidr2Type) GetPrmbl2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcidr2FieldPrmbl2Mask) >> RegisterDcidr2FieldPrmbl2Shift)
}

// RegisterDcidr3Type Provides CoreSight discovery information for the SCS
type RegisterDcidr3Type uint32

func (r *RegisterDcidr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDcidr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDcidr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDcidr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDcidr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDcidr3FieldPrmbl3Shift = 0
	RegisterDcidr3FieldPrmbl3Mask  = 0xff
)

// GetPrmbl3 See CoreSight Architecture Specification
func (r *RegisterDcidr3Type) GetPrmbl3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDcidr3FieldPrmbl3Mask) >> RegisterDcidr3FieldPrmbl3Shift)
}

// RegisterTrcprgctlrType Programming Control Register
type RegisterTrcprgctlrType uint32

func (r *RegisterTrcprgctlrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcprgctlrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcprgctlrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcprgctlrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcprgctlrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcprgctlrFieldEnShift = 0
	RegisterTrcprgctlrFieldEnMask  = 0x1
)

// GetEn Trace Unit Enable
func (r *RegisterTrcprgctlrType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcprgctlrFieldEnMask) != 0
}

// SetEn Trace Unit Enable
func (r *RegisterTrcprgctlrType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcprgctlrFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcprgctlrFieldEnMask)
	}
}

// RegisterTrcstatrType The TRCSTATR indicates the ETM-Teal status
type RegisterTrcstatrType uint32

func (r *RegisterTrcstatrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcstatrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcstatrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcstatrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcstatrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcstatrFieldIdleShift = 0
	RegisterTrcstatrFieldIdleMask  = 0x1
)

// GetIdle Indicates that the trace unit is inactive
func (r *RegisterTrcstatrType) GetIdle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcstatrFieldIdleMask) != 0
}

const (
	RegisterTrcstatrFieldPmstableShift = 1
	RegisterTrcstatrFieldPmstableMask  = 0x2
)

// GetPmstable Indicates whether the ETM-Teal registers are stable and can be read
func (r *RegisterTrcstatrType) GetPmstable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcstatrFieldPmstableMask) != 0
}

// RegisterTrcconfigrType The TRCCONFIGR sets the basic tracing options for the trace unit
type RegisterTrcconfigrType uint32

func (r *RegisterTrcconfigrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcconfigrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcconfigrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcconfigrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcconfigrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcconfigrFieldBbShift = 3
	RegisterTrcconfigrFieldBbMask  = 0x8
)

// GetBb Branch broadcast mode
func (r *RegisterTrcconfigrType) GetBb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcconfigrFieldBbMask) != 0
}

// SetBb Branch broadcast mode
func (r *RegisterTrcconfigrType) SetBb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcconfigrFieldBbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcconfigrFieldBbMask)
	}
}

const (
	RegisterTrcconfigrFieldCciShift = 4
	RegisterTrcconfigrFieldCciMask  = 0x10
)

// GetCci Cycle counting in instruction trace
func (r *RegisterTrcconfigrType) GetCci() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcconfigrFieldCciMask) != 0
}

// SetCci Cycle counting in instruction trace
func (r *RegisterTrcconfigrType) SetCci(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcconfigrFieldCciMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcconfigrFieldCciMask)
	}
}

const (
	RegisterTrcconfigrFieldCondShift = 5
	RegisterTrcconfigrFieldCondMask  = 0x7e0
)

// GetCond Conditional instruction tracing
func (r *RegisterTrcconfigrType) GetCond() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcconfigrFieldCondMask) >> RegisterTrcconfigrFieldCondShift)
}

// SetCond Conditional instruction tracing
func (r *RegisterTrcconfigrType) SetCond(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrcconfigrFieldCondMask)|(uint32(value)<<RegisterTrcconfigrFieldCondShift))
}

const (
	RegisterTrcconfigrFieldTsShift = 11
	RegisterTrcconfigrFieldTsMask  = 0x800
)

// GetTs Global timestamp tracing
func (r *RegisterTrcconfigrType) GetTs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcconfigrFieldTsMask) != 0
}

// SetTs Global timestamp tracing
func (r *RegisterTrcconfigrType) SetTs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcconfigrFieldTsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcconfigrFieldTsMask)
	}
}

const (
	RegisterTrcconfigrFieldRsShift = 12
	RegisterTrcconfigrFieldRsMask  = 0x1000
)

// GetRs Return stack enable
func (r *RegisterTrcconfigrType) GetRs() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcconfigrFieldRsMask) != 0
}

// SetRs Return stack enable
func (r *RegisterTrcconfigrType) SetRs(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcconfigrFieldRsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcconfigrFieldRsMask)
	}
}

// RegisterTrceventctl0rType The TRCEVENTCTL0R controls the tracing of events in the trace stream. The events also drive the ETM-Teal external outputs.
type RegisterTrceventctl0rType uint32

func (r *RegisterTrceventctl0rType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrceventctl0rType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrceventctl0rType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrceventctl0rType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrceventctl0rType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrceventctl0rFieldSel0Shift = 0
	RegisterTrceventctl0rFieldSel0Mask  = 0x7
)

// GetSel0 Selects the resource number, based on the value of TYPE0: When TYPE1 is 0, selects a single selected resource from 0-15 defined by SEL0[2:0]. When TYPE1 is 1, selects a Boolean combined resource pair from 0-7 defined by SEL0[2:0]
func (r *RegisterTrceventctl0rType) GetSel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrceventctl0rFieldSel0Mask) >> RegisterTrceventctl0rFieldSel0Shift)
}

// SetSel0 Selects the resource number, based on the value of TYPE0: When TYPE1 is 0, selects a single selected resource from 0-15 defined by SEL0[2:0]. When TYPE1 is 1, selects a Boolean combined resource pair from 0-7 defined by SEL0[2:0]
func (r *RegisterTrceventctl0rType) SetSel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrceventctl0rFieldSel0Mask)|(uint32(value)<<RegisterTrceventctl0rFieldSel0Shift))
}

const (
	RegisterTrceventctl0rFieldType0Shift = 7
	RegisterTrceventctl0rFieldType0Mask  = 0x80
)

// GetType0 Selects the resource type for event 0
func (r *RegisterTrceventctl0rType) GetType0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrceventctl0rFieldType0Mask) != 0
}

// SetType0 Selects the resource type for event 0
func (r *RegisterTrceventctl0rType) SetType0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrceventctl0rFieldType0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrceventctl0rFieldType0Mask)
	}
}

const (
	RegisterTrceventctl0rFieldSel1Shift = 8
	RegisterTrceventctl0rFieldSel1Mask  = 0x700
)

// GetSel1 Selects the resource number, based on the value of TYPE1: When TYPE1 is 0, selects a single selected resource from 0-15 defined by SEL1[2:0]. When TYPE1 is 1, selects a Boolean combined resource pair from 0-7 defined by SEL1[2:0]
func (r *RegisterTrceventctl0rType) GetSel1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrceventctl0rFieldSel1Mask) >> RegisterTrceventctl0rFieldSel1Shift)
}

// SetSel1 Selects the resource number, based on the value of TYPE1: When TYPE1 is 0, selects a single selected resource from 0-15 defined by SEL1[2:0]. When TYPE1 is 1, selects a Boolean combined resource pair from 0-7 defined by SEL1[2:0]
func (r *RegisterTrceventctl0rType) SetSel1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrceventctl0rFieldSel1Mask)|(uint32(value)<<RegisterTrceventctl0rFieldSel1Shift))
}

const (
	RegisterTrceventctl0rFieldType1Shift = 15
	RegisterTrceventctl0rFieldType1Mask  = 0x8000
)

// GetType1 Selects the resource type for event 1
func (r *RegisterTrceventctl0rType) GetType1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrceventctl0rFieldType1Mask) != 0
}

// SetType1 Selects the resource type for event 1
func (r *RegisterTrceventctl0rType) SetType1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrceventctl0rFieldType1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrceventctl0rFieldType1Mask)
	}
}

// RegisterTrceventctl1rType The TRCEVENTCTL1R controls how the events selected by TRCEVENTCTL0R behave
type RegisterTrceventctl1rType uint32

func (r *RegisterTrceventctl1rType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrceventctl1rType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrceventctl1rType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrceventctl1rType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrceventctl1rType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrceventctl1rFieldInsten0Shift = 0
	RegisterTrceventctl1rFieldInsten0Mask  = 0x1
)

// GetInsten0 One bit per event, to enable generation of an event element in the instruction trace stream when the selected event occurs
func (r *RegisterTrceventctl1rType) GetInsten0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrceventctl1rFieldInsten0Mask) != 0
}

// SetInsten0 One bit per event, to enable generation of an event element in the instruction trace stream when the selected event occurs
func (r *RegisterTrceventctl1rType) SetInsten0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrceventctl1rFieldInsten0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrceventctl1rFieldInsten0Mask)
	}
}

const (
	RegisterTrceventctl1rFieldInsten1Shift = 1
	RegisterTrceventctl1rFieldInsten1Mask  = 0x2
)

// GetInsten1 One bit per event, to enable generation of an event element in the instruction trace stream when the selected event occurs
func (r *RegisterTrceventctl1rType) GetInsten1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrceventctl1rFieldInsten1Mask) != 0
}

// SetInsten1 One bit per event, to enable generation of an event element in the instruction trace stream when the selected event occurs
func (r *RegisterTrceventctl1rType) SetInsten1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrceventctl1rFieldInsten1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrceventctl1rFieldInsten1Mask)
	}
}

const (
	RegisterTrceventctl1rFieldAtbShift = 11
	RegisterTrceventctl1rFieldAtbMask  = 0x800
)

// GetAtb ATB enabled
func (r *RegisterTrceventctl1rType) GetAtb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrceventctl1rFieldAtbMask) != 0
}

// SetAtb ATB enabled
func (r *RegisterTrceventctl1rType) SetAtb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrceventctl1rFieldAtbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrceventctl1rFieldAtbMask)
	}
}

const (
	RegisterTrceventctl1rFieldLpoverrideShift = 12
	RegisterTrceventctl1rFieldLpoverrideMask  = 0x1000
)

// GetLpoverride Low power state behavior override
func (r *RegisterTrceventctl1rType) GetLpoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrceventctl1rFieldLpoverrideMask) != 0
}

// SetLpoverride Low power state behavior override
func (r *RegisterTrceventctl1rType) SetLpoverride(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrceventctl1rFieldLpoverrideMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrceventctl1rFieldLpoverrideMask)
	}
}

// RegisterTrcstallctlrType The TRCSTALLCTLR enables ETM-Teal to stall the processor if the ETM-Teal FIFO goes over the programmed level to minimize risk of overflow
type RegisterTrcstallctlrType uint32

func (r *RegisterTrcstallctlrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcstallctlrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcstallctlrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcstallctlrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcstallctlrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcstallctlrFieldLevelShift = 2
	RegisterTrcstallctlrFieldLevelMask  = 0xc
)

// GetLevel Threshold at which stalling becomes active. This provides four levels. This level can be varied to optimize the level of invasion caused by stalling, balanced against the risk of a FIFO overflow
func (r *RegisterTrcstallctlrType) GetLevel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcstallctlrFieldLevelMask) >> RegisterTrcstallctlrFieldLevelShift)
}

// SetLevel Threshold at which stalling becomes active. This provides four levels. This level can be varied to optimize the level of invasion caused by stalling, balanced against the risk of a FIFO overflow
func (r *RegisterTrcstallctlrType) SetLevel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrcstallctlrFieldLevelMask)|(uint32(value)<<RegisterTrcstallctlrFieldLevelShift))
}

const (
	RegisterTrcstallctlrFieldIstallShift = 8
	RegisterTrcstallctlrFieldIstallMask  = 0x100
)

// GetIstall Stall processor based on instruction trace buffer space
func (r *RegisterTrcstallctlrType) GetIstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcstallctlrFieldIstallMask) != 0
}

// SetIstall Stall processor based on instruction trace buffer space
func (r *RegisterTrcstallctlrType) SetIstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcstallctlrFieldIstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcstallctlrFieldIstallMask)
	}
}

const (
	RegisterTrcstallctlrFieldInstpriorityShift = 10
	RegisterTrcstallctlrFieldInstpriorityMask  = 0x400
)

// GetInstpriority Reserved, RES0
func (r *RegisterTrcstallctlrType) GetInstpriority() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcstallctlrFieldInstpriorityMask) != 0
}

// RegisterTrctsctlrType The TRCTSCTLR controls the insertion of global timestamps into the trace stream. A timestamp is always inserted into the instruction trace stream
type RegisterTrctsctlrType uint32

func (r *RegisterTrctsctlrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrctsctlrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrctsctlrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrctsctlrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrctsctlrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrctsctlrFieldSel0Shift = 0
	RegisterTrctsctlrFieldSel0Mask  = 0x3
)

// GetSel0 Selects the resource number, based on the value of TYPE0: When TYPE1 is 0, selects a single selected resource from 0-15 defined by SEL0[2:0]. When TYPE1 is 1, selects a Boolean combined resource pair from 0-7 defined by SEL0[2:0]
func (r *RegisterTrctsctlrType) GetSel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrctsctlrFieldSel0Mask) >> RegisterTrctsctlrFieldSel0Shift)
}

// SetSel0 Selects the resource number, based on the value of TYPE0: When TYPE1 is 0, selects a single selected resource from 0-15 defined by SEL0[2:0]. When TYPE1 is 1, selects a Boolean combined resource pair from 0-7 defined by SEL0[2:0]
func (r *RegisterTrctsctlrType) SetSel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrctsctlrFieldSel0Mask)|(uint32(value)<<RegisterTrctsctlrFieldSel0Shift))
}

const (
	RegisterTrctsctlrFieldType0Shift = 7
	RegisterTrctsctlrFieldType0Mask  = 0x80
)

// GetType0 Selects the resource type for event 0
func (r *RegisterTrctsctlrType) GetType0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrctsctlrFieldType0Mask) != 0
}

// SetType0 Selects the resource type for event 0
func (r *RegisterTrctsctlrType) SetType0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrctsctlrFieldType0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrctsctlrFieldType0Mask)
	}
}

// RegisterTrcsyncprType The TRCSYNCPR specifies the period of trace synchronization of the trace streams. TRCSYNCPR defines a number of bytes of trace between requests for trace synchronization. This value is always a power of two
type RegisterTrcsyncprType uint32

func (r *RegisterTrcsyncprType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcsyncprType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcsyncprType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcsyncprType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcsyncprType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcsyncprFieldPeriodShift = 0
	RegisterTrcsyncprFieldPeriodMask  = 0x1f
)

// GetPeriod Defines the number of bytes of trace between trace synchronization requests as a total of the number of bytes generated by the instruction stream. The number of bytes is 2N where N is the value of this field: - A value of zero disables these periodic trace synchronization requests, but does not disable other trace synchronization requests. - The minimum value that can be programmed, other than zero, is 8, providing a minimum trace synchronization period of 256 bytes. - The maximum value is 20, providing a maximum trace synchronization period of 2^20 bytes
func (r *RegisterTrcsyncprType) GetPeriod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcsyncprFieldPeriodMask) >> RegisterTrcsyncprFieldPeriodShift)
}

// RegisterTrcccctlrType The TRCCCCTLR sets the threshold value for instruction trace cycle counting. The threshold represents the minimum interval between cycle count trace packets
type RegisterTrcccctlrType uint32

func (r *RegisterTrcccctlrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcccctlrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcccctlrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcccctlrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcccctlrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcccctlrFieldThresholdShift = 0
	RegisterTrcccctlrFieldThresholdMask  = 0xfff
)

// GetThreshold Instruction trace cycle count threshold
func (r *RegisterTrcccctlrType) GetThreshold() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrcccctlrFieldThresholdMask) >> RegisterTrcccctlrFieldThresholdShift)
}

// SetThreshold Instruction trace cycle count threshold
func (r *RegisterTrcccctlrType) SetThreshold(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrcccctlrFieldThresholdMask)|(uint32(value)<<RegisterTrcccctlrFieldThresholdShift))
}

// RegisterTrcvictlrType The TRCVICTLR controls instruction trace filtering
type RegisterTrcvictlrType uint32

func (r *RegisterTrcvictlrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcvictlrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcvictlrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcvictlrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcvictlrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcvictlrFieldSel0Shift = 0
	RegisterTrcvictlrFieldSel0Mask  = 0x3
)

// GetSel0 Selects the resource number, based on the value of TYPE0: When TYPE1 is 0, selects a single selected resource from 0-15 defined by SEL0[2:0]. When TYPE1 is 1, selects a Boolean combined resource pair from 0-7 defined by SEL0[2:0]
func (r *RegisterTrcvictlrType) GetSel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcvictlrFieldSel0Mask) >> RegisterTrcvictlrFieldSel0Shift)
}

// SetSel0 Selects the resource number, based on the value of TYPE0: When TYPE1 is 0, selects a single selected resource from 0-15 defined by SEL0[2:0]. When TYPE1 is 1, selects a Boolean combined resource pair from 0-7 defined by SEL0[2:0]
func (r *RegisterTrcvictlrType) SetSel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrcvictlrFieldSel0Mask)|(uint32(value)<<RegisterTrcvictlrFieldSel0Shift))
}

const (
	RegisterTrcvictlrFieldType0Shift = 7
	RegisterTrcvictlrFieldType0Mask  = 0x80
)

// GetType0 Selects the resource type for event 0
func (r *RegisterTrcvictlrType) GetType0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcvictlrFieldType0Mask) != 0
}

// SetType0 Selects the resource type for event 0
func (r *RegisterTrcvictlrType) SetType0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcvictlrFieldType0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcvictlrFieldType0Mask)
	}
}

const (
	RegisterTrcvictlrFieldSsstatusShift = 9
	RegisterTrcvictlrFieldSsstatusMask  = 0x200
)

// GetSsstatus Indicates the current status of the start/stop logic
func (r *RegisterTrcvictlrType) GetSsstatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcvictlrFieldSsstatusMask) != 0
}

// SetSsstatus Indicates the current status of the start/stop logic
func (r *RegisterTrcvictlrType) SetSsstatus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcvictlrFieldSsstatusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcvictlrFieldSsstatusMask)
	}
}

const (
	RegisterTrcvictlrFieldTrcresetShift = 10
	RegisterTrcvictlrFieldTrcresetMask  = 0x400
)

// GetTrcreset Selects whether a reset exception must always be traced
func (r *RegisterTrcvictlrType) GetTrcreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcvictlrFieldTrcresetMask) != 0
}

// SetTrcreset Selects whether a reset exception must always be traced
func (r *RegisterTrcvictlrType) SetTrcreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcvictlrFieldTrcresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcvictlrFieldTrcresetMask)
	}
}

const (
	RegisterTrcvictlrFieldTrcerrShift = 11
	RegisterTrcvictlrFieldTrcerrMask  = 0x800
)

// GetTrcerr Selects whether a system error exception must always be traced
func (r *RegisterTrcvictlrType) GetTrcerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcvictlrFieldTrcerrMask) != 0
}

// SetTrcerr Selects whether a system error exception must always be traced
func (r *RegisterTrcvictlrType) SetTrcerr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcvictlrFieldTrcerrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcvictlrFieldTrcerrMask)
	}
}

const (
	RegisterTrcvictlrFieldExlevels0Shift = 16
	RegisterTrcvictlrFieldExlevels0Mask  = 0x10000
)

// GetExlevels0 In Secure state, each bit controls whether instruction tracing is enabled for the corresponding exception level
func (r *RegisterTrcvictlrType) GetExlevels0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcvictlrFieldExlevels0Mask) != 0
}

// SetExlevels0 In Secure state, each bit controls whether instruction tracing is enabled for the corresponding exception level
func (r *RegisterTrcvictlrType) SetExlevels0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcvictlrFieldExlevels0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcvictlrFieldExlevels0Mask)
	}
}

const (
	RegisterTrcvictlrFieldExlevels3Shift = 19
	RegisterTrcvictlrFieldExlevels3Mask  = 0x80000
)

// GetExlevels3 In Secure state, each bit controls whether instruction tracing is enabled for the corresponding exception level
func (r *RegisterTrcvictlrType) GetExlevels3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcvictlrFieldExlevels3Mask) != 0
}

// SetExlevels3 In Secure state, each bit controls whether instruction tracing is enabled for the corresponding exception level
func (r *RegisterTrcvictlrType) SetExlevels3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcvictlrFieldExlevels3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcvictlrFieldExlevels3Mask)
	}
}

// RegisterTrccntrldvr0Type The TRCCNTRLDVR defines the reload value for the reduced function counter
type RegisterTrccntrldvr0Type uint32

func (r *RegisterTrccntrldvr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrccntrldvr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrccntrldvr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrccntrldvr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrccntrldvr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrccntrldvr0FieldValueShift = 0
	RegisterTrccntrldvr0FieldValueMask  = 0xffff
)

// GetValue Defines the reload value for the counter. This value is loaded into the counter each time the reload event occurs
func (r *RegisterTrccntrldvr0Type) GetValue() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrccntrldvr0FieldValueMask) >> RegisterTrccntrldvr0FieldValueShift)
}

// SetValue Defines the reload value for the counter. This value is loaded into the counter each time the reload event occurs
func (r *RegisterTrccntrldvr0Type) SetValue(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrccntrldvr0FieldValueMask)|(uint32(value)<<RegisterTrccntrldvr0FieldValueShift))
}

// RegisterTrcidr8Type TRCIDR8
type RegisterTrcidr8Type uint32

func (r *RegisterTrcidr8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcidr8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcidr8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcidr8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcidr8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcidr8FieldMaxspecShift = 0
	RegisterTrcidr8FieldMaxspecMask  = 0xffffffff
)

// GetMaxspec reads as `ImpDef
func (r *RegisterTrcidr8Type) GetMaxspec() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr8FieldMaxspecMask) >> RegisterTrcidr8FieldMaxspecShift)
}

// RegisterTrcidr9Type TRCIDR9
type RegisterTrcidr9Type uint32

func (r *RegisterTrcidr9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcidr9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcidr9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcidr9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcidr9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcidr9FieldNump0keyShift = 0
	RegisterTrcidr9FieldNump0keyMask  = 0xffffffff
)

// GetNump0key reads as `ImpDef
func (r *RegisterTrcidr9Type) GetNump0key() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr9FieldNump0keyMask) >> RegisterTrcidr9FieldNump0keyShift)
}

// RegisterTrcidr10Type TRCIDR10
type RegisterTrcidr10Type uint32

func (r *RegisterTrcidr10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcidr10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcidr10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcidr10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcidr10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcidr10FieldNump1keyShift = 0
	RegisterTrcidr10FieldNump1keyMask  = 0xffffffff
)

// GetNump1key reads as `ImpDef
func (r *RegisterTrcidr10Type) GetNump1key() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr10FieldNump1keyMask) >> RegisterTrcidr10FieldNump1keyShift)
}

// RegisterTrcidr11Type TRCIDR11
type RegisterTrcidr11Type uint32

func (r *RegisterTrcidr11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcidr11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcidr11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcidr11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcidr11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcidr11FieldNump1spcShift = 0
	RegisterTrcidr11FieldNump1spcMask  = 0xffffffff
)

// GetNump1spc reads as `ImpDef
func (r *RegisterTrcidr11Type) GetNump1spc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr11FieldNump1spcMask) >> RegisterTrcidr11FieldNump1spcShift)
}

// RegisterTrcidr12Type TRCIDR12
type RegisterTrcidr12Type uint32

func (r *RegisterTrcidr12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcidr12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcidr12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcidr12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcidr12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcidr12FieldNumcondkeyShift = 0
	RegisterTrcidr12FieldNumcondkeyMask  = 0xffffffff
)

// GetNumcondkey reads as `ImpDef
func (r *RegisterTrcidr12Type) GetNumcondkey() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr12FieldNumcondkeyMask) >> RegisterTrcidr12FieldNumcondkeyShift)
}

// RegisterTrcidr13Type TRCIDR13
type RegisterTrcidr13Type uint32

func (r *RegisterTrcidr13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcidr13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcidr13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcidr13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcidr13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcidr13FieldNumcondspcShift = 0
	RegisterTrcidr13FieldNumcondspcMask  = 0xffffffff
)

// GetNumcondspc reads as `ImpDef
func (r *RegisterTrcidr13Type) GetNumcondspc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr13FieldNumcondspcMask) >> RegisterTrcidr13FieldNumcondspcShift)
}

// RegisterTrcimspecType The TRCIMSPEC shows the presence of any IMPLEMENTATION SPECIFIC features, and enables any features that are provided
type RegisterTrcimspecType uint32

func (r *RegisterTrcimspecType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcimspecType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcimspecType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcimspecType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcimspecType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcimspecFieldSupportShift = 0
	RegisterTrcimspecFieldSupportMask  = 0xf
)

// GetSupport Reserved, RES0
func (r *RegisterTrcimspecType) GetSupport() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcimspecFieldSupportMask) >> RegisterTrcimspecFieldSupportShift)
}

// RegisterTrcidr0Type TRCIDR0
type RegisterTrcidr0Type uint32

func (r *RegisterTrcidr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcidr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcidr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcidr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcidr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcidr0FieldRes1Shift = 0
	RegisterTrcidr0FieldRes1Mask  = 0x1
)

// GetRes1 Reserved, RES1
func (r *RegisterTrcidr0Type) GetRes1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr0FieldRes1Mask) != 0
}

const (
	RegisterTrcidr0FieldInstp0Shift = 1
	RegisterTrcidr0FieldInstp0Mask  = 0x6
)

// GetInstp0 reads as `ImpDef
func (r *RegisterTrcidr0Type) GetInstp0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr0FieldInstp0Mask) >> RegisterTrcidr0FieldInstp0Shift)
}

const (
	RegisterTrcidr0FieldTrcdataShift = 3
	RegisterTrcidr0FieldTrcdataMask  = 0x18
)

// GetTrcdata reads as `ImpDef
func (r *RegisterTrcidr0Type) GetTrcdata() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr0FieldTrcdataMask) >> RegisterTrcidr0FieldTrcdataShift)
}

const (
	RegisterTrcidr0FieldTrcbbShift = 5
	RegisterTrcidr0FieldTrcbbMask  = 0x20
)

// GetTrcbb reads as `ImpDef
func (r *RegisterTrcidr0Type) GetTrcbb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr0FieldTrcbbMask) != 0
}

const (
	RegisterTrcidr0FieldTrccondShift = 6
	RegisterTrcidr0FieldTrccondMask  = 0x40
)

// GetTrccond reads as `ImpDef
func (r *RegisterTrcidr0Type) GetTrccond() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr0FieldTrccondMask) != 0
}

const (
	RegisterTrcidr0FieldTrccciShift = 7
	RegisterTrcidr0FieldTrccciMask  = 0x80
)

// GetTrccci reads as `ImpDef
func (r *RegisterTrcidr0Type) GetTrccci() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr0FieldTrccciMask) != 0
}

const (
	RegisterTrcidr0FieldRetstackShift = 9
	RegisterTrcidr0FieldRetstackMask  = 0x200
)

// GetRetstack reads as `ImpDef
func (r *RegisterTrcidr0Type) GetRetstack() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr0FieldRetstackMask) != 0
}

const (
	RegisterTrcidr0FieldNumeventShift = 10
	RegisterTrcidr0FieldNumeventMask  = 0xc00
)

// GetNumevent reads as `ImpDef
func (r *RegisterTrcidr0Type) GetNumevent() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr0FieldNumeventMask) >> RegisterTrcidr0FieldNumeventShift)
}

const (
	RegisterTrcidr0FieldCondtypeShift = 12
	RegisterTrcidr0FieldCondtypeMask  = 0x3000
)

// GetCondtype reads as `ImpDef
func (r *RegisterTrcidr0Type) GetCondtype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr0FieldCondtypeMask) >> RegisterTrcidr0FieldCondtypeShift)
}

const (
	RegisterTrcidr0FieldQfiltShift = 14
	RegisterTrcidr0FieldQfiltMask  = 0x4000
)

// GetQfilt reads as `ImpDef
func (r *RegisterTrcidr0Type) GetQfilt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr0FieldQfiltMask) != 0
}

const (
	RegisterTrcidr0FieldQsuppShift = 15
	RegisterTrcidr0FieldQsuppMask  = 0x18000
)

// GetQsupp reads as `ImpDef
func (r *RegisterTrcidr0Type) GetQsupp() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr0FieldQsuppMask) >> RegisterTrcidr0FieldQsuppShift)
}

const (
	RegisterTrcidr0FieldTrcexdataShift = 17
	RegisterTrcidr0FieldTrcexdataMask  = 0x20000
)

// GetTrcexdata reads as `ImpDef
func (r *RegisterTrcidr0Type) GetTrcexdata() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr0FieldTrcexdataMask) != 0
}

const (
	RegisterTrcidr0FieldTssizeShift = 24
	RegisterTrcidr0FieldTssizeMask  = 0x1f000000
)

// GetTssize reads as `ImpDef
func (r *RegisterTrcidr0Type) GetTssize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr0FieldTssizeMask) >> RegisterTrcidr0FieldTssizeShift)
}

const (
	RegisterTrcidr0FieldCommoptShift = 29
	RegisterTrcidr0FieldCommoptMask  = 0x20000000
)

// GetCommopt reads as `ImpDef
func (r *RegisterTrcidr0Type) GetCommopt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr0FieldCommoptMask) != 0
}

// RegisterTrcidr1Type TRCIDR1
type RegisterTrcidr1Type uint32

func (r *RegisterTrcidr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcidr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcidr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcidr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcidr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcidr1FieldRevisionShift = 0
	RegisterTrcidr1FieldRevisionMask  = 0xf
)

// GetRevision reads as `ImpDef
func (r *RegisterTrcidr1Type) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr1FieldRevisionMask) >> RegisterTrcidr1FieldRevisionShift)
}

const (
	RegisterTrcidr1FieldTrcarchminShift = 4
	RegisterTrcidr1FieldTrcarchminMask  = 0xf0
)

// GetTrcarchmin reads as 0b0000
func (r *RegisterTrcidr1Type) GetTrcarchmin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr1FieldTrcarchminMask) >> RegisterTrcidr1FieldTrcarchminShift)
}

const (
	RegisterTrcidr1FieldTrcarchmajShift = 8
	RegisterTrcidr1FieldTrcarchmajMask  = 0xf00
)

// GetTrcarchmaj reads as 0b0100
func (r *RegisterTrcidr1Type) GetTrcarchmaj() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr1FieldTrcarchmajMask) >> RegisterTrcidr1FieldTrcarchmajShift)
}

const (
	RegisterTrcidr1FieldRes1Shift = 12
	RegisterTrcidr1FieldRes1Mask  = 0xf000
)

// GetRes1 Reserved, RES1
func (r *RegisterTrcidr1Type) GetRes1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr1FieldRes1Mask) >> RegisterTrcidr1FieldRes1Shift)
}

const (
	RegisterTrcidr1FieldDesignerShift = 24
	RegisterTrcidr1FieldDesignerMask  = 0xff000000
)

// GetDesigner reads as `ImpDef
func (r *RegisterTrcidr1Type) GetDesigner() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr1FieldDesignerMask) >> RegisterTrcidr1FieldDesignerShift)
}

// RegisterTrcidr2Type TRCIDR2
type RegisterTrcidr2Type uint32

func (r *RegisterTrcidr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcidr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcidr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcidr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcidr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcidr2FieldIasizeShift = 0
	RegisterTrcidr2FieldIasizeMask  = 0x1f
)

// GetIasize reads as `ImpDef
func (r *RegisterTrcidr2Type) GetIasize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr2FieldIasizeMask) >> RegisterTrcidr2FieldIasizeShift)
}

const (
	RegisterTrcidr2FieldCidsizeShift = 5
	RegisterTrcidr2FieldCidsizeMask  = 0x3e0
)

// GetCidsize reads as `ImpDef
func (r *RegisterTrcidr2Type) GetCidsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr2FieldCidsizeMask) >> RegisterTrcidr2FieldCidsizeShift)
}

const (
	RegisterTrcidr2FieldVmidsizeShift = 10
	RegisterTrcidr2FieldVmidsizeMask  = 0x7c00
)

// GetVmidsize reads as `ImpDef
func (r *RegisterTrcidr2Type) GetVmidsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr2FieldVmidsizeMask) >> RegisterTrcidr2FieldVmidsizeShift)
}

const (
	RegisterTrcidr2FieldDasizeShift = 15
	RegisterTrcidr2FieldDasizeMask  = 0xf8000
)

// GetDasize reads as `ImpDef
func (r *RegisterTrcidr2Type) GetDasize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr2FieldDasizeMask) >> RegisterTrcidr2FieldDasizeShift)
}

const (
	RegisterTrcidr2FieldDvsizeShift = 20
	RegisterTrcidr2FieldDvsizeMask  = 0x1f00000
)

// GetDvsize reads as `ImpDef
func (r *RegisterTrcidr2Type) GetDvsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr2FieldDvsizeMask) >> RegisterTrcidr2FieldDvsizeShift)
}

const (
	RegisterTrcidr2FieldCcsizeShift = 25
	RegisterTrcidr2FieldCcsizeMask  = 0x1e000000
)

// GetCcsize reads as `ImpDef
func (r *RegisterTrcidr2Type) GetCcsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr2FieldCcsizeMask) >> RegisterTrcidr2FieldCcsizeShift)
}

// RegisterTrcidr3Type TRCIDR3
type RegisterTrcidr3Type uint32

func (r *RegisterTrcidr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcidr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcidr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcidr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcidr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcidr3FieldCcitminShift = 0
	RegisterTrcidr3FieldCcitminMask  = 0xfff
)

// GetCcitmin reads as `ImpDef
func (r *RegisterTrcidr3Type) GetCcitmin() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr3FieldCcitminMask) >> RegisterTrcidr3FieldCcitminShift)
}

const (
	RegisterTrcidr3FieldExlevelsShift = 16
	RegisterTrcidr3FieldExlevelsMask  = 0xf0000
)

// GetExlevels reads as `ImpDef
func (r *RegisterTrcidr3Type) GetExlevels() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr3FieldExlevelsMask) >> RegisterTrcidr3FieldExlevelsShift)
}

const (
	RegisterTrcidr3FieldExlevelnsShift = 20
	RegisterTrcidr3FieldExlevelnsMask  = 0xf00000
)

// GetExlevelns reads as `ImpDef
func (r *RegisterTrcidr3Type) GetExlevelns() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr3FieldExlevelnsMask) >> RegisterTrcidr3FieldExlevelnsShift)
}

const (
	RegisterTrcidr3FieldTrcerrShift = 24
	RegisterTrcidr3FieldTrcerrMask  = 0x1000000
)

// GetTrcerr reads as `ImpDef
func (r *RegisterTrcidr3Type) GetTrcerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr3FieldTrcerrMask) != 0
}

const (
	RegisterTrcidr3FieldSyncprShift = 25
	RegisterTrcidr3FieldSyncprMask  = 0x2000000
)

// GetSyncpr reads as `ImpDef
func (r *RegisterTrcidr3Type) GetSyncpr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr3FieldSyncprMask) != 0
}

const (
	RegisterTrcidr3FieldStallctlShift = 26
	RegisterTrcidr3FieldStallctlMask  = 0x4000000
)

// GetStallctl reads as `ImpDef
func (r *RegisterTrcidr3Type) GetStallctl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr3FieldStallctlMask) != 0
}

const (
	RegisterTrcidr3FieldSysstallShift = 27
	RegisterTrcidr3FieldSysstallMask  = 0x8000000
)

// GetSysstall reads as `ImpDef
func (r *RegisterTrcidr3Type) GetSysstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr3FieldSysstallMask) != 0
}

const (
	RegisterTrcidr3FieldNumprocShift = 28
	RegisterTrcidr3FieldNumprocMask  = 0x70000000
)

// GetNumproc reads as `ImpDef
func (r *RegisterTrcidr3Type) GetNumproc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr3FieldNumprocMask) >> RegisterTrcidr3FieldNumprocShift)
}

const (
	RegisterTrcidr3FieldNooverflowShift = 31
	RegisterTrcidr3FieldNooverflowMask  = 0x80000000
)

// GetNooverflow reads as `ImpDef
func (r *RegisterTrcidr3Type) GetNooverflow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr3FieldNooverflowMask) != 0
}

// RegisterTrcidr4Type TRCIDR4
type RegisterTrcidr4Type uint32

func (r *RegisterTrcidr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcidr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcidr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcidr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcidr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcidr4FieldNumacpairsShift = 0
	RegisterTrcidr4FieldNumacpairsMask  = 0xf
)

// GetNumacpairs reads as `ImpDef
func (r *RegisterTrcidr4Type) GetNumacpairs() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr4FieldNumacpairsMask) >> RegisterTrcidr4FieldNumacpairsShift)
}

const (
	RegisterTrcidr4FieldNumdvcShift = 4
	RegisterTrcidr4FieldNumdvcMask  = 0xf0
)

// GetNumdvc reads as `ImpDef
func (r *RegisterTrcidr4Type) GetNumdvc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr4FieldNumdvcMask) >> RegisterTrcidr4FieldNumdvcShift)
}

const (
	RegisterTrcidr4FieldSuppdacShift = 8
	RegisterTrcidr4FieldSuppdacMask  = 0x100
)

// GetSuppdac reads as `ImpDef
func (r *RegisterTrcidr4Type) GetSuppdac() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr4FieldSuppdacMask) != 0
}

const (
	RegisterTrcidr4FieldNumpcShift = 12
	RegisterTrcidr4FieldNumpcMask  = 0xf000
)

// GetNumpc reads as `ImpDef
func (r *RegisterTrcidr4Type) GetNumpc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr4FieldNumpcMask) >> RegisterTrcidr4FieldNumpcShift)
}

const (
	RegisterTrcidr4FieldNumrspairShift = 16
	RegisterTrcidr4FieldNumrspairMask  = 0xf0000
)

// GetNumrspair reads as `ImpDef
func (r *RegisterTrcidr4Type) GetNumrspair() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr4FieldNumrspairMask) >> RegisterTrcidr4FieldNumrspairShift)
}

const (
	RegisterTrcidr4FieldNumssccShift = 20
	RegisterTrcidr4FieldNumssccMask  = 0xf00000
)

// GetNumsscc reads as `ImpDef
func (r *RegisterTrcidr4Type) GetNumsscc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr4FieldNumssccMask) >> RegisterTrcidr4FieldNumssccShift)
}

const (
	RegisterTrcidr4FieldNumcidcShift = 24
	RegisterTrcidr4FieldNumcidcMask  = 0xf000000
)

// GetNumcidc reads as `ImpDef
func (r *RegisterTrcidr4Type) GetNumcidc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr4FieldNumcidcMask) >> RegisterTrcidr4FieldNumcidcShift)
}

const (
	RegisterTrcidr4FieldNumvmidcShift = 28
	RegisterTrcidr4FieldNumvmidcMask  = 0xf0000000
)

// GetNumvmidc reads as `ImpDef
func (r *RegisterTrcidr4Type) GetNumvmidc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr4FieldNumvmidcMask) >> RegisterTrcidr4FieldNumvmidcShift)
}

// RegisterTrcidr5Type TRCIDR5
type RegisterTrcidr5Type uint32

func (r *RegisterTrcidr5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcidr5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcidr5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcidr5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcidr5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcidr5FieldNumextinShift = 0
	RegisterTrcidr5FieldNumextinMask  = 0x1ff
)

// GetNumextin reads as `ImpDef
func (r *RegisterTrcidr5Type) GetNumextin() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr5FieldNumextinMask) >> RegisterTrcidr5FieldNumextinShift)
}

const (
	RegisterTrcidr5FieldNumextinselShift = 9
	RegisterTrcidr5FieldNumextinselMask  = 0xe00
)

// GetNumextinsel reads as `ImpDef
func (r *RegisterTrcidr5Type) GetNumextinsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr5FieldNumextinselMask) >> RegisterTrcidr5FieldNumextinselShift)
}

const (
	RegisterTrcidr5FieldTraceidsizeShift = 16
	RegisterTrcidr5FieldTraceidsizeMask  = 0x3f0000
)

// GetTraceidsize reads as 0x07
func (r *RegisterTrcidr5Type) GetTraceidsize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr5FieldTraceidsizeMask) >> RegisterTrcidr5FieldTraceidsizeShift)
}

const (
	RegisterTrcidr5FieldAtbtrigShift = 22
	RegisterTrcidr5FieldAtbtrigMask  = 0x400000
)

// GetAtbtrig reads as `ImpDef
func (r *RegisterTrcidr5Type) GetAtbtrig() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr5FieldAtbtrigMask) != 0
}

const (
	RegisterTrcidr5FieldLpoverrideShift = 23
	RegisterTrcidr5FieldLpoverrideMask  = 0x800000
)

// GetLpoverride reads as `ImpDef
func (r *RegisterTrcidr5Type) GetLpoverride() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr5FieldLpoverrideMask) != 0
}

const (
	RegisterTrcidr5FieldNumseqstateShift = 25
	RegisterTrcidr5FieldNumseqstateMask  = 0xe000000
)

// GetNumseqstate reads as `ImpDef
func (r *RegisterTrcidr5Type) GetNumseqstate() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr5FieldNumseqstateMask) >> RegisterTrcidr5FieldNumseqstateShift)
}

const (
	RegisterTrcidr5FieldNumcntrShift = 28
	RegisterTrcidr5FieldNumcntrMask  = 0x70000000
)

// GetNumcntr reads as `ImpDef
func (r *RegisterTrcidr5Type) GetNumcntr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr5FieldNumcntrMask) >> RegisterTrcidr5FieldNumcntrShift)
}

const (
	RegisterTrcidr5FieldRedfuncntrShift = 31
	RegisterTrcidr5FieldRedfuncntrMask  = 0x80000000
)

// GetRedfuncntr reads as `ImpDef
func (r *RegisterTrcidr5Type) GetRedfuncntr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcidr5FieldRedfuncntrMask) != 0
}

// RegisterTrcidr6Type TRCIDR6
type RegisterTrcidr6Type uint32

func (r *RegisterTrcidr6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcidr6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcidr6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcidr6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcidr6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterTrcidr7Type TRCIDR7
type RegisterTrcidr7Type uint32

func (r *RegisterTrcidr7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcidr7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcidr7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcidr7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcidr7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterTrcrsctlr2Type The TRCRSCTLR controls the trace resources
type RegisterTrcrsctlr2Type uint32

func (r *RegisterTrcrsctlr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcrsctlr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcrsctlr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcrsctlr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcrsctlr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcrsctlr2FieldSelectShift = 0
	RegisterTrcrsctlr2FieldSelectMask  = 0xff
)

// GetSelect Selects one or more resources from the wanted group. One bit is provided per resource from the group
func (r *RegisterTrcrsctlr2Type) GetSelect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcrsctlr2FieldSelectMask) >> RegisterTrcrsctlr2FieldSelectShift)
}

// SetSelect Selects one or more resources from the wanted group. One bit is provided per resource from the group
func (r *RegisterTrcrsctlr2Type) SetSelect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrcrsctlr2FieldSelectMask)|(uint32(value)<<RegisterTrcrsctlr2FieldSelectShift))
}

const (
	RegisterTrcrsctlr2FieldGroupShift = 16
	RegisterTrcrsctlr2FieldGroupMask  = 0x70000
)

// GetGroup Selects a group of resource
func (r *RegisterTrcrsctlr2Type) GetGroup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcrsctlr2FieldGroupMask) >> RegisterTrcrsctlr2FieldGroupShift)
}

// SetGroup Selects a group of resource
func (r *RegisterTrcrsctlr2Type) SetGroup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrcrsctlr2FieldGroupMask)|(uint32(value)<<RegisterTrcrsctlr2FieldGroupShift))
}

const (
	RegisterTrcrsctlr2FieldInvShift = 20
	RegisterTrcrsctlr2FieldInvMask  = 0x100000
)

// GetInv Inverts the selected resources
func (r *RegisterTrcrsctlr2Type) GetInv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcrsctlr2FieldInvMask) != 0
}

// SetInv Inverts the selected resources
func (r *RegisterTrcrsctlr2Type) SetInv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcrsctlr2FieldInvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcrsctlr2FieldInvMask)
	}
}

const (
	RegisterTrcrsctlr2FieldPairinvShift = 21
	RegisterTrcrsctlr2FieldPairinvMask  = 0x200000
)

// GetPairinv Inverts the result of a combined pair of resources. This bit is only implemented on the lower register for a pair of resource selectors
func (r *RegisterTrcrsctlr2Type) GetPairinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcrsctlr2FieldPairinvMask) != 0
}

// SetPairinv Inverts the result of a combined pair of resources. This bit is only implemented on the lower register for a pair of resource selectors
func (r *RegisterTrcrsctlr2Type) SetPairinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcrsctlr2FieldPairinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcrsctlr2FieldPairinvMask)
	}
}

// RegisterTrcrsctlr3Type The TRCRSCTLR controls the trace resources
type RegisterTrcrsctlr3Type uint32

func (r *RegisterTrcrsctlr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcrsctlr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcrsctlr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcrsctlr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcrsctlr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcrsctlr3FieldSelectShift = 0
	RegisterTrcrsctlr3FieldSelectMask  = 0xff
)

// GetSelect Selects one or more resources from the wanted group. One bit is provided per resource from the group
func (r *RegisterTrcrsctlr3Type) GetSelect() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcrsctlr3FieldSelectMask) >> RegisterTrcrsctlr3FieldSelectShift)
}

// SetSelect Selects one or more resources from the wanted group. One bit is provided per resource from the group
func (r *RegisterTrcrsctlr3Type) SetSelect(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrcrsctlr3FieldSelectMask)|(uint32(value)<<RegisterTrcrsctlr3FieldSelectShift))
}

const (
	RegisterTrcrsctlr3FieldGroupShift = 16
	RegisterTrcrsctlr3FieldGroupMask  = 0x70000
)

// GetGroup Selects a group of resource
func (r *RegisterTrcrsctlr3Type) GetGroup() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcrsctlr3FieldGroupMask) >> RegisterTrcrsctlr3FieldGroupShift)
}

// SetGroup Selects a group of resource
func (r *RegisterTrcrsctlr3Type) SetGroup(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrcrsctlr3FieldGroupMask)|(uint32(value)<<RegisterTrcrsctlr3FieldGroupShift))
}

const (
	RegisterTrcrsctlr3FieldInvShift = 20
	RegisterTrcrsctlr3FieldInvMask  = 0x100000
)

// GetInv Inverts the selected resources
func (r *RegisterTrcrsctlr3Type) GetInv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcrsctlr3FieldInvMask) != 0
}

// SetInv Inverts the selected resources
func (r *RegisterTrcrsctlr3Type) SetInv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcrsctlr3FieldInvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcrsctlr3FieldInvMask)
	}
}

const (
	RegisterTrcrsctlr3FieldPairinvShift = 21
	RegisterTrcrsctlr3FieldPairinvMask  = 0x200000
)

// GetPairinv Inverts the result of a combined pair of resources. This bit is only implemented on the lower register for a pair of resource selectors
func (r *RegisterTrcrsctlr3Type) GetPairinv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcrsctlr3FieldPairinvMask) != 0
}

// SetPairinv Inverts the result of a combined pair of resources. This bit is only implemented on the lower register for a pair of resource selectors
func (r *RegisterTrcrsctlr3Type) SetPairinv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcrsctlr3FieldPairinvMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcrsctlr3FieldPairinvMask)
	}
}

// RegisterTrcsscsrType Controls the corresponding single-shot comparator resource
type RegisterTrcsscsrType uint32

func (r *RegisterTrcsscsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcsscsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcsscsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcsscsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcsscsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcsscsrFieldInstShift = 0
	RegisterTrcsscsrFieldInstMask  = 0x1
)

// GetInst Reserved, RES0
func (r *RegisterTrcsscsrType) GetInst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcsscsrFieldInstMask) != 0
}

const (
	RegisterTrcsscsrFieldDaShift = 1
	RegisterTrcsscsrFieldDaMask  = 0x2
)

// GetDa Reserved, RES0
func (r *RegisterTrcsscsrType) GetDa() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcsscsrFieldDaMask) != 0
}

const (
	RegisterTrcsscsrFieldDvShift = 2
	RegisterTrcsscsrFieldDvMask  = 0x4
)

// GetDv Reserved, RES0
func (r *RegisterTrcsscsrType) GetDv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcsscsrFieldDvMask) != 0
}

const (
	RegisterTrcsscsrFieldPcShift = 3
	RegisterTrcsscsrFieldPcMask  = 0x8
)

// GetPc Reserved, RES1
func (r *RegisterTrcsscsrType) GetPc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcsscsrFieldPcMask) != 0
}

const (
	RegisterTrcsscsrFieldStatusShift = 31
	RegisterTrcsscsrFieldStatusMask  = 0x80000000
)

// GetStatus Single-shot status bit. Indicates if any of the comparators, that TRCSSCCRn.SAC or TRCSSCCRn.ARC selects, have matched
func (r *RegisterTrcsscsrType) GetStatus() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcsscsrFieldStatusMask) != 0
}

// SetStatus Single-shot status bit. Indicates if any of the comparators, that TRCSSCCRn.SAC or TRCSSCCRn.ARC selects, have matched
func (r *RegisterTrcsscsrType) SetStatus(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcsscsrFieldStatusMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcsscsrFieldStatusMask)
	}
}

// RegisterTrcsspcicrType Selects the PE comparator inputs for Single-shot control
type RegisterTrcsspcicrType uint32

func (r *RegisterTrcsspcicrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcsspcicrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcsspcicrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcsspcicrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcsspcicrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcsspcicrFieldPcShift = 0
	RegisterTrcsspcicrFieldPcMask  = 0xf
)

// GetPc Selects one or more PE comparator inputs for Single-shot control. TRCIDR4.NUMPC defines the size of the PC field. 1 bit is provided for each implemented PE comparator input. For example, if bit[1] == 1 this selects PE comparator input 1 for Single-shot control
func (r *RegisterTrcsspcicrType) GetPc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcsspcicrFieldPcMask) >> RegisterTrcsspcicrFieldPcShift)
}

// SetPc Selects one or more PE comparator inputs for Single-shot control. TRCIDR4.NUMPC defines the size of the PC field. 1 bit is provided for each implemented PE comparator input. For example, if bit[1] == 1 this selects PE comparator input 1 for Single-shot control
func (r *RegisterTrcsspcicrType) SetPc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrcsspcicrFieldPcMask)|(uint32(value)<<RegisterTrcsspcicrFieldPcShift))
}

// RegisterTrcpdcrType Requests the system to provide power to the trace unit
type RegisterTrcpdcrType uint32

func (r *RegisterTrcpdcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcpdcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcpdcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcpdcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcpdcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcpdcrFieldPuShift = 3
	RegisterTrcpdcrFieldPuMask  = 0x8
)

// GetPu Powerup request bit:
func (r *RegisterTrcpdcrType) GetPu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcpdcrFieldPuMask) != 0
}

// SetPu Powerup request bit:
func (r *RegisterTrcpdcrType) SetPu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcpdcrFieldPuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcpdcrFieldPuMask)
	}
}

// RegisterTrcpdsrType Returns the following information about the trace unit: - OS Lock status. - Core power domain status. - Power interruption status
type RegisterTrcpdsrType uint32

func (r *RegisterTrcpdsrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcpdsrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcpdsrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcpdsrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcpdsrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcpdsrFieldPowerShift = 0
	RegisterTrcpdsrFieldPowerMask  = 0x1
)

// GetPower Power status bit:
func (r *RegisterTrcpdsrType) GetPower() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcpdsrFieldPowerMask) != 0
}

const (
	RegisterTrcpdsrFieldStickypdShift = 1
	RegisterTrcpdsrFieldStickypdMask  = 0x2
)

// GetStickypd Sticky powerdown status bit. Indicates whether the trace register state is valid:
func (r *RegisterTrcpdsrType) GetStickypd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcpdsrFieldStickypdMask) != 0
}

const (
	RegisterTrcpdsrFieldOslkShift = 5
	RegisterTrcpdsrFieldOslkMask  = 0x20
)

// GetOslk OS Lock status bit:
func (r *RegisterTrcpdsrType) GetOslk() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcpdsrFieldOslkMask) != 0
}

// RegisterTrcitatbidrType Trace Integration ATB Identification Register
type RegisterTrcitatbidrType uint32

func (r *RegisterTrcitatbidrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcitatbidrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcitatbidrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcitatbidrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcitatbidrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcitatbidrFieldIdShift = 0
	RegisterTrcitatbidrFieldIdMask  = 0x7f
)

// GetId Trace ID
func (r *RegisterTrcitatbidrType) GetId() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcitatbidrFieldIdMask) >> RegisterTrcitatbidrFieldIdShift)
}

// SetId Trace ID
func (r *RegisterTrcitatbidrType) SetId(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrcitatbidrFieldIdMask)|(uint32(value)<<RegisterTrcitatbidrFieldIdShift))
}

// RegisterTrcitiatbinrType Trace Integration Instruction ATB In Register
type RegisterTrcitiatbinrType uint32

func (r *RegisterTrcitiatbinrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcitiatbinrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcitiatbinrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcitiatbinrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcitiatbinrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcitiatbinrFieldAtreadymShift = 0
	RegisterTrcitiatbinrFieldAtreadymMask  = 0x1
)

// GetAtreadym Integration Mode instruction ATREADYM in
func (r *RegisterTrcitiatbinrType) GetAtreadym() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcitiatbinrFieldAtreadymMask) != 0
}

// SetAtreadym Integration Mode instruction ATREADYM in
func (r *RegisterTrcitiatbinrType) SetAtreadym(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcitiatbinrFieldAtreadymMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcitiatbinrFieldAtreadymMask)
	}
}

const (
	RegisterTrcitiatbinrFieldAfvalidmShift = 1
	RegisterTrcitiatbinrFieldAfvalidmMask  = 0x2
)

// GetAfvalidm Integration Mode instruction AFVALIDM in
func (r *RegisterTrcitiatbinrType) GetAfvalidm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcitiatbinrFieldAfvalidmMask) != 0
}

// SetAfvalidm Integration Mode instruction AFVALIDM in
func (r *RegisterTrcitiatbinrType) SetAfvalidm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcitiatbinrFieldAfvalidmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcitiatbinrFieldAfvalidmMask)
	}
}

// RegisterTrcitiatboutrType Trace Integration Instruction ATB Out Register
type RegisterTrcitiatboutrType uint32

func (r *RegisterTrcitiatboutrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcitiatboutrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcitiatboutrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcitiatboutrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcitiatboutrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcitiatboutrFieldAtvalidShift = 0
	RegisterTrcitiatboutrFieldAtvalidMask  = 0x1
)

// GetAtvalid Integration Mode instruction ATVALID out
func (r *RegisterTrcitiatboutrType) GetAtvalid() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcitiatboutrFieldAtvalidMask) != 0
}

// SetAtvalid Integration Mode instruction ATVALID out
func (r *RegisterTrcitiatboutrType) SetAtvalid(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcitiatboutrFieldAtvalidMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcitiatboutrFieldAtvalidMask)
	}
}

const (
	RegisterTrcitiatboutrFieldAfreadyShift = 1
	RegisterTrcitiatboutrFieldAfreadyMask  = 0x2
)

// GetAfready Integration Mode instruction AFREADY out
func (r *RegisterTrcitiatboutrType) GetAfready() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcitiatboutrFieldAfreadyMask) != 0
}

// SetAfready Integration Mode instruction AFREADY out
func (r *RegisterTrcitiatboutrType) SetAfready(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcitiatboutrFieldAfreadyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcitiatboutrFieldAfreadyMask)
	}
}

// RegisterTrcclaimsetType Claim Tag Set Register
type RegisterTrcclaimsetType uint32

func (r *RegisterTrcclaimsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcclaimsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcclaimsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcclaimsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcclaimsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcclaimsetFieldSet0Shift = 0
	RegisterTrcclaimsetFieldSet0Mask  = 0x1
)

// GetSet0 When a write to one of these bits occurs, with the value:
func (r *RegisterTrcclaimsetType) GetSet0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcclaimsetFieldSet0Mask) != 0
}

// SetSet0 When a write to one of these bits occurs, with the value:
func (r *RegisterTrcclaimsetType) SetSet0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcclaimsetFieldSet0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcclaimsetFieldSet0Mask)
	}
}

const (
	RegisterTrcclaimsetFieldSet1Shift = 1
	RegisterTrcclaimsetFieldSet1Mask  = 0x2
)

// GetSet1 When a write to one of these bits occurs, with the value:
func (r *RegisterTrcclaimsetType) GetSet1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcclaimsetFieldSet1Mask) != 0
}

// SetSet1 When a write to one of these bits occurs, with the value:
func (r *RegisterTrcclaimsetType) SetSet1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcclaimsetFieldSet1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcclaimsetFieldSet1Mask)
	}
}

const (
	RegisterTrcclaimsetFieldSet2Shift = 2
	RegisterTrcclaimsetFieldSet2Mask  = 0x4
)

// GetSet2 When a write to one of these bits occurs, with the value:
func (r *RegisterTrcclaimsetType) GetSet2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcclaimsetFieldSet2Mask) != 0
}

// SetSet2 When a write to one of these bits occurs, with the value:
func (r *RegisterTrcclaimsetType) SetSet2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcclaimsetFieldSet2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcclaimsetFieldSet2Mask)
	}
}

const (
	RegisterTrcclaimsetFieldSet3Shift = 3
	RegisterTrcclaimsetFieldSet3Mask  = 0x8
)

// GetSet3 When a write to one of these bits occurs, with the value:
func (r *RegisterTrcclaimsetType) GetSet3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcclaimsetFieldSet3Mask) != 0
}

// SetSet3 When a write to one of these bits occurs, with the value:
func (r *RegisterTrcclaimsetType) SetSet3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcclaimsetFieldSet3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcclaimsetFieldSet3Mask)
	}
}

// RegisterTrcclaimclrType Claim Tag Clear Register
type RegisterTrcclaimclrType uint32

func (r *RegisterTrcclaimclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcclaimclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcclaimclrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcclaimclrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcclaimclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcclaimclrFieldClr0Shift = 0
	RegisterTrcclaimclrFieldClr0Mask  = 0x1
)

// GetClr0 When a write to one of these bits occurs, with the value:
func (r *RegisterTrcclaimclrType) GetClr0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcclaimclrFieldClr0Mask) != 0
}

// SetClr0 When a write to one of these bits occurs, with the value:
func (r *RegisterTrcclaimclrType) SetClr0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcclaimclrFieldClr0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcclaimclrFieldClr0Mask)
	}
}

const (
	RegisterTrcclaimclrFieldClr1Shift = 1
	RegisterTrcclaimclrFieldClr1Mask  = 0x2
)

// GetClr1 When a write to one of these bits occurs, with the value:
func (r *RegisterTrcclaimclrType) GetClr1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcclaimclrFieldClr1Mask) != 0
}

// SetClr1 When a write to one of these bits occurs, with the value:
func (r *RegisterTrcclaimclrType) SetClr1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcclaimclrFieldClr1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcclaimclrFieldClr1Mask)
	}
}

const (
	RegisterTrcclaimclrFieldClr2Shift = 2
	RegisterTrcclaimclrFieldClr2Mask  = 0x4
)

// GetClr2 When a write to one of these bits occurs, with the value:
func (r *RegisterTrcclaimclrType) GetClr2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcclaimclrFieldClr2Mask) != 0
}

// SetClr2 When a write to one of these bits occurs, with the value:
func (r *RegisterTrcclaimclrType) SetClr2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcclaimclrFieldClr2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcclaimclrFieldClr2Mask)
	}
}

const (
	RegisterTrcclaimclrFieldClr3Shift = 3
	RegisterTrcclaimclrFieldClr3Mask  = 0x8
)

// GetClr3 When a write to one of these bits occurs, with the value:
func (r *RegisterTrcclaimclrType) GetClr3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcclaimclrFieldClr3Mask) != 0
}

// SetClr3 When a write to one of these bits occurs, with the value:
func (r *RegisterTrcclaimclrType) SetClr3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrcclaimclrFieldClr3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrcclaimclrFieldClr3Mask)
	}
}

// RegisterTrcauthstatusType Returns the level of tracing that the trace unit can support
type RegisterTrcauthstatusType uint32

func (r *RegisterTrcauthstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcauthstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcauthstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcauthstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcauthstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcauthstatusFieldNsidShift = 0
	RegisterTrcauthstatusFieldNsidMask  = 0x3
)

// GetNsid Indicates whether the trace unit supports Non-secure invasive debug:
func (r *RegisterTrcauthstatusType) GetNsid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcauthstatusFieldNsidMask) >> RegisterTrcauthstatusFieldNsidShift)
}

const (
	RegisterTrcauthstatusFieldNsnidShift = 2
	RegisterTrcauthstatusFieldNsnidMask  = 0xc
)

// GetNsnid Indicates whether the system enables the trace unit to support Non-secure non-invasive debug:
func (r *RegisterTrcauthstatusType) GetNsnid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcauthstatusFieldNsnidMask) >> RegisterTrcauthstatusFieldNsnidShift)
}

const (
	RegisterTrcauthstatusFieldSidShift = 4
	RegisterTrcauthstatusFieldSidMask  = 0x30
)

// GetSid Indicates whether the trace unit supports Secure invasive debug:
func (r *RegisterTrcauthstatusType) GetSid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcauthstatusFieldSidMask) >> RegisterTrcauthstatusFieldSidShift)
}

const (
	RegisterTrcauthstatusFieldSnidShift = 6
	RegisterTrcauthstatusFieldSnidMask  = 0xc0
)

// GetSnid Indicates whether the system enables the trace unit to support Secure non-invasive debug:
func (r *RegisterTrcauthstatusType) GetSnid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcauthstatusFieldSnidMask) >> RegisterTrcauthstatusFieldSnidShift)
}

// RegisterTrcdevarchType TRCDEVARCH
type RegisterTrcdevarchType uint32

func (r *RegisterTrcdevarchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcdevarchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcdevarchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcdevarchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcdevarchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcdevarchFieldArchidShift = 0
	RegisterTrcdevarchFieldArchidMask  = 0xffff
)

// GetArchid reads as 0b0100101000010011
func (r *RegisterTrcdevarchType) GetArchid() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrcdevarchFieldArchidMask) >> RegisterTrcdevarchFieldArchidShift)
}

const (
	RegisterTrcdevarchFieldRevisionShift = 16
	RegisterTrcdevarchFieldRevisionMask  = 0xf0000
)

// GetRevision reads as 0b0000
func (r *RegisterTrcdevarchType) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcdevarchFieldRevisionMask) >> RegisterTrcdevarchFieldRevisionShift)
}

const (
	RegisterTrcdevarchFieldPresentShift = 20
	RegisterTrcdevarchFieldPresentMask  = 0x100000
)

// GetPresent reads as 0b1
func (r *RegisterTrcdevarchType) GetPresent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcdevarchFieldPresentMask) != 0
}

const (
	RegisterTrcdevarchFieldArchitectShift = 21
	RegisterTrcdevarchFieldArchitectMask  = 0xffe00000
)

// GetArchitect reads as 0b01000111011
func (r *RegisterTrcdevarchType) GetArchitect() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrcdevarchFieldArchitectMask) >> RegisterTrcdevarchFieldArchitectShift)
}

// RegisterTrcdevidType TRCDEVID
type RegisterTrcdevidType uint32

func (r *RegisterTrcdevidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcdevidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcdevidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcdevidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcdevidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterTrcdevtypeType TRCDEVTYPE
type RegisterTrcdevtypeType uint32

func (r *RegisterTrcdevtypeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcdevtypeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcdevtypeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcdevtypeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcdevtypeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcdevtypeFieldMajorShift = 0
	RegisterTrcdevtypeFieldMajorMask  = 0xf
)

// GetMajor reads as 0b0011
func (r *RegisterTrcdevtypeType) GetMajor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcdevtypeFieldMajorMask) >> RegisterTrcdevtypeFieldMajorShift)
}

const (
	RegisterTrcdevtypeFieldSubShift = 4
	RegisterTrcdevtypeFieldSubMask  = 0xf0
)

// GetSub reads as 0b0001
func (r *RegisterTrcdevtypeType) GetSub() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcdevtypeFieldSubMask) >> RegisterTrcdevtypeFieldSubShift)
}

// RegisterTrcpidr4Type TRCPIDR4
type RegisterTrcpidr4Type uint32

func (r *RegisterTrcpidr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcpidr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcpidr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcpidr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcpidr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcpidr4FieldDes2Shift = 0
	RegisterTrcpidr4FieldDes2Mask  = 0xf
)

// GetDes2 reads as `ImpDef
func (r *RegisterTrcpidr4Type) GetDes2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcpidr4FieldDes2Mask) >> RegisterTrcpidr4FieldDes2Shift)
}

const (
	RegisterTrcpidr4FieldSizeShift = 4
	RegisterTrcpidr4FieldSizeMask  = 0xf0
)

// GetSize reads as `ImpDef
func (r *RegisterTrcpidr4Type) GetSize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcpidr4FieldSizeMask) >> RegisterTrcpidr4FieldSizeShift)
}

// RegisterTrcpidr5Type TRCPIDR5
type RegisterTrcpidr5Type uint32

func (r *RegisterTrcpidr5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcpidr5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcpidr5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcpidr5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcpidr5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterTrcpidr6Type TRCPIDR6
type RegisterTrcpidr6Type uint32

func (r *RegisterTrcpidr6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcpidr6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcpidr6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcpidr6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcpidr6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterTrcpidr7Type TRCPIDR7
type RegisterTrcpidr7Type uint32

func (r *RegisterTrcpidr7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcpidr7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcpidr7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcpidr7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcpidr7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterTrcpidr0Type TRCPIDR0
type RegisterTrcpidr0Type uint32

func (r *RegisterTrcpidr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcpidr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcpidr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcpidr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcpidr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcpidr0FieldPart0Shift = 0
	RegisterTrcpidr0FieldPart0Mask  = 0xff
)

// GetPart0 reads as `ImpDef
func (r *RegisterTrcpidr0Type) GetPart0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcpidr0FieldPart0Mask) >> RegisterTrcpidr0FieldPart0Shift)
}

// RegisterTrcpidr1Type TRCPIDR1
type RegisterTrcpidr1Type uint32

func (r *RegisterTrcpidr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcpidr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcpidr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcpidr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcpidr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcpidr1FieldPart0Shift = 0
	RegisterTrcpidr1FieldPart0Mask  = 0xf
)

// GetPart0 reads as `ImpDef
func (r *RegisterTrcpidr1Type) GetPart0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcpidr1FieldPart0Mask) >> RegisterTrcpidr1FieldPart0Shift)
}

const (
	RegisterTrcpidr1FieldDes0Shift = 4
	RegisterTrcpidr1FieldDes0Mask  = 0xf0
)

// GetDes0 reads as `ImpDef
func (r *RegisterTrcpidr1Type) GetDes0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcpidr1FieldDes0Mask) >> RegisterTrcpidr1FieldDes0Shift)
}

// RegisterTrcpidr2Type TRCPIDR2
type RegisterTrcpidr2Type uint32

func (r *RegisterTrcpidr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcpidr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcpidr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcpidr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcpidr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcpidr2FieldDes0Shift = 0
	RegisterTrcpidr2FieldDes0Mask  = 0x7
)

// GetDes0 reads as `ImpDef
func (r *RegisterTrcpidr2Type) GetDes0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcpidr2FieldDes0Mask) >> RegisterTrcpidr2FieldDes0Shift)
}

const (
	RegisterTrcpidr2FieldJedecShift = 3
	RegisterTrcpidr2FieldJedecMask  = 0x8
)

// GetJedec reads as 0b1
func (r *RegisterTrcpidr2Type) GetJedec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrcpidr2FieldJedecMask) != 0
}

const (
	RegisterTrcpidr2FieldRevisionShift = 4
	RegisterTrcpidr2FieldRevisionMask  = 0xf0
)

// GetRevision reads as `ImpDef
func (r *RegisterTrcpidr2Type) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcpidr2FieldRevisionMask) >> RegisterTrcpidr2FieldRevisionShift)
}

// RegisterTrcpidr3Type TRCPIDR3
type RegisterTrcpidr3Type uint32

func (r *RegisterTrcpidr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrcpidr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrcpidr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrcpidr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrcpidr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrcpidr3FieldCmodShift = 0
	RegisterTrcpidr3FieldCmodMask  = 0xf
)

// GetCmod reads as `ImpDef
func (r *RegisterTrcpidr3Type) GetCmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcpidr3FieldCmodMask) >> RegisterTrcpidr3FieldCmodShift)
}

const (
	RegisterTrcpidr3FieldRevandShift = 4
	RegisterTrcpidr3FieldRevandMask  = 0xf0
)

// GetRevand reads as `ImpDef
func (r *RegisterTrcpidr3Type) GetRevand() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrcpidr3FieldRevandMask) >> RegisterTrcpidr3FieldRevandShift)
}

// RegisterTrccidr0Type TRCCIDR0
type RegisterTrccidr0Type uint32

func (r *RegisterTrccidr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrccidr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrccidr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrccidr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrccidr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrccidr0FieldPrmbl0Shift = 0
	RegisterTrccidr0FieldPrmbl0Mask  = 0xff
)

// GetPrmbl0 reads as 0b00001101
func (r *RegisterTrccidr0Type) GetPrmbl0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrccidr0FieldPrmbl0Mask) >> RegisterTrccidr0FieldPrmbl0Shift)
}

// RegisterTrccidr1Type TRCCIDR1
type RegisterTrccidr1Type uint32

func (r *RegisterTrccidr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrccidr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrccidr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrccidr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrccidr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrccidr1FieldPrmbl1Shift = 0
	RegisterTrccidr1FieldPrmbl1Mask  = 0xf
)

// GetPrmbl1 reads as 0b0000
func (r *RegisterTrccidr1Type) GetPrmbl1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrccidr1FieldPrmbl1Mask) >> RegisterTrccidr1FieldPrmbl1Shift)
}

const (
	RegisterTrccidr1FieldClassShift = 4
	RegisterTrccidr1FieldClassMask  = 0xf0
)

// GetClass reads as 0b1001
func (r *RegisterTrccidr1Type) GetClass() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrccidr1FieldClassMask) >> RegisterTrccidr1FieldClassShift)
}

// RegisterTrccidr2Type TRCCIDR2
type RegisterTrccidr2Type uint32

func (r *RegisterTrccidr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrccidr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrccidr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrccidr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrccidr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrccidr2FieldPrmbl2Shift = 0
	RegisterTrccidr2FieldPrmbl2Mask  = 0xff
)

// GetPrmbl2 reads as 0b00000101
func (r *RegisterTrccidr2Type) GetPrmbl2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrccidr2FieldPrmbl2Mask) >> RegisterTrccidr2FieldPrmbl2Shift)
}

// RegisterTrccidr3Type TRCCIDR3
type RegisterTrccidr3Type uint32

func (r *RegisterTrccidr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrccidr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrccidr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrccidr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrccidr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrccidr3FieldPrmbl3Shift = 0
	RegisterTrccidr3FieldPrmbl3Mask  = 0xff
)

// GetPrmbl3 reads as 0b10110001
func (r *RegisterTrccidr3Type) GetPrmbl3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrccidr3FieldPrmbl3Mask) >> RegisterTrccidr3FieldPrmbl3Shift)
}

// RegisterCticontrolType CTI Control Register
type RegisterCticontrolType uint32

func (r *RegisterCticontrolType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCticontrolType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCticontrolType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCticontrolType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCticontrolType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCticontrolFieldGlbenShift = 0
	RegisterCticontrolFieldGlbenMask  = 0x1
)

// GetGlben Enables or disables the CTI
func (r *RegisterCticontrolType) GetGlben() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCticontrolFieldGlbenMask) != 0
}

// SetGlben Enables or disables the CTI
func (r *RegisterCticontrolType) SetGlben(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCticontrolFieldGlbenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCticontrolFieldGlbenMask)
	}
}

// RegisterCtiintackType CTI Interrupt Acknowledge Register
type RegisterCtiintackType uint32

func (r *RegisterCtiintackType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiintackType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiintackType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiintackType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiintackType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiintackFieldIntackShift = 0
	RegisterCtiintackFieldIntackMask  = 0xff
)

// GetIntack Acknowledges the corresponding ctitrigout output. There is one bit of the register for each ctitrigout output. When a 1 is written to a bit in this register, the corresponding ctitrigout is acknowledged, causing it to be cleared.
func (r *RegisterCtiintackType) GetIntack() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiintackFieldIntackMask) >> RegisterCtiintackFieldIntackShift)
}

// SetIntack Acknowledges the corresponding ctitrigout output. There is one bit of the register for each ctitrigout output. When a 1 is written to a bit in this register, the corresponding ctitrigout is acknowledged, causing it to be cleared.
func (r *RegisterCtiintackType) SetIntack(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiintackFieldIntackMask)|(uint32(value)<<RegisterCtiintackFieldIntackShift))
}

// RegisterCtiappsetType CTI Application Trigger Set Register
type RegisterCtiappsetType uint32

func (r *RegisterCtiappsetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiappsetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiappsetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiappsetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiappsetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiappsetFieldAppsetShift = 0
	RegisterCtiappsetFieldAppsetMask  = 0xf
)

// GetAppset Setting a bit HIGH generates a channel event for the selected channel. There is one bit of the register for each channel
func (r *RegisterCtiappsetType) GetAppset() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiappsetFieldAppsetMask) >> RegisterCtiappsetFieldAppsetShift)
}

// SetAppset Setting a bit HIGH generates a channel event for the selected channel. There is one bit of the register for each channel
func (r *RegisterCtiappsetType) SetAppset(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiappsetFieldAppsetMask)|(uint32(value)<<RegisterCtiappsetFieldAppsetShift))
}

// RegisterCtiappclearType CTI Application Trigger Clear Register
type RegisterCtiappclearType uint32

func (r *RegisterCtiappclearType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiappclearType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiappclearType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiappclearType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiappclearType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiappclearFieldAppclearShift = 0
	RegisterCtiappclearFieldAppclearMask  = 0xf
)

// GetAppclear Sets the corresponding bits in the CTIAPPSET to 0. There is one bit of the register for each channel.
func (r *RegisterCtiappclearType) GetAppclear() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiappclearFieldAppclearMask) >> RegisterCtiappclearFieldAppclearShift)
}

// SetAppclear Sets the corresponding bits in the CTIAPPSET to 0. There is one bit of the register for each channel.
func (r *RegisterCtiappclearType) SetAppclear(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiappclearFieldAppclearMask)|(uint32(value)<<RegisterCtiappclearFieldAppclearShift))
}

// RegisterCtiapppulseType CTI Application Pulse Register
type RegisterCtiapppulseType uint32

func (r *RegisterCtiapppulseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiapppulseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiapppulseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiapppulseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiapppulseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiapppulseFieldAppulseShift = 0
	RegisterCtiapppulseFieldAppulseMask  = 0xf
)

// GetAppulse Setting a bit HIGH generates a channel event pulse for the selected channel. There is one bit of the register for each channel.
func (r *RegisterCtiapppulseType) GetAppulse() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiapppulseFieldAppulseMask) >> RegisterCtiapppulseFieldAppulseShift)
}

// SetAppulse Setting a bit HIGH generates a channel event pulse for the selected channel. There is one bit of the register for each channel.
func (r *RegisterCtiapppulseType) SetAppulse(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiapppulseFieldAppulseMask)|(uint32(value)<<RegisterCtiapppulseFieldAppulseShift))
}

// RegisterCtiinen0Type CTI Trigger to Channel Enable Registers
type RegisterCtiinen0Type uint32

func (r *RegisterCtiinen0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiinen0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiinen0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiinen0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiinen0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiinen0FieldTriginenShift = 0
	RegisterCtiinen0FieldTriginenMask  = 0xf
)

// GetTriginen Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels
func (r *RegisterCtiinen0Type) GetTriginen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiinen0FieldTriginenMask) >> RegisterCtiinen0FieldTriginenShift)
}

// SetTriginen Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels
func (r *RegisterCtiinen0Type) SetTriginen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiinen0FieldTriginenMask)|(uint32(value)<<RegisterCtiinen0FieldTriginenShift))
}

// RegisterCtiinen1Type CTI Trigger to Channel Enable Registers
type RegisterCtiinen1Type uint32

func (r *RegisterCtiinen1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiinen1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiinen1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiinen1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiinen1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiinen1FieldTriginenShift = 0
	RegisterCtiinen1FieldTriginenMask  = 0xf
)

// GetTriginen Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels
func (r *RegisterCtiinen1Type) GetTriginen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiinen1FieldTriginenMask) >> RegisterCtiinen1FieldTriginenShift)
}

// SetTriginen Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels
func (r *RegisterCtiinen1Type) SetTriginen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiinen1FieldTriginenMask)|(uint32(value)<<RegisterCtiinen1FieldTriginenShift))
}

// RegisterCtiinen2Type CTI Trigger to Channel Enable Registers
type RegisterCtiinen2Type uint32

func (r *RegisterCtiinen2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiinen2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiinen2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiinen2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiinen2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiinen2FieldTriginenShift = 0
	RegisterCtiinen2FieldTriginenMask  = 0xf
)

// GetTriginen Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels
func (r *RegisterCtiinen2Type) GetTriginen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiinen2FieldTriginenMask) >> RegisterCtiinen2FieldTriginenShift)
}

// SetTriginen Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels
func (r *RegisterCtiinen2Type) SetTriginen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiinen2FieldTriginenMask)|(uint32(value)<<RegisterCtiinen2FieldTriginenShift))
}

// RegisterCtiinen3Type CTI Trigger to Channel Enable Registers
type RegisterCtiinen3Type uint32

func (r *RegisterCtiinen3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiinen3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiinen3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiinen3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiinen3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiinen3FieldTriginenShift = 0
	RegisterCtiinen3FieldTriginenMask  = 0xf
)

// GetTriginen Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels
func (r *RegisterCtiinen3Type) GetTriginen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiinen3FieldTriginenMask) >> RegisterCtiinen3FieldTriginenShift)
}

// SetTriginen Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels
func (r *RegisterCtiinen3Type) SetTriginen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiinen3FieldTriginenMask)|(uint32(value)<<RegisterCtiinen3FieldTriginenShift))
}

// RegisterCtiinen4Type CTI Trigger to Channel Enable Registers
type RegisterCtiinen4Type uint32

func (r *RegisterCtiinen4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiinen4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiinen4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiinen4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiinen4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiinen4FieldTriginenShift = 0
	RegisterCtiinen4FieldTriginenMask  = 0xf
)

// GetTriginen Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels
func (r *RegisterCtiinen4Type) GetTriginen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiinen4FieldTriginenMask) >> RegisterCtiinen4FieldTriginenShift)
}

// SetTriginen Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels
func (r *RegisterCtiinen4Type) SetTriginen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiinen4FieldTriginenMask)|(uint32(value)<<RegisterCtiinen4FieldTriginenShift))
}

// RegisterCtiinen5Type CTI Trigger to Channel Enable Registers
type RegisterCtiinen5Type uint32

func (r *RegisterCtiinen5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiinen5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiinen5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiinen5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiinen5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiinen5FieldTriginenShift = 0
	RegisterCtiinen5FieldTriginenMask  = 0xf
)

// GetTriginen Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels
func (r *RegisterCtiinen5Type) GetTriginen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiinen5FieldTriginenMask) >> RegisterCtiinen5FieldTriginenShift)
}

// SetTriginen Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels
func (r *RegisterCtiinen5Type) SetTriginen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiinen5FieldTriginenMask)|(uint32(value)<<RegisterCtiinen5FieldTriginenShift))
}

// RegisterCtiinen6Type CTI Trigger to Channel Enable Registers
type RegisterCtiinen6Type uint32

func (r *RegisterCtiinen6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiinen6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiinen6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiinen6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiinen6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiinen6FieldTriginenShift = 0
	RegisterCtiinen6FieldTriginenMask  = 0xf
)

// GetTriginen Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels
func (r *RegisterCtiinen6Type) GetTriginen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiinen6FieldTriginenMask) >> RegisterCtiinen6FieldTriginenShift)
}

// SetTriginen Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels
func (r *RegisterCtiinen6Type) SetTriginen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiinen6FieldTriginenMask)|(uint32(value)<<RegisterCtiinen6FieldTriginenShift))
}

// RegisterCtiinen7Type CTI Trigger to Channel Enable Registers
type RegisterCtiinen7Type uint32

func (r *RegisterCtiinen7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiinen7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiinen7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiinen7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiinen7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiinen7FieldTriginenShift = 0
	RegisterCtiinen7FieldTriginenMask  = 0xf
)

// GetTriginen Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels
func (r *RegisterCtiinen7Type) GetTriginen() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiinen7FieldTriginenMask) >> RegisterCtiinen7FieldTriginenShift)
}

// SetTriginen Enables a cross trigger event to the corresponding channel when a ctitrigin input is activated. There is one bit of the field for each of the four channels
func (r *RegisterCtiinen7Type) SetTriginen(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiinen7FieldTriginenMask)|(uint32(value)<<RegisterCtiinen7FieldTriginenShift))
}

// RegisterCtiouten0Type CTI Trigger to Channel Enable Registers
type RegisterCtiouten0Type uint32

func (r *RegisterCtiouten0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiouten0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiouten0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiouten0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiouten0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiouten0FieldTrigoutenShift = 0
	RegisterCtiouten0FieldTrigoutenMask  = 0xf
)

// GetTrigouten Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.
func (r *RegisterCtiouten0Type) GetTrigouten() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiouten0FieldTrigoutenMask) >> RegisterCtiouten0FieldTrigoutenShift)
}

// SetTrigouten Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.
func (r *RegisterCtiouten0Type) SetTrigouten(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiouten0FieldTrigoutenMask)|(uint32(value)<<RegisterCtiouten0FieldTrigoutenShift))
}

// RegisterCtiouten1Type CTI Trigger to Channel Enable Registers
type RegisterCtiouten1Type uint32

func (r *RegisterCtiouten1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiouten1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiouten1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiouten1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiouten1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiouten1FieldTrigoutenShift = 0
	RegisterCtiouten1FieldTrigoutenMask  = 0xf
)

// GetTrigouten Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.
func (r *RegisterCtiouten1Type) GetTrigouten() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiouten1FieldTrigoutenMask) >> RegisterCtiouten1FieldTrigoutenShift)
}

// SetTrigouten Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.
func (r *RegisterCtiouten1Type) SetTrigouten(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiouten1FieldTrigoutenMask)|(uint32(value)<<RegisterCtiouten1FieldTrigoutenShift))
}

// RegisterCtiouten2Type CTI Trigger to Channel Enable Registers
type RegisterCtiouten2Type uint32

func (r *RegisterCtiouten2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiouten2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiouten2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiouten2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiouten2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiouten2FieldTrigoutenShift = 0
	RegisterCtiouten2FieldTrigoutenMask  = 0xf
)

// GetTrigouten Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.
func (r *RegisterCtiouten2Type) GetTrigouten() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiouten2FieldTrigoutenMask) >> RegisterCtiouten2FieldTrigoutenShift)
}

// SetTrigouten Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.
func (r *RegisterCtiouten2Type) SetTrigouten(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiouten2FieldTrigoutenMask)|(uint32(value)<<RegisterCtiouten2FieldTrigoutenShift))
}

// RegisterCtiouten3Type CTI Trigger to Channel Enable Registers
type RegisterCtiouten3Type uint32

func (r *RegisterCtiouten3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiouten3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiouten3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiouten3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiouten3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiouten3FieldTrigoutenShift = 0
	RegisterCtiouten3FieldTrigoutenMask  = 0xf
)

// GetTrigouten Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.
func (r *RegisterCtiouten3Type) GetTrigouten() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiouten3FieldTrigoutenMask) >> RegisterCtiouten3FieldTrigoutenShift)
}

// SetTrigouten Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.
func (r *RegisterCtiouten3Type) SetTrigouten(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiouten3FieldTrigoutenMask)|(uint32(value)<<RegisterCtiouten3FieldTrigoutenShift))
}

// RegisterCtiouten4Type CTI Trigger to Channel Enable Registers
type RegisterCtiouten4Type uint32

func (r *RegisterCtiouten4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiouten4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiouten4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiouten4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiouten4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiouten4FieldTrigoutenShift = 0
	RegisterCtiouten4FieldTrigoutenMask  = 0xf
)

// GetTrigouten Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.
func (r *RegisterCtiouten4Type) GetTrigouten() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiouten4FieldTrigoutenMask) >> RegisterCtiouten4FieldTrigoutenShift)
}

// SetTrigouten Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.
func (r *RegisterCtiouten4Type) SetTrigouten(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiouten4FieldTrigoutenMask)|(uint32(value)<<RegisterCtiouten4FieldTrigoutenShift))
}

// RegisterCtiouten5Type CTI Trigger to Channel Enable Registers
type RegisterCtiouten5Type uint32

func (r *RegisterCtiouten5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiouten5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiouten5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiouten5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiouten5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiouten5FieldTrigoutenShift = 0
	RegisterCtiouten5FieldTrigoutenMask  = 0xf
)

// GetTrigouten Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.
func (r *RegisterCtiouten5Type) GetTrigouten() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiouten5FieldTrigoutenMask) >> RegisterCtiouten5FieldTrigoutenShift)
}

// SetTrigouten Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.
func (r *RegisterCtiouten5Type) SetTrigouten(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiouten5FieldTrigoutenMask)|(uint32(value)<<RegisterCtiouten5FieldTrigoutenShift))
}

// RegisterCtiouten6Type CTI Trigger to Channel Enable Registers
type RegisterCtiouten6Type uint32

func (r *RegisterCtiouten6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiouten6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiouten6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiouten6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiouten6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiouten6FieldTrigoutenShift = 0
	RegisterCtiouten6FieldTrigoutenMask  = 0xf
)

// GetTrigouten Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.
func (r *RegisterCtiouten6Type) GetTrigouten() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiouten6FieldTrigoutenMask) >> RegisterCtiouten6FieldTrigoutenShift)
}

// SetTrigouten Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.
func (r *RegisterCtiouten6Type) SetTrigouten(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiouten6FieldTrigoutenMask)|(uint32(value)<<RegisterCtiouten6FieldTrigoutenShift))
}

// RegisterCtiouten7Type CTI Trigger to Channel Enable Registers
type RegisterCtiouten7Type uint32

func (r *RegisterCtiouten7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtiouten7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtiouten7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtiouten7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtiouten7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtiouten7FieldTrigoutenShift = 0
	RegisterCtiouten7FieldTrigoutenMask  = 0xf
)

// GetTrigouten Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.
func (r *RegisterCtiouten7Type) GetTrigouten() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtiouten7FieldTrigoutenMask) >> RegisterCtiouten7FieldTrigoutenShift)
}

// SetTrigouten Enables a cross trigger event to ctitrigout when the corresponding channel is activated. There is one bit of the field for each of the four channels.
func (r *RegisterCtiouten7Type) SetTrigouten(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtiouten7FieldTrigoutenMask)|(uint32(value)<<RegisterCtiouten7FieldTrigoutenShift))
}

// RegisterCtitriginstatusType CTI Trigger to Channel Enable Registers
type RegisterCtitriginstatusType uint32

func (r *RegisterCtitriginstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtitriginstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtitriginstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtitriginstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtitriginstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtitriginstatusFieldTriginstatusShift = 0
	RegisterCtitriginstatusFieldTriginstatusMask  = 0xff
)

// GetTriginstatus Shows the status of the ctitrigin inputs. There is one bit of the field for each trigger input.Because the register provides a view of the raw ctitrigin inputs, the reset value is UNKNOWN.
func (r *RegisterCtitriginstatusType) GetTriginstatus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtitriginstatusFieldTriginstatusMask) >> RegisterCtitriginstatusFieldTriginstatusShift)
}

// RegisterCtitrigoutstatusType CTI Trigger In Status Register
type RegisterCtitrigoutstatusType uint32

func (r *RegisterCtitrigoutstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtitrigoutstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtitrigoutstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtitrigoutstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtitrigoutstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtitrigoutstatusFieldTrigoutstatusShift = 0
	RegisterCtitrigoutstatusFieldTrigoutstatusMask  = 0xff
)

// GetTrigoutstatus Shows the status of the ctitrigout outputs. There is one bit of the field for each trigger output.
func (r *RegisterCtitrigoutstatusType) GetTrigoutstatus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtitrigoutstatusFieldTrigoutstatusMask) >> RegisterCtitrigoutstatusFieldTrigoutstatusShift)
}

// RegisterCtichinstatusType CTI Channel In Status Register
type RegisterCtichinstatusType uint32

func (r *RegisterCtichinstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtichinstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtichinstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtichinstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtichinstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtichinstatusFieldCtichoutstatusShift = 0
	RegisterCtichinstatusFieldCtichoutstatusMask  = 0xf
)

// GetCtichoutstatus Shows the status of the ctichout outputs. There is one bit of the field for each channel output
func (r *RegisterCtichinstatusType) GetCtichoutstatus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtichinstatusFieldCtichoutstatusMask) >> RegisterCtichinstatusFieldCtichoutstatusShift)
}

// RegisterCtigateType Enable CTI Channel Gate register
type RegisterCtigateType uint32

func (r *RegisterCtigateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtigateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtigateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtigateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtigateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtigateFieldCtigateen0Shift = 0
	RegisterCtigateFieldCtigateen0Mask  = 0x1
)

// GetCtigateen0 Enable ctichout0. Set to 0 to disable channel propagation.
func (r *RegisterCtigateType) GetCtigateen0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtigateFieldCtigateen0Mask) != 0
}

// SetCtigateen0 Enable ctichout0. Set to 0 to disable channel propagation.
func (r *RegisterCtigateType) SetCtigateen0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtigateFieldCtigateen0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtigateFieldCtigateen0Mask)
	}
}

const (
	RegisterCtigateFieldCtigateen1Shift = 1
	RegisterCtigateFieldCtigateen1Mask  = 0x2
)

// GetCtigateen1 Enable ctichout1. Set to 0 to disable channel propagation.
func (r *RegisterCtigateType) GetCtigateen1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtigateFieldCtigateen1Mask) != 0
}

// SetCtigateen1 Enable ctichout1. Set to 0 to disable channel propagation.
func (r *RegisterCtigateType) SetCtigateen1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtigateFieldCtigateen1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtigateFieldCtigateen1Mask)
	}
}

const (
	RegisterCtigateFieldCtigateen2Shift = 2
	RegisterCtigateFieldCtigateen2Mask  = 0x4
)

// GetCtigateen2 Enable ctichout2. Set to 0 to disable channel propagation.
func (r *RegisterCtigateType) GetCtigateen2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtigateFieldCtigateen2Mask) != 0
}

// SetCtigateen2 Enable ctichout2. Set to 0 to disable channel propagation.
func (r *RegisterCtigateType) SetCtigateen2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtigateFieldCtigateen2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtigateFieldCtigateen2Mask)
	}
}

const (
	RegisterCtigateFieldCtigateen3Shift = 3
	RegisterCtigateFieldCtigateen3Mask  = 0x8
)

// GetCtigateen3 Enable ctichout3. Set to 0 to disable channel propagation.
func (r *RegisterCtigateType) GetCtigateen3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtigateFieldCtigateen3Mask) != 0
}

// SetCtigateen3 Enable ctichout3. Set to 0 to disable channel propagation.
func (r *RegisterCtigateType) SetCtigateen3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtigateFieldCtigateen3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtigateFieldCtigateen3Mask)
	}
}

// RegisterAsicctlType External Multiplexer Control register
type RegisterAsicctlType uint32

func (r *RegisterAsicctlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAsicctlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAsicctlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAsicctlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAsicctlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterItchoutType Integration Test Channel Output register
type RegisterItchoutType uint32

func (r *RegisterItchoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItchoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItchoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItchoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItchoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItchoutFieldCtchoutShift = 0
	RegisterItchoutFieldCtchoutMask  = 0xf
)

// GetCtchout Sets the value of the ctichout outputs
func (r *RegisterItchoutType) GetCtchout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItchoutFieldCtchoutMask) >> RegisterItchoutFieldCtchoutShift)
}

// SetCtchout Sets the value of the ctichout outputs
func (r *RegisterItchoutType) SetCtchout(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterItchoutFieldCtchoutMask)|(uint32(value)<<RegisterItchoutFieldCtchoutShift))
}

// RegisterIttrigoutType Integration Test Trigger Output register
type RegisterIttrigoutType uint32

func (r *RegisterIttrigoutType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIttrigoutType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIttrigoutType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIttrigoutType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIttrigoutType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIttrigoutFieldCttrigoutShift = 0
	RegisterIttrigoutFieldCttrigoutMask  = 0xff
)

// GetCttrigout Sets the value of the ctitrigout outputs
func (r *RegisterIttrigoutType) GetCttrigout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIttrigoutFieldCttrigoutMask) >> RegisterIttrigoutFieldCttrigoutShift)
}

// SetCttrigout Sets the value of the ctitrigout outputs
func (r *RegisterIttrigoutType) SetCttrigout(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIttrigoutFieldCttrigoutMask)|(uint32(value)<<RegisterIttrigoutFieldCttrigoutShift))
}

// RegisterItchinType Integration Test Channel Input register
type RegisterItchinType uint32

func (r *RegisterItchinType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItchinType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItchinType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItchinType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItchinType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItchinFieldCtchinShift = 0
	RegisterItchinFieldCtchinMask  = 0xf
)

// GetCtchin Reads the value of the ctichin inputs.
func (r *RegisterItchinType) GetCtchin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterItchinFieldCtchinMask) >> RegisterItchinFieldCtchinShift)
}

// RegisterItctrlType Integration Mode Control register
type RegisterItctrlType uint32

func (r *RegisterItctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterItctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterItctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterItctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterItctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterItctrlFieldImeShift = 0
	RegisterItctrlFieldImeMask  = 0x1
)

// GetIme Integration Mode Enable
func (r *RegisterItctrlType) GetIme() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterItctrlFieldImeMask) != 0
}

// SetIme Integration Mode Enable
func (r *RegisterItctrlType) SetIme(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterItctrlFieldImeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterItctrlFieldImeMask)
	}
}

// RegisterDevarchType Device Architecture register
type RegisterDevarchType uint32

func (r *RegisterDevarchType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDevarchType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDevarchType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDevarchType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDevarchType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDevarchFieldArchidShift = 0
	RegisterDevarchFieldArchidMask  = 0xffff
)

// GetArchid Indicates the component
func (r *RegisterDevarchType) GetArchid() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDevarchFieldArchidMask) >> RegisterDevarchFieldArchidShift)
}

const (
	RegisterDevarchFieldRevisionShift = 16
	RegisterDevarchFieldRevisionMask  = 0xf0000
)

// GetRevision Indicates the architecture revision
func (r *RegisterDevarchType) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDevarchFieldRevisionMask) >> RegisterDevarchFieldRevisionShift)
}

const (
	RegisterDevarchFieldPresentShift = 20
	RegisterDevarchFieldPresentMask  = 0x100000
)

// GetPresent Indicates whether the DEVARCH register is present
func (r *RegisterDevarchType) GetPresent() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDevarchFieldPresentMask) != 0
}

const (
	RegisterDevarchFieldArchitectShift = 21
	RegisterDevarchFieldArchitectMask  = 0xffe00000
)

// GetArchitect Indicates the component architect
func (r *RegisterDevarchType) GetArchitect() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDevarchFieldArchitectMask) >> RegisterDevarchFieldArchitectShift)
}

// RegisterDevidType Device Configuration register
type RegisterDevidType uint32

func (r *RegisterDevidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDevidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDevidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDevidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDevidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDevidFieldExtmuxnumShift = 0
	RegisterDevidFieldExtmuxnumMask  = 0x1f
)

// GetExtmuxnum Indicates the number of multiplexers available on Trigger Inputs and Trigger Outputs that are using asicctl. The default value of 0b00000 indicates that no multiplexing is present. This value of this bit depends on the Verilog define EXTMUXNUM that you must change accordingly.
func (r *RegisterDevidType) GetExtmuxnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDevidFieldExtmuxnumMask) >> RegisterDevidFieldExtmuxnumShift)
}

const (
	RegisterDevidFieldNumtrigShift = 8
	RegisterDevidFieldNumtrigMask  = 0xff00
)

// GetNumtrig Number of ECT triggers available.
func (r *RegisterDevidType) GetNumtrig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDevidFieldNumtrigMask) >> RegisterDevidFieldNumtrigShift)
}

const (
	RegisterDevidFieldNumchShift = 16
	RegisterDevidFieldNumchMask  = 0xf0000
)

// GetNumch Number of ECT channels available
func (r *RegisterDevidType) GetNumch() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDevidFieldNumchMask) >> RegisterDevidFieldNumchShift)
}

// RegisterDevtypeType Device Type Identifier register
type RegisterDevtypeType uint32

func (r *RegisterDevtypeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDevtypeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDevtypeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDevtypeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDevtypeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDevtypeFieldMajorShift = 0
	RegisterDevtypeFieldMajorMask  = 0xf
)

// GetMajor Major classification of the type of the debug component as specified in the ARM Architecture Specification for this debug and trace component.
func (r *RegisterDevtypeType) GetMajor() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDevtypeFieldMajorMask) >> RegisterDevtypeFieldMajorShift)
}

const (
	RegisterDevtypeFieldSubShift = 4
	RegisterDevtypeFieldSubMask  = 0xf0
)

// GetSub Sub-classification of the type of the debug component as specified in the ARM Architecture Specification within the major classification as specified in the MAJOR field.
func (r *RegisterDevtypeType) GetSub() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDevtypeFieldSubMask) >> RegisterDevtypeFieldSubShift)
}

// RegisterPidr4Type CoreSight Peripheral ID4
type RegisterPidr4Type uint32

func (r *RegisterPidr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPidr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPidr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPidr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPidr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPidr4FieldDes2Shift = 0
	RegisterPidr4FieldDes2Mask  = 0xf
)

// GetDes2 Together, PIDR1.DES_0, PIDR2.DES_1, and PIDR4.DES_2 identify the designer of the component.
func (r *RegisterPidr4Type) GetDes2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPidr4FieldDes2Mask) >> RegisterPidr4FieldDes2Shift)
}

const (
	RegisterPidr4FieldSizeShift = 4
	RegisterPidr4FieldSizeMask  = 0xf0
)

// GetSize Always 0b0000. Indicates that the device only occupies 4KB of memory
func (r *RegisterPidr4Type) GetSize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPidr4FieldSizeMask) >> RegisterPidr4FieldSizeShift)
}

// RegisterPidr5Type CoreSight Peripheral ID5
type RegisterPidr5Type uint32

func (r *RegisterPidr5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPidr5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPidr5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPidr5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPidr5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterPidr6Type CoreSight Peripheral ID6
type RegisterPidr6Type uint32

func (r *RegisterPidr6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPidr6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPidr6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPidr6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPidr6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterPidr7Type CoreSight Peripheral ID7
type RegisterPidr7Type uint32

func (r *RegisterPidr7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPidr7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPidr7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPidr7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPidr7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterPidr0Type CoreSight Peripheral ID0
type RegisterPidr0Type uint32

func (r *RegisterPidr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPidr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPidr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPidr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPidr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPidr0FieldPart0Shift = 0
	RegisterPidr0FieldPart0Mask  = 0xff
)

// GetPart0 Bits[7:0] of the 12-bit part number of the component. The designer of the component assigns this part number.
func (r *RegisterPidr0Type) GetPart0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPidr0FieldPart0Mask) >> RegisterPidr0FieldPart0Shift)
}

// RegisterPidr1Type CoreSight Peripheral ID1
type RegisterPidr1Type uint32

func (r *RegisterPidr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPidr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPidr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPidr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPidr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPidr1FieldPart1Shift = 0
	RegisterPidr1FieldPart1Mask  = 0xf
)

// GetPart1 Bits[11:8] of the 12-bit part number of the component. The designer of the component assigns this part number.
func (r *RegisterPidr1Type) GetPart1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPidr1FieldPart1Mask) >> RegisterPidr1FieldPart1Shift)
}

const (
	RegisterPidr1FieldDes0Shift = 4
	RegisterPidr1FieldDes0Mask  = 0xf0
)

// GetDes0 Together, PIDR1.DES_0, PIDR2.DES_1, and PIDR4.DES_2 identify the designer of the component.
func (r *RegisterPidr1Type) GetDes0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPidr1FieldDes0Mask) >> RegisterPidr1FieldDes0Shift)
}

// RegisterPidr2Type CoreSight Peripheral ID2
type RegisterPidr2Type uint32

func (r *RegisterPidr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPidr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPidr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPidr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPidr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPidr2FieldDes1Shift = 0
	RegisterPidr2FieldDes1Mask  = 0x7
)

// GetDes1 Together, PIDR1.DES_0, PIDR2.DES_1, and PIDR4.DES_2 identify the designer of the component.
func (r *RegisterPidr2Type) GetDes1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPidr2FieldDes1Mask) >> RegisterPidr2FieldDes1Shift)
}

const (
	RegisterPidr2FieldJedecShift = 3
	RegisterPidr2FieldJedecMask  = 0x8
)

// GetJedec Always 1. Indicates that the JEDEC-assigned designer ID is used.
func (r *RegisterPidr2Type) GetJedec() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPidr2FieldJedecMask) != 0
}

const (
	RegisterPidr2FieldRevisionShift = 4
	RegisterPidr2FieldRevisionMask  = 0xf0
)

// GetRevision This device is at r1p0
func (r *RegisterPidr2Type) GetRevision() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPidr2FieldRevisionMask) >> RegisterPidr2FieldRevisionShift)
}

// RegisterPidr3Type CoreSight Peripheral ID3
type RegisterPidr3Type uint32

func (r *RegisterPidr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPidr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPidr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPidr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPidr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPidr3FieldCmodShift = 0
	RegisterPidr3FieldCmodMask  = 0xf
)

// GetCmod Customer Modified. Indicates whether the customer has modified the behavior of the component. In most cases, this field is 0b0000. Customers change this value when they make authorized modifications to this component.
func (r *RegisterPidr3Type) GetCmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPidr3FieldCmodMask) >> RegisterPidr3FieldCmodShift)
}

const (
	RegisterPidr3FieldRevandShift = 4
	RegisterPidr3FieldRevandMask  = 0xf0
)

// GetRevand Indicates minor errata fixes specific to the revision of the component being used, for example metal fixes after implementation. In most cases, this field is 0b0000. ARM recommends that the component designers ensure that a metal fix can change this field if required, for example, by driving it from registers that reset to 0b0000.
func (r *RegisterPidr3Type) GetRevand() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPidr3FieldRevandMask) >> RegisterPidr3FieldRevandShift)
}

// RegisterCidr0Type CoreSight Component ID0
type RegisterCidr0Type uint32

func (r *RegisterCidr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCidr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCidr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCidr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCidr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCidr0FieldPrmbl0Shift = 0
	RegisterCidr0FieldPrmbl0Mask  = 0xff
)

// GetPrmbl0 Preamble[0]. Contains bits[7:0] of the component identification code
func (r *RegisterCidr0Type) GetPrmbl0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCidr0FieldPrmbl0Mask) >> RegisterCidr0FieldPrmbl0Shift)
}

// RegisterCidr1Type CoreSight Component ID1
type RegisterCidr1Type uint32

func (r *RegisterCidr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCidr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCidr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCidr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCidr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCidr1FieldPrmbl1Shift = 0
	RegisterCidr1FieldPrmbl1Mask  = 0xf
)

// GetPrmbl1 Preamble[1]. Contains bits[11:8] of the component identification code.
func (r *RegisterCidr1Type) GetPrmbl1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCidr1FieldPrmbl1Mask) >> RegisterCidr1FieldPrmbl1Shift)
}

const (
	RegisterCidr1FieldClassShift = 4
	RegisterCidr1FieldClassMask  = 0xf0
)

// GetClass Class of the component, for example, whether the component is a ROM table or a generic CoreSight component. Contains bits[15:12] of the component identification code.
func (r *RegisterCidr1Type) GetClass() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCidr1FieldClassMask) >> RegisterCidr1FieldClassShift)
}

// RegisterCidr2Type CoreSight Component ID2
type RegisterCidr2Type uint32

func (r *RegisterCidr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCidr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCidr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCidr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCidr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCidr2FieldPrmbl2Shift = 0
	RegisterCidr2FieldPrmbl2Mask  = 0xff
)

// GetPrmbl2 Preamble[2]. Contains bits[23:16] of the component identification code.
func (r *RegisterCidr2Type) GetPrmbl2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCidr2FieldPrmbl2Mask) >> RegisterCidr2FieldPrmbl2Shift)
}

// RegisterCidr3Type CoreSight Component ID3
type RegisterCidr3Type uint32

func (r *RegisterCidr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCidr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCidr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCidr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCidr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCidr3FieldPrmbl3Shift = 0
	RegisterCidr3FieldPrmbl3Mask  = 0xff
)

// GetPrmbl3 Preamble[3]. Contains bits[31:24] of the component identification code.
func (r *RegisterCidr3Type) GetPrmbl3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCidr3FieldPrmbl3Mask) >> RegisterCidr3FieldPrmbl3Shift)
}
