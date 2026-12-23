//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package dport

import (
	"unsafe"
	"volatile"
)

var (
	Dport = (*_dport)(unsafe.Pointer(uintptr(0x3ff00000)))
)

type _dport struct {
	Probootremapctrl           RegisterProbootremapctrlType
	Appbootremapctrl           RegisterAppbootremapctrlType
	Accesscheck                RegisterAccesscheckType
	Prodportapbmask0           RegisterProdportapbmask0Type
	Prodportapbmask1           RegisterProdportapbmask1Type
	Appdportapbmask0           RegisterAppdportapbmask0Type
	Appdportapbmask1           RegisterAppdportapbmask1Type
	Periclken                  RegisterPericlkenType
	Perirsten                  RegisterPerirstenType
	Wifibbcfg                  RegisterWifibbcfgType
	Wifibbcfg2                 RegisterWifibbcfg2Type
	Appcpuctrla                RegisterAppcpuctrlaType
	Appcpuctrlb                RegisterAppcpuctrlbType
	Appcpuctrlc                RegisterAppcpuctrlcType
	Appcpuctrld                RegisterAppcpuctrldType
	Cpuperconf                 RegisterCpuperconfType
	Procachectrl               RegisterProcachectrlType
	Procachectrl1              RegisterProcachectrl1Type
	Procachelock0addr          RegisterProcachelock0addrType
	Procachelock1addr          RegisterProcachelock1addrType
	Procachelock2addr          RegisterProcachelock2addrType
	Procachelock3addr          RegisterProcachelock3addrType
	Appcachectrl               RegisterAppcachectrlType
	Appcachectrl1              RegisterAppcachectrl1Type
	Appcachelock0addr          RegisterAppcachelock0addrType
	Appcachelock1addr          RegisterAppcachelock1addrType
	Appcachelock2addr          RegisterAppcachelock2addrType
	Appcachelock3addr          RegisterAppcachelock3addrType
	Tracememmuxmode            RegisterTracememmuxmodeType
	Protracememena             RegisterProtracememenaType
	Apptracememena             RegisterApptracememenaType
	Cachemuxmode               RegisterCachemuxmodeType
	Immupagemode               RegisterImmupagemodeType
	Dmmupagemode               RegisterDmmupagemodeType
	Rommpuena                  RegisterRommpuenaType
	Mempdmask                  RegisterMempdmaskType
	Rompdctrl                  RegisterRompdctrlType
	Romfoctrl                  RegisterRomfoctrlType
	Srampdctrl0                RegisterSrampdctrl0Type
	Srampdctrl1                RegisterSrampdctrl1Type
	Sramfoctrl0                RegisterSramfoctrl0Type
	Sramfoctrl1                RegisterSramfoctrl1Type
	Iramdramahbsel             RegisterIramdramahbselType
	Tagfoctrl                  RegisterTagfoctrlType
	Ahblitemask                RegisterAhblitemaskType
	Ahbmputable0               RegisterAhbmputable0Type
	Ahbmputable1               RegisterAhbmputable1Type
	Hostinfsel                 RegisterHostinfselType
	Peripclken                 RegisterPeripclkenType
	Periprsten                 RegisterPeriprstenType
	Slavespiconfig             RegisterSlavespiconfigType
	Wificlken                  RegisterWificlkenType
	Corersten                  RegisterCorerstenType
	Btlpckdivint               RegisterBtlpckdivintType
	Btlpckdivfrac              RegisterBtlpckdivfracType
	Cpuintrfromcpu0            RegisterCpuintrfromcpu0Type
	Cpuintrfromcpu1            RegisterCpuintrfromcpu1Type
	Cpuintrfromcpu2            RegisterCpuintrfromcpu2Type
	Cpuintrfromcpu3            RegisterCpuintrfromcpu3Type
	Prointrstatus0             RegisterProintrstatus0Type
	Prointrstatus1             RegisterProintrstatus1Type
	Prointrstatus2             RegisterProintrstatus2Type
	Appintrstatus0             RegisterAppintrstatus0Type
	Appintrstatus1             RegisterAppintrstatus1Type
	Appintrstatus2             RegisterAppintrstatus2Type
	Promacintrmap              RegisterPromacintrmapType
	Promacnmimap               RegisterPromacnmimapType
	Probbintmap                RegisterProbbintmapType
	Probtmacintmap             RegisterProbtmacintmapType
	Probtbbintmap              RegisterProbtbbintmapType
	Probtbbnmimap              RegisterProbtbbnmimapType
	Prorwbtirqmap              RegisterProrwbtirqmapType
	Prorwbleirqmap             RegisterProrwbleirqmapType
	Prorwbtnmimap              RegisterProrwbtnmimapType
	Prorwblenmimap             RegisterProrwblenmimapType
	Proslc0intrmap             RegisterProslc0intrmapType
	Proslc1intrmap             RegisterProslc1intrmapType
	Prouhci0intrmap            RegisterProuhci0intrmapType
	Prouhci1intrmap            RegisterProuhci1intrmapType
	Protgt0levelintmap         RegisterProtgt0levelintmapType
	Protgt1levelintmap         RegisterProtgt1levelintmapType
	Protgwdtlevelintmap        RegisterProtgwdtlevelintmapType
	Protglactlevelintmap       RegisterProtglactlevelintmapType
	Protg1t0levelintmap        RegisterProtg1t0levelintmapType
	Protg1t1levelintmap        RegisterProtg1t1levelintmapType
	Protg1wdtlevelintmap       RegisterProtg1wdtlevelintmapType
	Protg1lactlevelintmap      RegisterProtg1lactlevelintmapType
	Progpiointerruptmap        RegisterProgpiointerruptmapType
	Progpiointerruptnmimap     RegisterProgpiointerruptnmimapType
	Procpuintrfromcpu0map      RegisterProcpuintrfromcpu0mapType
	Procpuintrfromcpu1map      RegisterProcpuintrfromcpu1mapType
	Procpuintrfromcpu2map      RegisterProcpuintrfromcpu2mapType
	Procpuintrfromcpu3map      RegisterProcpuintrfromcpu3mapType
	Prospiintr0map             RegisterProspiintr0mapType
	Prospiintr1map             RegisterProspiintr1mapType
	Prospiintr2map             RegisterProspiintr2mapType
	Prospiintr3map             RegisterProspiintr3mapType
	Proi2s0intmap              RegisterProi2s0intmapType
	Proi2s1intmap              RegisterProi2s1intmapType
	Prouartintrmap             RegisterProuartintrmapType
	Prouart1intrmap            RegisterProuart1intrmapType
	Prouart2intrmap            RegisterProuart2intrmapType
	Prosdiohostinterruptmap    RegisterProsdiohostinterruptmapType
	Proemacintmap              RegisterProemacintmapType
	Propwm0intrmap             RegisterPropwm0intrmapType
	Propwm1intrmap             RegisterPropwm1intrmapType
	Propwm2intrmap             RegisterPropwm2intrmapType
	Propwm3intrmap             RegisterPropwm3intrmapType
	Proledcintmap              RegisterProledcintmapType
	Proefuseintmap             RegisterProefuseintmapType
	Procanintmap               RegisterProcanintmapType
	Prortccoreintrmap          RegisterPrortccoreintrmapType
	Prormtintrmap              RegisterPrormtintrmapType
	Propcntintrmap             RegisterPropcntintrmapType
	Proi2cext0intrmap          RegisterProi2cext0intrmapType
	Proi2cext1intrmap          RegisterProi2cext1intrmapType
	Prorsaintrmap              RegisterProrsaintrmapType
	Prospi1dmaintmap           RegisterProspi1dmaintmapType
	Prospi2dmaintmap           RegisterProspi2dmaintmapType
	Prospi3dmaintmap           RegisterProspi3dmaintmapType
	Prowdgintmap               RegisterProwdgintmapType
	Protimerint1map            RegisterProtimerint1mapType
	Protimerint2map            RegisterProtimerint2mapType
	Protgt0edgeintmap          RegisterProtgt0edgeintmapType
	Protgt1edgeintmap          RegisterProtgt1edgeintmapType
	Protgwdtedgeintmap         RegisterProtgwdtedgeintmapType
	Protglactedgeintmap        RegisterProtglactedgeintmapType
	Protg1t0edgeintmap         RegisterProtg1t0edgeintmapType
	Protg1t1edgeintmap         RegisterProtg1t1edgeintmapType
	Protg1wdtedgeintmap        RegisterProtg1wdtedgeintmapType
	Protg1lactedgeintmap       RegisterProtg1lactedgeintmapType
	Prommuiaintmap             RegisterPrommuiaintmapType
	Prompuiaintmap             RegisterPrompuiaintmapType
	Procacheiaintmap           RegisterProcacheiaintmapType
	Appmacintrmap              RegisterAppmacintrmapType
	Appmacnmimap               RegisterAppmacnmimapType
	Appbbintmap                RegisterAppbbintmapType
	Appbtmacintmap             RegisterAppbtmacintmapType
	Appbtbbintmap              RegisterAppbtbbintmapType
	Appbtbbnmimap              RegisterAppbtbbnmimapType
	Apprwbtirqmap              RegisterApprwbtirqmapType
	Apprwbleirqmap             RegisterApprwbleirqmapType
	Apprwbtnmimap              RegisterApprwbtnmimapType
	Apprwblenmimap             RegisterApprwblenmimapType
	Appslc0intrmap             RegisterAppslc0intrmapType
	Appslc1intrmap             RegisterAppslc1intrmapType
	Appuhci0intrmap            RegisterAppuhci0intrmapType
	Appuhci1intrmap            RegisterAppuhci1intrmapType
	Apptgt0levelintmap         RegisterApptgt0levelintmapType
	Apptgt1levelintmap         RegisterApptgt1levelintmapType
	Apptgwdtlevelintmap        RegisterApptgwdtlevelintmapType
	Apptglactlevelintmap       RegisterApptglactlevelintmapType
	Apptg1t0levelintmap        RegisterApptg1t0levelintmapType
	Apptg1t1levelintmap        RegisterApptg1t1levelintmapType
	Apptg1wdtlevelintmap       RegisterApptg1wdtlevelintmapType
	Apptg1lactlevelintmap      RegisterApptg1lactlevelintmapType
	Appgpiointerruptmap        RegisterAppgpiointerruptmapType
	Appgpiointerruptnmimap     RegisterAppgpiointerruptnmimapType
	Appcpuintrfromcpu0map      RegisterAppcpuintrfromcpu0mapType
	Appcpuintrfromcpu1map      RegisterAppcpuintrfromcpu1mapType
	Appcpuintrfromcpu2map      RegisterAppcpuintrfromcpu2mapType
	Appcpuintrfromcpu3map      RegisterAppcpuintrfromcpu3mapType
	Appspiintr0map             RegisterAppspiintr0mapType
	Appspiintr1map             RegisterAppspiintr1mapType
	Appspiintr2map             RegisterAppspiintr2mapType
	Appspiintr3map             RegisterAppspiintr3mapType
	Appi2s0intmap              RegisterAppi2s0intmapType
	Appi2s1intmap              RegisterAppi2s1intmapType
	Appuartintrmap             RegisterAppuartintrmapType
	Appuart1intrmap            RegisterAppuart1intrmapType
	Appuart2intrmap            RegisterAppuart2intrmapType
	Appsdiohostinterruptmap    RegisterAppsdiohostinterruptmapType
	Appemacintmap              RegisterAppemacintmapType
	Apppwm0intrmap             RegisterApppwm0intrmapType
	Apppwm1intrmap             RegisterApppwm1intrmapType
	Apppwm2intrmap             RegisterApppwm2intrmapType
	Apppwm3intrmap             RegisterApppwm3intrmapType
	Appledcintmap              RegisterAppledcintmapType
	Appefuseintmap             RegisterAppefuseintmapType
	Appcanintmap               RegisterAppcanintmapType
	Apprtccoreintrmap          RegisterApprtccoreintrmapType
	Apprmtintrmap              RegisterApprmtintrmapType
	Apppcntintrmap             RegisterApppcntintrmapType
	Appi2cext0intrmap          RegisterAppi2cext0intrmapType
	Appi2cext1intrmap          RegisterAppi2cext1intrmapType
	Apprsaintrmap              RegisterApprsaintrmapType
	Appspi1dmaintmap           RegisterAppspi1dmaintmapType
	Appspi2dmaintmap           RegisterAppspi2dmaintmapType
	Appspi3dmaintmap           RegisterAppspi3dmaintmapType
	Appwdgintmap               RegisterAppwdgintmapType
	Apptimerint1map            RegisterApptimerint1mapType
	Apptimerint2map            RegisterApptimerint2mapType
	Apptgt0edgeintmap          RegisterApptgt0edgeintmapType
	Apptgt1edgeintmap          RegisterApptgt1edgeintmapType
	Apptgwdtedgeintmap         RegisterApptgwdtedgeintmapType
	Apptglactedgeintmap        RegisterApptglactedgeintmapType
	Apptg1t0edgeintmap         RegisterApptg1t0edgeintmapType
	Apptg1t1edgeintmap         RegisterApptg1t1edgeintmapType
	Apptg1wdtedgeintmap        RegisterApptg1wdtedgeintmapType
	Apptg1lactedgeintmap       RegisterApptg1lactedgeintmapType
	Appmmuiaintmap             RegisterAppmmuiaintmapType
	Appmpuiaintmap             RegisterAppmpuiaintmapType
	Appcacheiaintmap           RegisterAppcacheiaintmapType
	Ahblitemputableuart        RegisterAhblitemputableuartType
	Ahblitemputablespi1        RegisterAhblitemputablespi1Type
	Ahblitemputablespi0        RegisterAhblitemputablespi0Type
	Ahblitemputablegpio        RegisterAhblitemputablegpioType
	Ahblitemputablefe2         RegisterAhblitemputablefe2Type
	Ahblitemputablefe          RegisterAhblitemputablefeType
	Ahblitemputabletimer       RegisterAhblitemputabletimerType
	Ahblitemputablertc         RegisterAhblitemputablertcType
	Ahblitemputableiomux       RegisterAhblitemputableiomuxType
	Ahblitemputablewdg         RegisterAhblitemputablewdgType
	Ahblitemputablehinf        RegisterAhblitemputablehinfType
	Ahblitemputableuhci1       RegisterAhblitemputableuhci1Type
	Ahblitemputablemisc        RegisterAhblitemputablemiscType
	Ahblitemputablei2c         RegisterAhblitemputablei2cType
	Ahblitemputablei2s0        RegisterAhblitemputablei2s0Type
	Ahblitemputableuart1       RegisterAhblitemputableuart1Type
	Ahblitemputablebt          RegisterAhblitemputablebtType
	Ahblitemputablebtbuffer    RegisterAhblitemputablebtbufferType
	Ahblitemputablei2cext0     RegisterAhblitemputablei2cext0Type
	Ahblitemputableuhci0       RegisterAhblitemputableuhci0Type
	Ahblitemputableslchost     RegisterAhblitemputableslchostType
	Ahblitemputablermt         RegisterAhblitemputablermtType
	Ahblitemputablepcnt        RegisterAhblitemputablepcntType
	Ahblitemputableslc         RegisterAhblitemputableslcType
	Ahblitemputableledc        RegisterAhblitemputableledcType
	Ahblitemputableefuse       RegisterAhblitemputableefuseType
	Ahblitemputablespiencrypt  RegisterAhblitemputablespiencryptType
	Ahblitemputablebb          RegisterAhblitemputablebbType
	Ahblitemputablepwm0        RegisterAhblitemputablepwm0Type
	Ahblitemputabletimergroup  RegisterAhblitemputabletimergroupType
	Ahblitemputabletimergroup1 RegisterAhblitemputabletimergroup1Type
	Ahblitemputablespi2        RegisterAhblitemputablespi2Type
	Ahblitemputablespi3        RegisterAhblitemputablespi3Type
	Ahblitemputableapbctrl     RegisterAhblitemputableapbctrlType
	Ahblitemputablei2cext1     RegisterAhblitemputablei2cext1Type
	Ahblitemputablesdiohost    RegisterAhblitemputablesdiohostType
	Ahblitemputableemac        RegisterAhblitemputableemacType
	Ahblitemputablecan         RegisterAhblitemputablecanType
	Ahblitemputablepwm1        RegisterAhblitemputablepwm1Type
	Ahblitemputablei2s1        RegisterAhblitemputablei2s1Type
	Ahblitemputableuart2       RegisterAhblitemputableuart2Type
	Ahblitemputablepwm2        RegisterAhblitemputablepwm2Type
	Ahblitemputablepwm3        RegisterAhblitemputablepwm3Type
	Ahblitemputablerwbt        RegisterAhblitemputablerwbtType
	Ahblitemputablebtmac       RegisterAhblitemputablebtmacType
	Ahblitemputablewifimac     RegisterAhblitemputablewifimacType
	Ahblitemputablepwr         RegisterAhblitemputablepwrType
	Memaccessdbug0             RegisterMemaccessdbug0Type
	Memaccessdbug1             RegisterMemaccessdbug1Type
	Prodcachedbug0             RegisterProdcachedbug0Type
	Prodcachedbug1             RegisterProdcachedbug1Type
	Prodcachedbug2             RegisterProdcachedbug2Type
	Prodcachedbug3             RegisterProdcachedbug3Type
	Prodcachedbug4             RegisterProdcachedbug4Type
	Prodcachedbug5             RegisterProdcachedbug5Type
	Prodcachedbug6             RegisterProdcachedbug6Type
	Prodcachedbug7             RegisterProdcachedbug7Type
	Prodcachedbug8             RegisterProdcachedbug8Type
	Prodcachedbug9             RegisterProdcachedbug9Type
	Appdcachedbug0             RegisterAppdcachedbug0Type
	Appdcachedbug1             RegisterAppdcachedbug1Type
	Appdcachedbug2             RegisterAppdcachedbug2Type
	Appdcachedbug3             RegisterAppdcachedbug3Type
	Appdcachedbug4             RegisterAppdcachedbug4Type
	Appdcachedbug5             RegisterAppdcachedbug5Type
	Appdcachedbug6             RegisterAppdcachedbug6Type
	Appdcachedbug7             RegisterAppdcachedbug7Type
	Appdcachedbug8             RegisterAppdcachedbug8Type
	Appdcachedbug9             RegisterAppdcachedbug9Type
	Procpurecordctrl           RegisterProcpurecordctrlType
	Procpurecordstatus         RegisterProcpurecordstatusType
	Procpurecordpid            RegisterProcpurecordpidType
	Procpurecordpdebuginst     RegisterProcpurecordpdebuginstType
	Procpurecordpdebugstatus   RegisterProcpurecordpdebugstatusType
	Procpurecordpdebugdata     RegisterProcpurecordpdebugdataType
	Procpurecordpdebugpc       RegisterProcpurecordpdebugpcType
	Procpurecordpdebugls0stat  RegisterProcpurecordpdebugls0statType
	Procpurecordpdebugls0addr  RegisterProcpurecordpdebugls0addrType
	Procpurecordpdebugls0data  RegisterProcpurecordpdebugls0dataType
	Appcpurecordctrl           RegisterAppcpurecordctrlType
	Appcpurecordstatus         RegisterAppcpurecordstatusType
	Appcpurecordpid            RegisterAppcpurecordpidType
	Appcpurecordpdebuginst     RegisterAppcpurecordpdebuginstType
	Appcpurecordpdebugstatus   RegisterAppcpurecordpdebugstatusType
	Appcpurecordpdebugdata     RegisterAppcpurecordpdebugdataType
	Appcpurecordpdebugpc       RegisterAppcpurecordpdebugpcType
	Appcpurecordpdebugls0stat  RegisterAppcpurecordpdebugls0statType
	Appcpurecordpdebugls0addr  RegisterAppcpurecordpdebugls0addrType
	Appcpurecordpdebugls0data  RegisterAppcpurecordpdebugls0dataType
	Rsapdctrl                  RegisterRsapdctrlType
	Rommputable0               RegisterRommputable0Type
	Rommputable1               RegisterRommputable1Type
	Rommputable2               RegisterRommputable2Type
	Rommputable3               RegisterRommputable3Type
	Shrommputable0             RegisterShrommputable0Type
	Shrommputable1             RegisterShrommputable1Type
	Shrommputable2             RegisterShrommputable2Type
	Shrommputable3             RegisterShrommputable3Type
	Shrommputable4             RegisterShrommputable4Type
	Shrommputable5             RegisterShrommputable5Type
	Shrommputable6             RegisterShrommputable6Type
	Shrommputable7             RegisterShrommputable7Type
	Shrommputable8             RegisterShrommputable8Type
	Shrommputable9             RegisterShrommputable9Type
	Shrommputable10            RegisterShrommputable10Type
	Shrommputable11            RegisterShrommputable11Type
	Shrommputable12            RegisterShrommputable12Type
	Shrommputable13            RegisterShrommputable13Type
	Shrommputable14            RegisterShrommputable14Type
	Shrommputable15            RegisterShrommputable15Type
	Shrommputable16            RegisterShrommputable16Type
	Shrommputable17            RegisterShrommputable17Type
	Shrommputable18            RegisterShrommputable18Type
	Shrommputable19            RegisterShrommputable19Type
	Shrommputable20            RegisterShrommputable20Type
	Shrommputable21            RegisterShrommputable21Type
	Shrommputable22            RegisterShrommputable22Type
	Shrommputable23            RegisterShrommputable23Type
	Immutable0                 RegisterImmutable0Type
	Immutable1                 RegisterImmutable1Type
	Immutable2                 RegisterImmutable2Type
	Immutable3                 RegisterImmutable3Type
	Immutable4                 RegisterImmutable4Type
	Immutable5                 RegisterImmutable5Type
	Immutable6                 RegisterImmutable6Type
	Immutable7                 RegisterImmutable7Type
	Immutable8                 RegisterImmutable8Type
	Immutable9                 RegisterImmutable9Type
	Immutable10                RegisterImmutable10Type
	Immutable11                RegisterImmutable11Type
	Immutable12                RegisterImmutable12Type
	Immutable13                RegisterImmutable13Type
	Immutable14                RegisterImmutable14Type
	Immutable15                RegisterImmutable15Type
	Dmmutable0                 RegisterDmmutable0Type
	Dmmutable1                 RegisterDmmutable1Type
	Dmmutable2                 RegisterDmmutable2Type
	Dmmutable3                 RegisterDmmutable3Type
	Dmmutable4                 RegisterDmmutable4Type
	Dmmutable5                 RegisterDmmutable5Type
	Dmmutable6                 RegisterDmmutable6Type
	Dmmutable7                 RegisterDmmutable7Type
	Dmmutable8                 RegisterDmmutable8Type
	Dmmutable9                 RegisterDmmutable9Type
	Dmmutable10                RegisterDmmutable10Type
	Dmmutable11                RegisterDmmutable11Type
	Dmmutable12                RegisterDmmutable12Type
	Dmmutable13                RegisterDmmutable13Type
	Dmmutable14                RegisterDmmutable14Type
	Dmmutable15                RegisterDmmutable15Type
	Prointrusionctrl           RegisterProintrusionctrlType
	Prointrusionstatus         RegisterProintrusionstatusType
	Appintrusionctrl           RegisterAppintrusionctrlType
	Appintrusionstatus         RegisterAppintrusionstatusType
	Frontendmempd              RegisterFrontendmempdType
	Mmuiainten                 RegisterMmuiaintenType
	Mpuiainten                 RegisterMpuiaintenType
	Cacheiainten               RegisterCacheiaintenType
	Securebootctrl             RegisterSecurebootctrlType
	Spidmachansel              RegisterSpidmachanselType
	Provecbasectrl             RegisterProvecbasectrlType
	Provecbaseset              RegisterProvecbasesetType
	Appvecbasectrl             RegisterAppvecbasectrlType
	Appvecbaseset              RegisterAppvecbasesetType
	_                          [2624]byte
	Date                       RegisterDateType
}

type RegisterProbootremapctrlType uint32

func (r *RegisterProbootremapctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProbootremapctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProbootremapctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProbootremapctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProbootremapctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProbootremapctrlFieldProbootremapShift = 0
	RegisterProbootremapctrlFieldProbootremapMask  = 0x1
)

func (r *RegisterProbootremapctrlType) GetProbootremap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProbootremapctrlFieldProbootremapMask) != 0
}

func (r *RegisterProbootremapctrlType) SetProbootremap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProbootremapctrlFieldProbootremapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProbootremapctrlFieldProbootremapMask)
	}
}

type RegisterAppbootremapctrlType uint32

func (r *RegisterAppbootremapctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppbootremapctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppbootremapctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppbootremapctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppbootremapctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppbootremapctrlFieldAppbootremapShift = 0
	RegisterAppbootremapctrlFieldAppbootremapMask  = 0x1
)

func (r *RegisterAppbootremapctrlType) GetAppbootremap() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppbootremapctrlFieldAppbootremapMask) != 0
}

func (r *RegisterAppbootremapctrlType) SetAppbootremap(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppbootremapctrlFieldAppbootremapMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppbootremapctrlFieldAppbootremapMask)
	}
}

type RegisterAccesscheckType uint32

func (r *RegisterAccesscheckType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAccesscheckType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAccesscheckType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAccesscheckType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAccesscheckType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAccesscheckFieldProShift = 0
	RegisterAccesscheckFieldProMask  = 0x1
)

func (r *RegisterAccesscheckType) GetPro() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAccesscheckFieldProMask) != 0
}

const (
	RegisterAccesscheckFieldAppShift = 8
	RegisterAccesscheckFieldAppMask  = 0x100
)

func (r *RegisterAccesscheckType) GetApp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAccesscheckFieldAppMask) != 0
}

type RegisterProdportapbmask0Type uint32

func (r *RegisterProdportapbmask0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdportapbmask0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdportapbmask0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdportapbmask0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdportapbmask0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdportapbmask0FieldProdportapbmask0Shift = 0
	RegisterProdportapbmask0FieldProdportapbmask0Mask  = 0xffffffff
)

func (r *RegisterProdportapbmask0Type) GetProdportapbmask0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdportapbmask0FieldProdportapbmask0Mask) >> RegisterProdportapbmask0FieldProdportapbmask0Shift)
}

func (r *RegisterProdportapbmask0Type) SetProdportapbmask0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdportapbmask0FieldProdportapbmask0Mask)|(uint32(value)<<RegisterProdportapbmask0FieldProdportapbmask0Shift))
}

type RegisterProdportapbmask1Type uint32

func (r *RegisterProdportapbmask1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdportapbmask1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdportapbmask1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdportapbmask1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdportapbmask1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdportapbmask1FieldProdportapbmask1Shift = 0
	RegisterProdportapbmask1FieldProdportapbmask1Mask  = 0xffffffff
)

func (r *RegisterProdportapbmask1Type) GetProdportapbmask1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdportapbmask1FieldProdportapbmask1Mask) >> RegisterProdportapbmask1FieldProdportapbmask1Shift)
}

func (r *RegisterProdportapbmask1Type) SetProdportapbmask1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProdportapbmask1FieldProdportapbmask1Mask)|(uint32(value)<<RegisterProdportapbmask1FieldProdportapbmask1Shift))
}

type RegisterAppdportapbmask0Type uint32

func (r *RegisterAppdportapbmask0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppdportapbmask0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppdportapbmask0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppdportapbmask0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppdportapbmask0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppdportapbmask0FieldAppdportapbmask0Shift = 0
	RegisterAppdportapbmask0FieldAppdportapbmask0Mask  = 0xffffffff
)

func (r *RegisterAppdportapbmask0Type) GetAppdportapbmask0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppdportapbmask0FieldAppdportapbmask0Mask) >> RegisterAppdportapbmask0FieldAppdportapbmask0Shift)
}

func (r *RegisterAppdportapbmask0Type) SetAppdportapbmask0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppdportapbmask0FieldAppdportapbmask0Mask)|(uint32(value)<<RegisterAppdportapbmask0FieldAppdportapbmask0Shift))
}

type RegisterAppdportapbmask1Type uint32

func (r *RegisterAppdportapbmask1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppdportapbmask1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppdportapbmask1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppdportapbmask1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppdportapbmask1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppdportapbmask1FieldAppdportapbmask1Shift = 0
	RegisterAppdportapbmask1FieldAppdportapbmask1Mask  = 0xffffffff
)

func (r *RegisterAppdportapbmask1Type) GetAppdportapbmask1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppdportapbmask1FieldAppdportapbmask1Mask) >> RegisterAppdportapbmask1FieldAppdportapbmask1Shift)
}

func (r *RegisterAppdportapbmask1Type) SetAppdportapbmask1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppdportapbmask1FieldAppdportapbmask1Mask)|(uint32(value)<<RegisterAppdportapbmask1FieldAppdportapbmask1Shift))
}

type RegisterPericlkenType uint32

func (r *RegisterPericlkenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPericlkenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPericlkenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPericlkenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPericlkenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPericlkenFieldPericlkenShift = 0
	RegisterPericlkenFieldPericlkenMask  = 0xffffffff
)

func (r *RegisterPericlkenType) GetPericlken() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPericlkenFieldPericlkenMask) >> RegisterPericlkenFieldPericlkenShift)
}

func (r *RegisterPericlkenType) SetPericlken(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPericlkenFieldPericlkenMask)|(uint32(value)<<RegisterPericlkenFieldPericlkenShift))
}

type RegisterPerirstenType uint32

func (r *RegisterPerirstenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPerirstenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPerirstenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPerirstenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPerirstenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPerirstenFieldPerirstenShift = 0
	RegisterPerirstenFieldPerirstenMask  = 0xffffffff
)

func (r *RegisterPerirstenType) GetPerirsten() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPerirstenFieldPerirstenMask) >> RegisterPerirstenFieldPerirstenShift)
}

func (r *RegisterPerirstenType) SetPerirsten(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPerirstenFieldPerirstenMask)|(uint32(value)<<RegisterPerirstenFieldPerirstenShift))
}

type RegisterWifibbcfgType uint32

func (r *RegisterWifibbcfgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWifibbcfgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWifibbcfgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWifibbcfgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWifibbcfgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWifibbcfgFieldWifibbcfgShift = 0
	RegisterWifibbcfgFieldWifibbcfgMask  = 0xffffffff
)

func (r *RegisterWifibbcfgType) GetWifibbcfg() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWifibbcfgFieldWifibbcfgMask) >> RegisterWifibbcfgFieldWifibbcfgShift)
}

func (r *RegisterWifibbcfgType) SetWifibbcfg(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWifibbcfgFieldWifibbcfgMask)|(uint32(value)<<RegisterWifibbcfgFieldWifibbcfgShift))
}

type RegisterWifibbcfg2Type uint32

func (r *RegisterWifibbcfg2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWifibbcfg2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWifibbcfg2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWifibbcfg2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWifibbcfg2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWifibbcfg2FieldWifibbcfg2Shift = 0
	RegisterWifibbcfg2FieldWifibbcfg2Mask  = 0xffffffff
)

func (r *RegisterWifibbcfg2Type) GetWifibbcfg2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWifibbcfg2FieldWifibbcfg2Mask) >> RegisterWifibbcfg2FieldWifibbcfg2Shift)
}

func (r *RegisterWifibbcfg2Type) SetWifibbcfg2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWifibbcfg2FieldWifibbcfg2Mask)|(uint32(value)<<RegisterWifibbcfg2FieldWifibbcfg2Shift))
}

type RegisterAppcpuctrlaType uint32

func (r *RegisterAppcpuctrlaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpuctrlaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpuctrlaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpuctrlaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpuctrlaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpuctrlaFieldAppcpuresettingShift = 0
	RegisterAppcpuctrlaFieldAppcpuresettingMask  = 0x1
)

func (r *RegisterAppcpuctrlaType) GetAppcpuresetting() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcpuctrlaFieldAppcpuresettingMask) != 0
}

func (r *RegisterAppcpuctrlaType) SetAppcpuresetting(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcpuctrlaFieldAppcpuresettingMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcpuctrlaFieldAppcpuresettingMask)
	}
}

type RegisterAppcpuctrlbType uint32

func (r *RegisterAppcpuctrlbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpuctrlbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpuctrlbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpuctrlbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpuctrlbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpuctrlbFieldAppcpuclkgateenShift = 0
	RegisterAppcpuctrlbFieldAppcpuclkgateenMask  = 0x1
)

func (r *RegisterAppcpuctrlbType) GetAppcpuclkgateen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcpuctrlbFieldAppcpuclkgateenMask) != 0
}

func (r *RegisterAppcpuctrlbType) SetAppcpuclkgateen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcpuctrlbFieldAppcpuclkgateenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcpuctrlbFieldAppcpuclkgateenMask)
	}
}

type RegisterAppcpuctrlcType uint32

func (r *RegisterAppcpuctrlcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpuctrlcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpuctrlcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpuctrlcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpuctrlcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpuctrlcFieldAppcpurunstallShift = 0
	RegisterAppcpuctrlcFieldAppcpurunstallMask  = 0x1
)

func (r *RegisterAppcpuctrlcType) GetAppcpurunstall() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcpuctrlcFieldAppcpurunstallMask) != 0
}

func (r *RegisterAppcpuctrlcType) SetAppcpurunstall(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcpuctrlcFieldAppcpurunstallMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcpuctrlcFieldAppcpurunstallMask)
	}
}

type RegisterAppcpuctrldType uint32

func (r *RegisterAppcpuctrldType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpuctrldType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpuctrldType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpuctrldType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpuctrldType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpuctrldFieldAppcpubootaddrShift = 0
	RegisterAppcpuctrldFieldAppcpubootaddrMask  = 0xffffffff
)

func (r *RegisterAppcpuctrldType) GetAppcpubootaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppcpuctrldFieldAppcpubootaddrMask) >> RegisterAppcpuctrldFieldAppcpubootaddrShift)
}

func (r *RegisterAppcpuctrldType) SetAppcpubootaddr(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcpuctrldFieldAppcpubootaddrMask)|(uint32(value)<<RegisterAppcpuctrldFieldAppcpubootaddrShift))
}

type RegisterCpuperconfType uint32

func (r *RegisterCpuperconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuperconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuperconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuperconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuperconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuperconfFieldCpuperiodselShift = 0
	RegisterCpuperconfFieldCpuperiodselMask  = 0x3
)

func (r *RegisterCpuperconfType) GetCpuperiodsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCpuperconfFieldCpuperiodselMask) >> RegisterCpuperconfFieldCpuperiodselShift)
}

func (r *RegisterCpuperconfType) SetCpuperiodsel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpuperconfFieldCpuperiodselMask)|(uint32(value)<<RegisterCpuperconfFieldCpuperiodselShift))
}

const (
	RegisterCpuperconfFieldLowspeedclkselShift = 2
	RegisterCpuperconfFieldLowspeedclkselMask  = 0x4
)

func (r *RegisterCpuperconfType) GetLowspeedclksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuperconfFieldLowspeedclkselMask) != 0
}

func (r *RegisterCpuperconfType) SetLowspeedclksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuperconfFieldLowspeedclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuperconfFieldLowspeedclkselMask)
	}
}

const (
	RegisterCpuperconfFieldFastclkrtcselShift = 3
	RegisterCpuperconfFieldFastclkrtcselMask  = 0x8
)

func (r *RegisterCpuperconfType) GetFastclkrtcsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuperconfFieldFastclkrtcselMask) != 0
}

func (r *RegisterCpuperconfType) SetFastclkrtcsel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuperconfFieldFastclkrtcselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuperconfFieldFastclkrtcselMask)
	}
}

type RegisterProcachectrlType uint32

func (r *RegisterProcachectrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcachectrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcachectrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcachectrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcachectrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcachectrlFieldProcachemodeShift = 2
	RegisterProcachectrlFieldProcachemodeMask  = 0x4
)

func (r *RegisterProcachectrlType) GetProcachemode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrlFieldProcachemodeMask) != 0
}

func (r *RegisterProcachectrlType) SetProcachemode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrlFieldProcachemodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrlFieldProcachemodeMask)
	}
}

const (
	RegisterProcachectrlFieldProcacheenableShift = 3
	RegisterProcachectrlFieldProcacheenableMask  = 0x8
)

func (r *RegisterProcachectrlType) GetProcacheenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrlFieldProcacheenableMask) != 0
}

func (r *RegisterProcachectrlType) SetProcacheenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrlFieldProcacheenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrlFieldProcacheenableMask)
	}
}

const (
	RegisterProcachectrlFieldProcacheflushenaShift = 4
	RegisterProcachectrlFieldProcacheflushenaMask  = 0x10
)

func (r *RegisterProcachectrlType) GetProcacheflushena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrlFieldProcacheflushenaMask) != 0
}

func (r *RegisterProcachectrlType) SetProcacheflushena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrlFieldProcacheflushenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrlFieldProcacheflushenaMask)
	}
}

const (
	RegisterProcachectrlFieldProcacheflushdoneShift = 5
	RegisterProcachectrlFieldProcacheflushdoneMask  = 0x20
)

func (r *RegisterProcachectrlType) GetProcacheflushdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrlFieldProcacheflushdoneMask) != 0
}

const (
	RegisterProcachectrlFieldProcachelock0enShift = 6
	RegisterProcachectrlFieldProcachelock0enMask  = 0x40
)

func (r *RegisterProcachectrlType) GetProcachelock0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrlFieldProcachelock0enMask) != 0
}

func (r *RegisterProcachectrlType) SetProcachelock0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrlFieldProcachelock0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrlFieldProcachelock0enMask)
	}
}

const (
	RegisterProcachectrlFieldProcachelock1enShift = 7
	RegisterProcachectrlFieldProcachelock1enMask  = 0x80
)

func (r *RegisterProcachectrlType) GetProcachelock1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrlFieldProcachelock1enMask) != 0
}

func (r *RegisterProcachectrlType) SetProcachelock1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrlFieldProcachelock1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrlFieldProcachelock1enMask)
	}
}

const (
	RegisterProcachectrlFieldProcachelock2enShift = 8
	RegisterProcachectrlFieldProcachelock2enMask  = 0x100
)

func (r *RegisterProcachectrlType) GetProcachelock2en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrlFieldProcachelock2enMask) != 0
}

func (r *RegisterProcachectrlType) SetProcachelock2en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrlFieldProcachelock2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrlFieldProcachelock2enMask)
	}
}

const (
	RegisterProcachectrlFieldProcachelock3enShift = 9
	RegisterProcachectrlFieldProcachelock3enMask  = 0x200
)

func (r *RegisterProcachectrlType) GetProcachelock3en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrlFieldProcachelock3enMask) != 0
}

func (r *RegisterProcachectrlType) SetProcachelock3en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrlFieldProcachelock3enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrlFieldProcachelock3enMask)
	}
}

const (
	RegisterProcachectrlFieldProsingleiramenaShift = 10
	RegisterProcachectrlFieldProsingleiramenaMask  = 0x400
)

func (r *RegisterProcachectrlType) GetProsingleiramena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrlFieldProsingleiramenaMask) != 0
}

func (r *RegisterProcachectrlType) SetProsingleiramena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrlFieldProsingleiramenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrlFieldProsingleiramenaMask)
	}
}

const (
	RegisterProcachectrlFieldProdramsplitShift = 11
	RegisterProcachectrlFieldProdramsplitMask  = 0x800
)

func (r *RegisterProcachectrlType) GetProdramsplit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrlFieldProdramsplitMask) != 0
}

func (r *RegisterProcachectrlType) SetProdramsplit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrlFieldProdramsplitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrlFieldProdramsplitMask)
	}
}

const (
	RegisterProcachectrlFieldProahbspireqShift = 12
	RegisterProcachectrlFieldProahbspireqMask  = 0x1000
)

func (r *RegisterProcachectrlType) GetProahbspireq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrlFieldProahbspireqMask) != 0
}

const (
	RegisterProcachectrlFieldProslavereqShift = 13
	RegisterProcachectrlFieldProslavereqMask  = 0x2000
)

func (r *RegisterProcachectrlType) GetProslavereq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrlFieldProslavereqMask) != 0
}

const (
	RegisterProcachectrlFieldAhbspireqShift = 14
	RegisterProcachectrlFieldAhbspireqMask  = 0x4000
)

func (r *RegisterProcachectrlType) GetAhbspireq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrlFieldAhbspireqMask) != 0
}

const (
	RegisterProcachectrlFieldSlavereqShift = 15
	RegisterProcachectrlFieldSlavereqMask  = 0x8000
)

func (r *RegisterProcachectrlType) GetSlavereq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrlFieldSlavereqMask) != 0
}

const (
	RegisterProcachectrlFieldProdramhlShift = 16
	RegisterProcachectrlFieldProdramhlMask  = 0x10000
)

func (r *RegisterProcachectrlType) GetProdramhl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrlFieldProdramhlMask) != 0
}

func (r *RegisterProcachectrlType) SetProdramhl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrlFieldProdramhlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrlFieldProdramhlMask)
	}
}

type RegisterProcachectrl1Type uint32

func (r *RegisterProcachectrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcachectrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcachectrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcachectrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcachectrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcachectrl1FieldProcachemaskiram0Shift = 0
	RegisterProcachectrl1FieldProcachemaskiram0Mask  = 0x1
)

func (r *RegisterProcachectrl1Type) GetProcachemaskiram0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrl1FieldProcachemaskiram0Mask) != 0
}

func (r *RegisterProcachectrl1Type) SetProcachemaskiram0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrl1FieldProcachemaskiram0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrl1FieldProcachemaskiram0Mask)
	}
}

const (
	RegisterProcachectrl1FieldProcachemaskiram1Shift = 1
	RegisterProcachectrl1FieldProcachemaskiram1Mask  = 0x2
)

func (r *RegisterProcachectrl1Type) GetProcachemaskiram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrl1FieldProcachemaskiram1Mask) != 0
}

func (r *RegisterProcachectrl1Type) SetProcachemaskiram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrl1FieldProcachemaskiram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrl1FieldProcachemaskiram1Mask)
	}
}

const (
	RegisterProcachectrl1FieldProcachemaskirom0Shift = 2
	RegisterProcachectrl1FieldProcachemaskirom0Mask  = 0x4
)

func (r *RegisterProcachectrl1Type) GetProcachemaskirom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrl1FieldProcachemaskirom0Mask) != 0
}

func (r *RegisterProcachectrl1Type) SetProcachemaskirom0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrl1FieldProcachemaskirom0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrl1FieldProcachemaskirom0Mask)
	}
}

const (
	RegisterProcachectrl1FieldProcachemaskdram1Shift = 3
	RegisterProcachectrl1FieldProcachemaskdram1Mask  = 0x8
)

func (r *RegisterProcachectrl1Type) GetProcachemaskdram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrl1FieldProcachemaskdram1Mask) != 0
}

func (r *RegisterProcachectrl1Type) SetProcachemaskdram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrl1FieldProcachemaskdram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrl1FieldProcachemaskdram1Mask)
	}
}

const (
	RegisterProcachectrl1FieldProcachemaskdrom0Shift = 4
	RegisterProcachectrl1FieldProcachemaskdrom0Mask  = 0x10
)

func (r *RegisterProcachectrl1Type) GetProcachemaskdrom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrl1FieldProcachemaskdrom0Mask) != 0
}

func (r *RegisterProcachectrl1Type) SetProcachemaskdrom0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrl1FieldProcachemaskdrom0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrl1FieldProcachemaskdrom0Mask)
	}
}

const (
	RegisterProcachectrl1FieldProcachemaskopsdramShift = 5
	RegisterProcachectrl1FieldProcachemaskopsdramMask  = 0x20
)

func (r *RegisterProcachectrl1Type) GetProcachemaskopsdram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrl1FieldProcachemaskopsdramMask) != 0
}

func (r *RegisterProcachectrl1Type) SetProcachemaskopsdram(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrl1FieldProcachemaskopsdramMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrl1FieldProcachemaskopsdramMask)
	}
}

const (
	RegisterProcachectrl1FieldProcmmusrampagemodeShift = 6
	RegisterProcachectrl1FieldProcmmusrampagemodeMask  = 0x1c0
)

func (r *RegisterProcachectrl1Type) GetProcmmusrampagemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrl1FieldProcmmusrampagemodeMask) >> RegisterProcachectrl1FieldProcmmusrampagemodeShift)
}

func (r *RegisterProcachectrl1Type) SetProcmmusrampagemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrl1FieldProcmmusrampagemodeMask)|(uint32(value)<<RegisterProcachectrl1FieldProcmmusrampagemodeShift))
}

const (
	RegisterProcachectrl1FieldProcmmuflashpagemodeShift = 9
	RegisterProcachectrl1FieldProcmmuflashpagemodeMask  = 0x600
)

func (r *RegisterProcachectrl1Type) GetProcmmuflashpagemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrl1FieldProcmmuflashpagemodeMask) >> RegisterProcachectrl1FieldProcmmuflashpagemodeShift)
}

func (r *RegisterProcachectrl1Type) SetProcmmuflashpagemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrl1FieldProcmmuflashpagemodeMask)|(uint32(value)<<RegisterProcachectrl1FieldProcmmuflashpagemodeShift))
}

const (
	RegisterProcachectrl1FieldProcmmuforceonShift = 11
	RegisterProcachectrl1FieldProcmmuforceonMask  = 0x800
)

func (r *RegisterProcachectrl1Type) GetProcmmuforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrl1FieldProcmmuforceonMask) != 0
}

func (r *RegisterProcachectrl1Type) SetProcmmuforceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrl1FieldProcmmuforceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrl1FieldProcmmuforceonMask)
	}
}

const (
	RegisterProcachectrl1FieldProcmmupdShift = 12
	RegisterProcachectrl1FieldProcmmupdMask  = 0x1000
)

func (r *RegisterProcachectrl1Type) GetProcmmupd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrl1FieldProcmmupdMask) != 0
}

func (r *RegisterProcachectrl1Type) SetProcmmupd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrl1FieldProcmmupdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrl1FieldProcmmupdMask)
	}
}

const (
	RegisterProcachectrl1FieldProcachemmuiaclrShift = 13
	RegisterProcachectrl1FieldProcachemmuiaclrMask  = 0x2000
)

func (r *RegisterProcachectrl1Type) GetProcachemmuiaclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcachectrl1FieldProcachemmuiaclrMask) != 0
}

func (r *RegisterProcachectrl1Type) SetProcachemmuiaclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcachectrl1FieldProcachemmuiaclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcachectrl1FieldProcachemmuiaclrMask)
	}
}

type RegisterProcachelock0addrType uint32

func (r *RegisterProcachelock0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcachelock0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcachelock0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcachelock0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcachelock0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcachelock0addrFieldPreShift = 0
	RegisterProcachelock0addrFieldPreMask  = 0x3fff
)

func (r *RegisterProcachelock0addrType) GetPre() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProcachelock0addrFieldPreMask) >> RegisterProcachelock0addrFieldPreShift)
}

func (r *RegisterProcachelock0addrType) SetPre(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcachelock0addrFieldPreMask)|(uint32(value)<<RegisterProcachelock0addrFieldPreShift))
}

const (
	RegisterProcachelock0addrFieldMinShift = 14
	RegisterProcachelock0addrFieldMinMask  = 0x3c000
)

func (r *RegisterProcachelock0addrType) GetMin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcachelock0addrFieldMinMask) >> RegisterProcachelock0addrFieldMinShift)
}

func (r *RegisterProcachelock0addrType) SetMin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcachelock0addrFieldMinMask)|(uint32(value)<<RegisterProcachelock0addrFieldMinShift))
}

const (
	RegisterProcachelock0addrFieldMaxShift = 18
	RegisterProcachelock0addrFieldMaxMask  = 0x3c0000
)

func (r *RegisterProcachelock0addrType) GetMax() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcachelock0addrFieldMaxMask) >> RegisterProcachelock0addrFieldMaxShift)
}

func (r *RegisterProcachelock0addrType) SetMax(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcachelock0addrFieldMaxMask)|(uint32(value)<<RegisterProcachelock0addrFieldMaxShift))
}

type RegisterProcachelock1addrType uint32

func (r *RegisterProcachelock1addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcachelock1addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcachelock1addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcachelock1addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcachelock1addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcachelock1addrFieldPreShift = 0
	RegisterProcachelock1addrFieldPreMask  = 0x3fff
)

func (r *RegisterProcachelock1addrType) GetPre() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProcachelock1addrFieldPreMask) >> RegisterProcachelock1addrFieldPreShift)
}

func (r *RegisterProcachelock1addrType) SetPre(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcachelock1addrFieldPreMask)|(uint32(value)<<RegisterProcachelock1addrFieldPreShift))
}

const (
	RegisterProcachelock1addrFieldMinShift = 14
	RegisterProcachelock1addrFieldMinMask  = 0x3c000
)

func (r *RegisterProcachelock1addrType) GetMin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcachelock1addrFieldMinMask) >> RegisterProcachelock1addrFieldMinShift)
}

func (r *RegisterProcachelock1addrType) SetMin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcachelock1addrFieldMinMask)|(uint32(value)<<RegisterProcachelock1addrFieldMinShift))
}

const (
	RegisterProcachelock1addrFieldMaxShift = 18
	RegisterProcachelock1addrFieldMaxMask  = 0x3c0000
)

func (r *RegisterProcachelock1addrType) GetMax() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcachelock1addrFieldMaxMask) >> RegisterProcachelock1addrFieldMaxShift)
}

func (r *RegisterProcachelock1addrType) SetMax(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcachelock1addrFieldMaxMask)|(uint32(value)<<RegisterProcachelock1addrFieldMaxShift))
}

type RegisterProcachelock2addrType uint32

func (r *RegisterProcachelock2addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcachelock2addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcachelock2addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcachelock2addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcachelock2addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcachelock2addrFieldPreShift = 0
	RegisterProcachelock2addrFieldPreMask  = 0x3fff
)

func (r *RegisterProcachelock2addrType) GetPre() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProcachelock2addrFieldPreMask) >> RegisterProcachelock2addrFieldPreShift)
}

func (r *RegisterProcachelock2addrType) SetPre(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcachelock2addrFieldPreMask)|(uint32(value)<<RegisterProcachelock2addrFieldPreShift))
}

const (
	RegisterProcachelock2addrFieldMinShift = 14
	RegisterProcachelock2addrFieldMinMask  = 0x3c000
)

func (r *RegisterProcachelock2addrType) GetMin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcachelock2addrFieldMinMask) >> RegisterProcachelock2addrFieldMinShift)
}

func (r *RegisterProcachelock2addrType) SetMin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcachelock2addrFieldMinMask)|(uint32(value)<<RegisterProcachelock2addrFieldMinShift))
}

const (
	RegisterProcachelock2addrFieldMaxShift = 18
	RegisterProcachelock2addrFieldMaxMask  = 0x3c0000
)

func (r *RegisterProcachelock2addrType) GetMax() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcachelock2addrFieldMaxMask) >> RegisterProcachelock2addrFieldMaxShift)
}

func (r *RegisterProcachelock2addrType) SetMax(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcachelock2addrFieldMaxMask)|(uint32(value)<<RegisterProcachelock2addrFieldMaxShift))
}

type RegisterProcachelock3addrType uint32

func (r *RegisterProcachelock3addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcachelock3addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcachelock3addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcachelock3addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcachelock3addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcachelock3addrFieldPreShift = 0
	RegisterProcachelock3addrFieldPreMask  = 0x3fff
)

func (r *RegisterProcachelock3addrType) GetPre() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProcachelock3addrFieldPreMask) >> RegisterProcachelock3addrFieldPreShift)
}

func (r *RegisterProcachelock3addrType) SetPre(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcachelock3addrFieldPreMask)|(uint32(value)<<RegisterProcachelock3addrFieldPreShift))
}

const (
	RegisterProcachelock3addrFieldMinShift = 14
	RegisterProcachelock3addrFieldMinMask  = 0x3c000
)

func (r *RegisterProcachelock3addrType) GetMin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcachelock3addrFieldMinMask) >> RegisterProcachelock3addrFieldMinShift)
}

func (r *RegisterProcachelock3addrType) SetMin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcachelock3addrFieldMinMask)|(uint32(value)<<RegisterProcachelock3addrFieldMinShift))
}

const (
	RegisterProcachelock3addrFieldMaxShift = 18
	RegisterProcachelock3addrFieldMaxMask  = 0x3c0000
)

func (r *RegisterProcachelock3addrType) GetMax() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcachelock3addrFieldMaxMask) >> RegisterProcachelock3addrFieldMaxShift)
}

func (r *RegisterProcachelock3addrType) SetMax(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcachelock3addrFieldMaxMask)|(uint32(value)<<RegisterProcachelock3addrFieldMaxShift))
}

type RegisterAppcachectrlType uint32

func (r *RegisterAppcachectrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcachectrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcachectrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcachectrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcachectrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcachectrlFieldAppcachemodeShift = 2
	RegisterAppcachectrlFieldAppcachemodeMask  = 0x4
)

func (r *RegisterAppcachectrlType) GetAppcachemode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrlFieldAppcachemodeMask) != 0
}

func (r *RegisterAppcachectrlType) SetAppcachemode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrlFieldAppcachemodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrlFieldAppcachemodeMask)
	}
}

const (
	RegisterAppcachectrlFieldAppcacheenableShift = 3
	RegisterAppcachectrlFieldAppcacheenableMask  = 0x8
)

func (r *RegisterAppcachectrlType) GetAppcacheenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrlFieldAppcacheenableMask) != 0
}

func (r *RegisterAppcachectrlType) SetAppcacheenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrlFieldAppcacheenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrlFieldAppcacheenableMask)
	}
}

const (
	RegisterAppcachectrlFieldAppcacheflushenaShift = 4
	RegisterAppcachectrlFieldAppcacheflushenaMask  = 0x10
)

func (r *RegisterAppcachectrlType) GetAppcacheflushena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrlFieldAppcacheflushenaMask) != 0
}

func (r *RegisterAppcachectrlType) SetAppcacheflushena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrlFieldAppcacheflushenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrlFieldAppcacheflushenaMask)
	}
}

const (
	RegisterAppcachectrlFieldAppcacheflushdoneShift = 5
	RegisterAppcachectrlFieldAppcacheflushdoneMask  = 0x20
)

func (r *RegisterAppcachectrlType) GetAppcacheflushdone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrlFieldAppcacheflushdoneMask) != 0
}

const (
	RegisterAppcachectrlFieldAppcachelock0enShift = 6
	RegisterAppcachectrlFieldAppcachelock0enMask  = 0x40
)

func (r *RegisterAppcachectrlType) GetAppcachelock0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrlFieldAppcachelock0enMask) != 0
}

func (r *RegisterAppcachectrlType) SetAppcachelock0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrlFieldAppcachelock0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrlFieldAppcachelock0enMask)
	}
}

const (
	RegisterAppcachectrlFieldAppcachelock1enShift = 7
	RegisterAppcachectrlFieldAppcachelock1enMask  = 0x80
)

func (r *RegisterAppcachectrlType) GetAppcachelock1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrlFieldAppcachelock1enMask) != 0
}

func (r *RegisterAppcachectrlType) SetAppcachelock1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrlFieldAppcachelock1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrlFieldAppcachelock1enMask)
	}
}

const (
	RegisterAppcachectrlFieldAppcachelock2enShift = 8
	RegisterAppcachectrlFieldAppcachelock2enMask  = 0x100
)

func (r *RegisterAppcachectrlType) GetAppcachelock2en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrlFieldAppcachelock2enMask) != 0
}

func (r *RegisterAppcachectrlType) SetAppcachelock2en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrlFieldAppcachelock2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrlFieldAppcachelock2enMask)
	}
}

const (
	RegisterAppcachectrlFieldAppcachelock3enShift = 9
	RegisterAppcachectrlFieldAppcachelock3enMask  = 0x200
)

func (r *RegisterAppcachectrlType) GetAppcachelock3en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrlFieldAppcachelock3enMask) != 0
}

func (r *RegisterAppcachectrlType) SetAppcachelock3en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrlFieldAppcachelock3enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrlFieldAppcachelock3enMask)
	}
}

const (
	RegisterAppcachectrlFieldAppsingleiramenaShift = 10
	RegisterAppcachectrlFieldAppsingleiramenaMask  = 0x400
)

func (r *RegisterAppcachectrlType) GetAppsingleiramena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrlFieldAppsingleiramenaMask) != 0
}

func (r *RegisterAppcachectrlType) SetAppsingleiramena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrlFieldAppsingleiramenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrlFieldAppsingleiramenaMask)
	}
}

const (
	RegisterAppcachectrlFieldAppdramsplitShift = 11
	RegisterAppcachectrlFieldAppdramsplitMask  = 0x800
)

func (r *RegisterAppcachectrlType) GetAppdramsplit() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrlFieldAppdramsplitMask) != 0
}

func (r *RegisterAppcachectrlType) SetAppdramsplit(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrlFieldAppdramsplitMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrlFieldAppdramsplitMask)
	}
}

const (
	RegisterAppcachectrlFieldAppahbspireqShift = 12
	RegisterAppcachectrlFieldAppahbspireqMask  = 0x1000
)

func (r *RegisterAppcachectrlType) GetAppahbspireq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrlFieldAppahbspireqMask) != 0
}

const (
	RegisterAppcachectrlFieldAppslavereqShift = 13
	RegisterAppcachectrlFieldAppslavereqMask  = 0x2000
)

func (r *RegisterAppcachectrlType) GetAppslavereq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrlFieldAppslavereqMask) != 0
}

const (
	RegisterAppcachectrlFieldAppdramhlShift = 14
	RegisterAppcachectrlFieldAppdramhlMask  = 0x4000
)

func (r *RegisterAppcachectrlType) GetAppdramhl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrlFieldAppdramhlMask) != 0
}

func (r *RegisterAppcachectrlType) SetAppdramhl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrlFieldAppdramhlMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrlFieldAppdramhlMask)
	}
}

type RegisterAppcachectrl1Type uint32

func (r *RegisterAppcachectrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcachectrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcachectrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcachectrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcachectrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcachectrl1FieldAppcachemaskiram0Shift = 0
	RegisterAppcachectrl1FieldAppcachemaskiram0Mask  = 0x1
)

func (r *RegisterAppcachectrl1Type) GetAppcachemaskiram0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrl1FieldAppcachemaskiram0Mask) != 0
}

func (r *RegisterAppcachectrl1Type) SetAppcachemaskiram0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrl1FieldAppcachemaskiram0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrl1FieldAppcachemaskiram0Mask)
	}
}

const (
	RegisterAppcachectrl1FieldAppcachemaskiram1Shift = 1
	RegisterAppcachectrl1FieldAppcachemaskiram1Mask  = 0x2
)

func (r *RegisterAppcachectrl1Type) GetAppcachemaskiram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrl1FieldAppcachemaskiram1Mask) != 0
}

func (r *RegisterAppcachectrl1Type) SetAppcachemaskiram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrl1FieldAppcachemaskiram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrl1FieldAppcachemaskiram1Mask)
	}
}

const (
	RegisterAppcachectrl1FieldAppcachemaskirom0Shift = 2
	RegisterAppcachectrl1FieldAppcachemaskirom0Mask  = 0x4
)

func (r *RegisterAppcachectrl1Type) GetAppcachemaskirom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrl1FieldAppcachemaskirom0Mask) != 0
}

func (r *RegisterAppcachectrl1Type) SetAppcachemaskirom0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrl1FieldAppcachemaskirom0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrl1FieldAppcachemaskirom0Mask)
	}
}

const (
	RegisterAppcachectrl1FieldAppcachemaskdram1Shift = 3
	RegisterAppcachectrl1FieldAppcachemaskdram1Mask  = 0x8
)

func (r *RegisterAppcachectrl1Type) GetAppcachemaskdram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrl1FieldAppcachemaskdram1Mask) != 0
}

func (r *RegisterAppcachectrl1Type) SetAppcachemaskdram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrl1FieldAppcachemaskdram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrl1FieldAppcachemaskdram1Mask)
	}
}

const (
	RegisterAppcachectrl1FieldAppcachemaskdrom0Shift = 4
	RegisterAppcachectrl1FieldAppcachemaskdrom0Mask  = 0x10
)

func (r *RegisterAppcachectrl1Type) GetAppcachemaskdrom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrl1FieldAppcachemaskdrom0Mask) != 0
}

func (r *RegisterAppcachectrl1Type) SetAppcachemaskdrom0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrl1FieldAppcachemaskdrom0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrl1FieldAppcachemaskdrom0Mask)
	}
}

const (
	RegisterAppcachectrl1FieldAppcachemaskopsdramShift = 5
	RegisterAppcachectrl1FieldAppcachemaskopsdramMask  = 0x20
)

func (r *RegisterAppcachectrl1Type) GetAppcachemaskopsdram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrl1FieldAppcachemaskopsdramMask) != 0
}

func (r *RegisterAppcachectrl1Type) SetAppcachemaskopsdram(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrl1FieldAppcachemaskopsdramMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrl1FieldAppcachemaskopsdramMask)
	}
}

const (
	RegisterAppcachectrl1FieldAppcmmusrampagemodeShift = 6
	RegisterAppcachectrl1FieldAppcmmusrampagemodeMask  = 0x1c0
)

func (r *RegisterAppcachectrl1Type) GetAppcmmusrampagemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrl1FieldAppcmmusrampagemodeMask) >> RegisterAppcachectrl1FieldAppcmmusrampagemodeShift)
}

func (r *RegisterAppcachectrl1Type) SetAppcmmusrampagemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrl1FieldAppcmmusrampagemodeMask)|(uint32(value)<<RegisterAppcachectrl1FieldAppcmmusrampagemodeShift))
}

const (
	RegisterAppcachectrl1FieldAppcmmuflashpagemodeShift = 9
	RegisterAppcachectrl1FieldAppcmmuflashpagemodeMask  = 0x600
)

func (r *RegisterAppcachectrl1Type) GetAppcmmuflashpagemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrl1FieldAppcmmuflashpagemodeMask) >> RegisterAppcachectrl1FieldAppcmmuflashpagemodeShift)
}

func (r *RegisterAppcachectrl1Type) SetAppcmmuflashpagemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrl1FieldAppcmmuflashpagemodeMask)|(uint32(value)<<RegisterAppcachectrl1FieldAppcmmuflashpagemodeShift))
}

const (
	RegisterAppcachectrl1FieldAppcmmuforceonShift = 11
	RegisterAppcachectrl1FieldAppcmmuforceonMask  = 0x800
)

func (r *RegisterAppcachectrl1Type) GetAppcmmuforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrl1FieldAppcmmuforceonMask) != 0
}

func (r *RegisterAppcachectrl1Type) SetAppcmmuforceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrl1FieldAppcmmuforceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrl1FieldAppcmmuforceonMask)
	}
}

const (
	RegisterAppcachectrl1FieldAppcmmupdShift = 12
	RegisterAppcachectrl1FieldAppcmmupdMask  = 0x1000
)

func (r *RegisterAppcachectrl1Type) GetAppcmmupd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrl1FieldAppcmmupdMask) != 0
}

func (r *RegisterAppcachectrl1Type) SetAppcmmupd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrl1FieldAppcmmupdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrl1FieldAppcmmupdMask)
	}
}

const (
	RegisterAppcachectrl1FieldAppcachemmuiaclrShift = 13
	RegisterAppcachectrl1FieldAppcachemmuiaclrMask  = 0x2000
)

func (r *RegisterAppcachectrl1Type) GetAppcachemmuiaclr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcachectrl1FieldAppcachemmuiaclrMask) != 0
}

func (r *RegisterAppcachectrl1Type) SetAppcachemmuiaclr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcachectrl1FieldAppcachemmuiaclrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcachectrl1FieldAppcachemmuiaclrMask)
	}
}

type RegisterAppcachelock0addrType uint32

func (r *RegisterAppcachelock0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcachelock0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcachelock0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcachelock0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcachelock0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcachelock0addrFieldPreShift = 0
	RegisterAppcachelock0addrFieldPreMask  = 0x3fff
)

func (r *RegisterAppcachelock0addrType) GetPre() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAppcachelock0addrFieldPreMask) >> RegisterAppcachelock0addrFieldPreShift)
}

func (r *RegisterAppcachelock0addrType) SetPre(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcachelock0addrFieldPreMask)|(uint32(value)<<RegisterAppcachelock0addrFieldPreShift))
}

const (
	RegisterAppcachelock0addrFieldMinShift = 14
	RegisterAppcachelock0addrFieldMinMask  = 0x3c000
)

func (r *RegisterAppcachelock0addrType) GetMin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcachelock0addrFieldMinMask) >> RegisterAppcachelock0addrFieldMinShift)
}

func (r *RegisterAppcachelock0addrType) SetMin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcachelock0addrFieldMinMask)|(uint32(value)<<RegisterAppcachelock0addrFieldMinShift))
}

const (
	RegisterAppcachelock0addrFieldMaxShift = 18
	RegisterAppcachelock0addrFieldMaxMask  = 0x3c0000
)

func (r *RegisterAppcachelock0addrType) GetMax() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcachelock0addrFieldMaxMask) >> RegisterAppcachelock0addrFieldMaxShift)
}

func (r *RegisterAppcachelock0addrType) SetMax(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcachelock0addrFieldMaxMask)|(uint32(value)<<RegisterAppcachelock0addrFieldMaxShift))
}

type RegisterAppcachelock1addrType uint32

func (r *RegisterAppcachelock1addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcachelock1addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcachelock1addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcachelock1addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcachelock1addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcachelock1addrFieldPreShift = 0
	RegisterAppcachelock1addrFieldPreMask  = 0x3fff
)

func (r *RegisterAppcachelock1addrType) GetPre() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAppcachelock1addrFieldPreMask) >> RegisterAppcachelock1addrFieldPreShift)
}

func (r *RegisterAppcachelock1addrType) SetPre(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcachelock1addrFieldPreMask)|(uint32(value)<<RegisterAppcachelock1addrFieldPreShift))
}

const (
	RegisterAppcachelock1addrFieldMinShift = 14
	RegisterAppcachelock1addrFieldMinMask  = 0x3c000
)

func (r *RegisterAppcachelock1addrType) GetMin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcachelock1addrFieldMinMask) >> RegisterAppcachelock1addrFieldMinShift)
}

func (r *RegisterAppcachelock1addrType) SetMin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcachelock1addrFieldMinMask)|(uint32(value)<<RegisterAppcachelock1addrFieldMinShift))
}

const (
	RegisterAppcachelock1addrFieldMaxShift = 18
	RegisterAppcachelock1addrFieldMaxMask  = 0x3c0000
)

func (r *RegisterAppcachelock1addrType) GetMax() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcachelock1addrFieldMaxMask) >> RegisterAppcachelock1addrFieldMaxShift)
}

func (r *RegisterAppcachelock1addrType) SetMax(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcachelock1addrFieldMaxMask)|(uint32(value)<<RegisterAppcachelock1addrFieldMaxShift))
}

type RegisterAppcachelock2addrType uint32

func (r *RegisterAppcachelock2addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcachelock2addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcachelock2addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcachelock2addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcachelock2addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcachelock2addrFieldPreShift = 0
	RegisterAppcachelock2addrFieldPreMask  = 0x3fff
)

func (r *RegisterAppcachelock2addrType) GetPre() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAppcachelock2addrFieldPreMask) >> RegisterAppcachelock2addrFieldPreShift)
}

func (r *RegisterAppcachelock2addrType) SetPre(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcachelock2addrFieldPreMask)|(uint32(value)<<RegisterAppcachelock2addrFieldPreShift))
}

const (
	RegisterAppcachelock2addrFieldMinShift = 14
	RegisterAppcachelock2addrFieldMinMask  = 0x3c000
)

func (r *RegisterAppcachelock2addrType) GetMin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcachelock2addrFieldMinMask) >> RegisterAppcachelock2addrFieldMinShift)
}

func (r *RegisterAppcachelock2addrType) SetMin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcachelock2addrFieldMinMask)|(uint32(value)<<RegisterAppcachelock2addrFieldMinShift))
}

const (
	RegisterAppcachelock2addrFieldMaxShift = 18
	RegisterAppcachelock2addrFieldMaxMask  = 0x3c0000
)

func (r *RegisterAppcachelock2addrType) GetMax() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcachelock2addrFieldMaxMask) >> RegisterAppcachelock2addrFieldMaxShift)
}

func (r *RegisterAppcachelock2addrType) SetMax(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcachelock2addrFieldMaxMask)|(uint32(value)<<RegisterAppcachelock2addrFieldMaxShift))
}

type RegisterAppcachelock3addrType uint32

func (r *RegisterAppcachelock3addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcachelock3addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcachelock3addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcachelock3addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcachelock3addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcachelock3addrFieldPreShift = 0
	RegisterAppcachelock3addrFieldPreMask  = 0x3fff
)

func (r *RegisterAppcachelock3addrType) GetPre() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAppcachelock3addrFieldPreMask) >> RegisterAppcachelock3addrFieldPreShift)
}

func (r *RegisterAppcachelock3addrType) SetPre(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcachelock3addrFieldPreMask)|(uint32(value)<<RegisterAppcachelock3addrFieldPreShift))
}

const (
	RegisterAppcachelock3addrFieldMinShift = 14
	RegisterAppcachelock3addrFieldMinMask  = 0x3c000
)

func (r *RegisterAppcachelock3addrType) GetMin() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcachelock3addrFieldMinMask) >> RegisterAppcachelock3addrFieldMinShift)
}

func (r *RegisterAppcachelock3addrType) SetMin(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcachelock3addrFieldMinMask)|(uint32(value)<<RegisterAppcachelock3addrFieldMinShift))
}

const (
	RegisterAppcachelock3addrFieldMaxShift = 18
	RegisterAppcachelock3addrFieldMaxMask  = 0x3c0000
)

func (r *RegisterAppcachelock3addrType) GetMax() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcachelock3addrFieldMaxMask) >> RegisterAppcachelock3addrFieldMaxShift)
}

func (r *RegisterAppcachelock3addrType) SetMax(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcachelock3addrFieldMaxMask)|(uint32(value)<<RegisterAppcachelock3addrFieldMaxShift))
}

type RegisterTracememmuxmodeType uint32

func (r *RegisterTracememmuxmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTracememmuxmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTracememmuxmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTracememmuxmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTracememmuxmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTracememmuxmodeFieldTracememmuxmodeShift = 0
	RegisterTracememmuxmodeFieldTracememmuxmodeMask  = 0x3
)

func (r *RegisterTracememmuxmodeType) GetTracememmuxmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTracememmuxmodeFieldTracememmuxmodeMask) >> RegisterTracememmuxmodeFieldTracememmuxmodeShift)
}

func (r *RegisterTracememmuxmodeType) SetTracememmuxmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTracememmuxmodeFieldTracememmuxmodeMask)|(uint32(value)<<RegisterTracememmuxmodeFieldTracememmuxmodeShift))
}

type RegisterProtracememenaType uint32

func (r *RegisterProtracememenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtracememenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtracememenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtracememenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtracememenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtracememenaFieldProtracememenaShift = 0
	RegisterProtracememenaFieldProtracememenaMask  = 0x1
)

func (r *RegisterProtracememenaType) GetProtracememena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProtracememenaFieldProtracememenaMask) != 0
}

func (r *RegisterProtracememenaType) SetProtracememena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProtracememenaFieldProtracememenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProtracememenaFieldProtracememenaMask)
	}
}

type RegisterApptracememenaType uint32

func (r *RegisterApptracememenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptracememenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptracememenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptracememenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptracememenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptracememenaFieldApptracememenaShift = 0
	RegisterApptracememenaFieldApptracememenaMask  = 0x1
)

func (r *RegisterApptracememenaType) GetApptracememena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterApptracememenaFieldApptracememenaMask) != 0
}

func (r *RegisterApptracememenaType) SetApptracememena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterApptracememenaFieldApptracememenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterApptracememenaFieldApptracememenaMask)
	}
}

type RegisterCachemuxmodeType uint32

func (r *RegisterCachemuxmodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCachemuxmodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCachemuxmodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCachemuxmodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCachemuxmodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCachemuxmodeFieldCachemuxmodeShift = 0
	RegisterCachemuxmodeFieldCachemuxmodeMask  = 0x3
)

func (r *RegisterCachemuxmodeType) GetCachemuxmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCachemuxmodeFieldCachemuxmodeMask) >> RegisterCachemuxmodeFieldCachemuxmodeShift)
}

func (r *RegisterCachemuxmodeType) SetCachemuxmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCachemuxmodeFieldCachemuxmodeMask)|(uint32(value)<<RegisterCachemuxmodeFieldCachemuxmodeShift))
}

type RegisterImmupagemodeType uint32

func (r *RegisterImmupagemodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImmupagemodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImmupagemodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImmupagemodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImmupagemodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImmupagemodeFieldInternalsramimmuenaShift = 0
	RegisterImmupagemodeFieldInternalsramimmuenaMask  = 0x1
)

func (r *RegisterImmupagemodeType) GetInternalsramimmuena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterImmupagemodeFieldInternalsramimmuenaMask) != 0
}

func (r *RegisterImmupagemodeType) SetInternalsramimmuena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterImmupagemodeFieldInternalsramimmuenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterImmupagemodeFieldInternalsramimmuenaMask)
	}
}

const (
	RegisterImmupagemodeFieldImmupagemodeShift = 1
	RegisterImmupagemodeFieldImmupagemodeMask  = 0x6
)

func (r *RegisterImmupagemodeType) GetImmupagemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImmupagemodeFieldImmupagemodeMask) >> RegisterImmupagemodeFieldImmupagemodeShift)
}

func (r *RegisterImmupagemodeType) SetImmupagemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImmupagemodeFieldImmupagemodeMask)|(uint32(value)<<RegisterImmupagemodeFieldImmupagemodeShift))
}

type RegisterDmmupagemodeType uint32

func (r *RegisterDmmupagemodeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmmupagemodeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmmupagemodeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmmupagemodeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmmupagemodeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmmupagemodeFieldInternalsramdmmuenaShift = 0
	RegisterDmmupagemodeFieldInternalsramdmmuenaMask  = 0x1
)

func (r *RegisterDmmupagemodeType) GetInternalsramdmmuena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmmupagemodeFieldInternalsramdmmuenaMask) != 0
}

func (r *RegisterDmmupagemodeType) SetInternalsramdmmuena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmmupagemodeFieldInternalsramdmmuenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmmupagemodeFieldInternalsramdmmuenaMask)
	}
}

const (
	RegisterDmmupagemodeFieldDmmupagemodeShift = 1
	RegisterDmmupagemodeFieldDmmupagemodeMask  = 0x6
)

func (r *RegisterDmmupagemodeType) GetDmmupagemode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmmupagemodeFieldDmmupagemodeMask) >> RegisterDmmupagemodeFieldDmmupagemodeShift)
}

func (r *RegisterDmmupagemodeType) SetDmmupagemode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmmupagemodeFieldDmmupagemodeMask)|(uint32(value)<<RegisterDmmupagemodeFieldDmmupagemodeShift))
}

type RegisterRommpuenaType uint32

func (r *RegisterRommpuenaType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRommpuenaType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRommpuenaType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRommpuenaType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRommpuenaType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRommpuenaFieldSharerommpuenaShift = 0
	RegisterRommpuenaFieldSharerommpuenaMask  = 0x1
)

func (r *RegisterRommpuenaType) GetSharerommpuena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRommpuenaFieldSharerommpuenaMask) != 0
}

func (r *RegisterRommpuenaType) SetSharerommpuena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRommpuenaFieldSharerommpuenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRommpuenaFieldSharerommpuenaMask)
	}
}

const (
	RegisterRommpuenaFieldProrommpuenaShift = 1
	RegisterRommpuenaFieldProrommpuenaMask  = 0x2
)

func (r *RegisterRommpuenaType) GetProrommpuena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRommpuenaFieldProrommpuenaMask) != 0
}

func (r *RegisterRommpuenaType) SetProrommpuena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRommpuenaFieldProrommpuenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRommpuenaFieldProrommpuenaMask)
	}
}

const (
	RegisterRommpuenaFieldApprommpuenaShift = 2
	RegisterRommpuenaFieldApprommpuenaMask  = 0x4
)

func (r *RegisterRommpuenaType) GetApprommpuena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRommpuenaFieldApprommpuenaMask) != 0
}

func (r *RegisterRommpuenaType) SetApprommpuena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRommpuenaFieldApprommpuenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRommpuenaFieldApprommpuenaMask)
	}
}

type RegisterMempdmaskType uint32

func (r *RegisterMempdmaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMempdmaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMempdmaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMempdmaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMempdmaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMempdmaskFieldLslpmempdmaskShift = 0
	RegisterMempdmaskFieldLslpmempdmaskMask  = 0x1
)

func (r *RegisterMempdmaskType) GetLslpmempdmask() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMempdmaskFieldLslpmempdmaskMask) != 0
}

func (r *RegisterMempdmaskType) SetLslpmempdmask(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMempdmaskFieldLslpmempdmaskMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMempdmaskFieldLslpmempdmaskMask)
	}
}

type RegisterRompdctrlType uint32

func (r *RegisterRompdctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRompdctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRompdctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRompdctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRompdctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRompdctrlFieldProrompdShift = 0
	RegisterRompdctrlFieldProrompdMask  = 0x1
)

func (r *RegisterRompdctrlType) GetProrompd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRompdctrlFieldProrompdMask) != 0
}

func (r *RegisterRompdctrlType) SetProrompd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRompdctrlFieldProrompdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRompdctrlFieldProrompdMask)
	}
}

const (
	RegisterRompdctrlFieldApprompdShift = 1
	RegisterRompdctrlFieldApprompdMask  = 0x2
)

func (r *RegisterRompdctrlType) GetApprompd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRompdctrlFieldApprompdMask) != 0
}

func (r *RegisterRompdctrlType) SetApprompd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRompdctrlFieldApprompdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRompdctrlFieldApprompdMask)
	}
}

const (
	RegisterRompdctrlFieldSharerompdShift = 2
	RegisterRompdctrlFieldSharerompdMask  = 0xfc
)

func (r *RegisterRompdctrlType) GetSharerompd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRompdctrlFieldSharerompdMask) >> RegisterRompdctrlFieldSharerompdShift)
}

func (r *RegisterRompdctrlType) SetSharerompd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRompdctrlFieldSharerompdMask)|(uint32(value)<<RegisterRompdctrlFieldSharerompdShift))
}

type RegisterRomfoctrlType uint32

func (r *RegisterRomfoctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRomfoctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRomfoctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRomfoctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRomfoctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRomfoctrlFieldProromfoShift = 0
	RegisterRomfoctrlFieldProromfoMask  = 0x1
)

func (r *RegisterRomfoctrlType) GetProromfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRomfoctrlFieldProromfoMask) != 0
}

func (r *RegisterRomfoctrlType) SetProromfo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRomfoctrlFieldProromfoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRomfoctrlFieldProromfoMask)
	}
}

const (
	RegisterRomfoctrlFieldAppromfoShift = 1
	RegisterRomfoctrlFieldAppromfoMask  = 0x2
)

func (r *RegisterRomfoctrlType) GetAppromfo() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRomfoctrlFieldAppromfoMask) != 0
}

func (r *RegisterRomfoctrlType) SetAppromfo(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRomfoctrlFieldAppromfoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRomfoctrlFieldAppromfoMask)
	}
}

const (
	RegisterRomfoctrlFieldShareromfoShift = 2
	RegisterRomfoctrlFieldShareromfoMask  = 0xfc
)

func (r *RegisterRomfoctrlType) GetShareromfo() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRomfoctrlFieldShareromfoMask) >> RegisterRomfoctrlFieldShareromfoShift)
}

func (r *RegisterRomfoctrlType) SetShareromfo(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRomfoctrlFieldShareromfoMask)|(uint32(value)<<RegisterRomfoctrlFieldShareromfoShift))
}

type RegisterSrampdctrl0Type uint32

func (r *RegisterSrampdctrl0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrampdctrl0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrampdctrl0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrampdctrl0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrampdctrl0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrampdctrl0FieldSrampd0Shift = 0
	RegisterSrampdctrl0FieldSrampd0Mask  = 0xffffffff
)

func (r *RegisterSrampdctrl0Type) GetSrampd0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSrampdctrl0FieldSrampd0Mask) >> RegisterSrampdctrl0FieldSrampd0Shift)
}

func (r *RegisterSrampdctrl0Type) SetSrampd0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSrampdctrl0FieldSrampd0Mask)|(uint32(value)<<RegisterSrampdctrl0FieldSrampd0Shift))
}

type RegisterSrampdctrl1Type uint32

func (r *RegisterSrampdctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSrampdctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSrampdctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSrampdctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSrampdctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSrampdctrl1FieldSrampd1Shift = 0
	RegisterSrampdctrl1FieldSrampd1Mask  = 0x1
)

func (r *RegisterSrampdctrl1Type) GetSrampd1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSrampdctrl1FieldSrampd1Mask) != 0
}

func (r *RegisterSrampdctrl1Type) SetSrampd1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSrampdctrl1FieldSrampd1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSrampdctrl1FieldSrampd1Mask)
	}
}

type RegisterSramfoctrl0Type uint32

func (r *RegisterSramfoctrl0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramfoctrl0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramfoctrl0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramfoctrl0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramfoctrl0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramfoctrl0FieldSramfo0Shift = 0
	RegisterSramfoctrl0FieldSramfo0Mask  = 0xffffffff
)

func (r *RegisterSramfoctrl0Type) GetSramfo0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSramfoctrl0FieldSramfo0Mask) >> RegisterSramfoctrl0FieldSramfo0Shift)
}

func (r *RegisterSramfoctrl0Type) SetSramfo0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramfoctrl0FieldSramfo0Mask)|(uint32(value)<<RegisterSramfoctrl0FieldSramfo0Shift))
}

type RegisterSramfoctrl1Type uint32

func (r *RegisterSramfoctrl1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramfoctrl1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramfoctrl1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramfoctrl1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramfoctrl1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramfoctrl1FieldSramfo1Shift = 0
	RegisterSramfoctrl1FieldSramfo1Mask  = 0x1
)

func (r *RegisterSramfoctrl1Type) GetSramfo1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramfoctrl1FieldSramfo1Mask) != 0
}

func (r *RegisterSramfoctrl1Type) SetSramfo1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramfoctrl1FieldSramfo1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramfoctrl1FieldSramfo1Mask)
	}
}

type RegisterIramdramahbselType uint32

func (r *RegisterIramdramahbselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIramdramahbselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIramdramahbselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIramdramahbselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIramdramahbselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIramdramahbselFieldMaskproiramShift = 0
	RegisterIramdramahbselFieldMaskproiramMask  = 0x1
)

func (r *RegisterIramdramahbselType) GetMaskproiram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIramdramahbselFieldMaskproiramMask) != 0
}

func (r *RegisterIramdramahbselType) SetMaskproiram(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIramdramahbselFieldMaskproiramMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIramdramahbselFieldMaskproiramMask)
	}
}

const (
	RegisterIramdramahbselFieldMaskappiramShift = 1
	RegisterIramdramahbselFieldMaskappiramMask  = 0x2
)

func (r *RegisterIramdramahbselType) GetMaskappiram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIramdramahbselFieldMaskappiramMask) != 0
}

func (r *RegisterIramdramahbselType) SetMaskappiram(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIramdramahbselFieldMaskappiramMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIramdramahbselFieldMaskappiramMask)
	}
}

const (
	RegisterIramdramahbselFieldMaskprodramShift = 2
	RegisterIramdramahbselFieldMaskprodramMask  = 0x4
)

func (r *RegisterIramdramahbselType) GetMaskprodram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIramdramahbselFieldMaskprodramMask) != 0
}

func (r *RegisterIramdramahbselType) SetMaskprodram(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIramdramahbselFieldMaskprodramMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIramdramahbselFieldMaskprodramMask)
	}
}

const (
	RegisterIramdramahbselFieldMaskappdramShift = 3
	RegisterIramdramahbselFieldMaskappdramMask  = 0x8
)

func (r *RegisterIramdramahbselType) GetMaskappdram() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIramdramahbselFieldMaskappdramMask) != 0
}

func (r *RegisterIramdramahbselType) SetMaskappdram(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIramdramahbselFieldMaskappdramMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIramdramahbselFieldMaskappdramMask)
	}
}

const (
	RegisterIramdramahbselFieldMaskahbShift = 4
	RegisterIramdramahbselFieldMaskahbMask  = 0x10
)

func (r *RegisterIramdramahbselType) GetMaskahb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIramdramahbselFieldMaskahbMask) != 0
}

func (r *RegisterIramdramahbselType) SetMaskahb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIramdramahbselFieldMaskahbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIramdramahbselFieldMaskahbMask)
	}
}

const (
	RegisterIramdramahbselFieldMacdumpmodeShift = 5
	RegisterIramdramahbselFieldMacdumpmodeMask  = 0x60
)

func (r *RegisterIramdramahbselType) GetMacdumpmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIramdramahbselFieldMacdumpmodeMask) >> RegisterIramdramahbselFieldMacdumpmodeShift)
}

func (r *RegisterIramdramahbselType) SetMacdumpmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIramdramahbselFieldMacdumpmodeMask)|(uint32(value)<<RegisterIramdramahbselFieldMacdumpmodeShift))
}

type RegisterTagfoctrlType uint32

func (r *RegisterTagfoctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTagfoctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTagfoctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTagfoctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTagfoctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTagfoctrlFieldProcachetagforceonShift = 0
	RegisterTagfoctrlFieldProcachetagforceonMask  = 0x1
)

func (r *RegisterTagfoctrlType) GetProcachetagforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTagfoctrlFieldProcachetagforceonMask) != 0
}

func (r *RegisterTagfoctrlType) SetProcachetagforceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTagfoctrlFieldProcachetagforceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTagfoctrlFieldProcachetagforceonMask)
	}
}

const (
	RegisterTagfoctrlFieldProcachetagpdShift = 1
	RegisterTagfoctrlFieldProcachetagpdMask  = 0x2
)

func (r *RegisterTagfoctrlType) GetProcachetagpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTagfoctrlFieldProcachetagpdMask) != 0
}

func (r *RegisterTagfoctrlType) SetProcachetagpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTagfoctrlFieldProcachetagpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTagfoctrlFieldProcachetagpdMask)
	}
}

const (
	RegisterTagfoctrlFieldAppcachetagforceonShift = 8
	RegisterTagfoctrlFieldAppcachetagforceonMask  = 0x100
)

func (r *RegisterTagfoctrlType) GetAppcachetagforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTagfoctrlFieldAppcachetagforceonMask) != 0
}

func (r *RegisterTagfoctrlType) SetAppcachetagforceon(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTagfoctrlFieldAppcachetagforceonMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTagfoctrlFieldAppcachetagforceonMask)
	}
}

const (
	RegisterTagfoctrlFieldAppcachetagpdShift = 9
	RegisterTagfoctrlFieldAppcachetagpdMask  = 0x200
)

func (r *RegisterTagfoctrlType) GetAppcachetagpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTagfoctrlFieldAppcachetagpdMask) != 0
}

func (r *RegisterTagfoctrlType) SetAppcachetagpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTagfoctrlFieldAppcachetagpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTagfoctrlFieldAppcachetagpdMask)
	}
}

type RegisterAhblitemaskType uint32

func (r *RegisterAhblitemaskType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemaskType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemaskType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemaskType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemaskType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemaskFieldProShift = 0
	RegisterAhblitemaskFieldProMask  = 0x1
)

func (r *RegisterAhblitemaskType) GetPro() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemaskFieldProMask) != 0
}

func (r *RegisterAhblitemaskType) SetPro(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhblitemaskFieldProMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemaskFieldProMask)
	}
}

const (
	RegisterAhblitemaskFieldAppShift = 4
	RegisterAhblitemaskFieldAppMask  = 0x10
)

func (r *RegisterAhblitemaskType) GetApp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemaskFieldAppMask) != 0
}

func (r *RegisterAhblitemaskType) SetApp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhblitemaskFieldAppMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemaskFieldAppMask)
	}
}

const (
	RegisterAhblitemaskFieldSdioShift = 8
	RegisterAhblitemaskFieldSdioMask  = 0x100
)

func (r *RegisterAhblitemaskType) GetSdio() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemaskFieldSdioMask) != 0
}

func (r *RegisterAhblitemaskType) SetSdio(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhblitemaskFieldSdioMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemaskFieldSdioMask)
	}
}

const (
	RegisterAhblitemaskFieldProdportShift = 9
	RegisterAhblitemaskFieldProdportMask  = 0x200
)

func (r *RegisterAhblitemaskType) GetProdport() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemaskFieldProdportMask) != 0
}

func (r *RegisterAhblitemaskType) SetProdport(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhblitemaskFieldProdportMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemaskFieldProdportMask)
	}
}

const (
	RegisterAhblitemaskFieldAppdportShift = 10
	RegisterAhblitemaskFieldAppdportMask  = 0x400
)

func (r *RegisterAhblitemaskType) GetAppdport() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemaskFieldAppdportMask) != 0
}

func (r *RegisterAhblitemaskType) SetAppdport(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAhblitemaskFieldAppdportMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemaskFieldAppdportMask)
	}
}

const (
	RegisterAhblitemaskFieldAhblitesdhostpidShift = 11
	RegisterAhblitemaskFieldAhblitesdhostpidMask  = 0x3800
)

func (r *RegisterAhblitemaskType) GetAhblitesdhostpid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemaskFieldAhblitesdhostpidMask) >> RegisterAhblitemaskFieldAhblitesdhostpidShift)
}

func (r *RegisterAhblitemaskType) SetAhblitesdhostpid(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemaskFieldAhblitesdhostpidMask)|(uint32(value)<<RegisterAhblitemaskFieldAhblitesdhostpidShift))
}

type RegisterAhbmputable0Type uint32

func (r *RegisterAhbmputable0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhbmputable0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhbmputable0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhbmputable0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhbmputable0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhbmputable0FieldAhbaccessgrant0Shift = 0
	RegisterAhbmputable0FieldAhbaccessgrant0Mask  = 0xffffffff
)

func (r *RegisterAhbmputable0Type) GetAhbaccessgrant0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAhbmputable0FieldAhbaccessgrant0Mask) >> RegisterAhbmputable0FieldAhbaccessgrant0Shift)
}

func (r *RegisterAhbmputable0Type) SetAhbaccessgrant0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhbmputable0FieldAhbaccessgrant0Mask)|(uint32(value)<<RegisterAhbmputable0FieldAhbaccessgrant0Shift))
}

type RegisterAhbmputable1Type uint32

func (r *RegisterAhbmputable1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhbmputable1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhbmputable1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhbmputable1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhbmputable1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhbmputable1FieldAhbaccessgrant1Shift = 0
	RegisterAhbmputable1FieldAhbaccessgrant1Mask  = 0x1ff
)

func (r *RegisterAhbmputable1Type) GetAhbaccessgrant1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAhbmputable1FieldAhbaccessgrant1Mask) >> RegisterAhbmputable1FieldAhbaccessgrant1Shift)
}

func (r *RegisterAhbmputable1Type) SetAhbaccessgrant1(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhbmputable1FieldAhbaccessgrant1Mask)|(uint32(value)<<RegisterAhbmputable1FieldAhbaccessgrant1Shift))
}

type RegisterHostinfselType uint32

func (r *RegisterHostinfselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterHostinfselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterHostinfselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterHostinfselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterHostinfselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterHostinfselFieldPeriioswapShift = 0
	RegisterHostinfselFieldPeriioswapMask  = 0xff
)

func (r *RegisterHostinfselType) GetPeriioswap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostinfselFieldPeriioswapMask) >> RegisterHostinfselFieldPeriioswapShift)
}

func (r *RegisterHostinfselType) SetPeriioswap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostinfselFieldPeriioswapMask)|(uint32(value)<<RegisterHostinfselFieldPeriioswapShift))
}

const (
	RegisterHostinfselFieldLinkdeviceselShift = 8
	RegisterHostinfselFieldLinkdeviceselMask  = 0xff00
)

func (r *RegisterHostinfselType) GetLinkdevicesel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterHostinfselFieldLinkdeviceselMask) >> RegisterHostinfselFieldLinkdeviceselShift)
}

func (r *RegisterHostinfselType) SetLinkdevicesel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterHostinfselFieldLinkdeviceselMask)|(uint32(value)<<RegisterHostinfselFieldLinkdeviceselShift))
}

type RegisterPeripclkenType uint32

func (r *RegisterPeripclkenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeripclkenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeripclkenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeripclkenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeripclkenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeripclkenFieldTimersclkenShift = 0
	RegisterPeripclkenFieldTimersclkenMask  = 0x1
)

func (r *RegisterPeripclkenType) GetTimersclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldTimersclkenMask) != 0
}

func (r *RegisterPeripclkenType) SetTimersclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldTimersclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldTimersclkenMask)
	}
}

const (
	RegisterPeripclkenFieldSpi01clkenShift = 1
	RegisterPeripclkenFieldSpi01clkenMask  = 0x2
)

func (r *RegisterPeripclkenType) GetSpi01clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldSpi01clkenMask) != 0
}

func (r *RegisterPeripclkenType) SetSpi01clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldSpi01clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldSpi01clkenMask)
	}
}

const (
	RegisterPeripclkenFieldUartclkenShift = 2
	RegisterPeripclkenFieldUartclkenMask  = 0x4
)

func (r *RegisterPeripclkenType) GetUartclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldUartclkenMask) != 0
}

func (r *RegisterPeripclkenType) SetUartclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldUartclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldUartclkenMask)
	}
}

const (
	RegisterPeripclkenFieldWdgclkenShift = 3
	RegisterPeripclkenFieldWdgclkenMask  = 0x8
)

func (r *RegisterPeripclkenType) GetWdgclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldWdgclkenMask) != 0
}

func (r *RegisterPeripclkenType) SetWdgclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldWdgclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldWdgclkenMask)
	}
}

const (
	RegisterPeripclkenFieldI2s0clkenShift = 4
	RegisterPeripclkenFieldI2s0clkenMask  = 0x10
)

func (r *RegisterPeripclkenType) GetI2s0clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldI2s0clkenMask) != 0
}

func (r *RegisterPeripclkenType) SetI2s0clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldI2s0clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldI2s0clkenMask)
	}
}

const (
	RegisterPeripclkenFieldUart1clkenShift = 5
	RegisterPeripclkenFieldUart1clkenMask  = 0x20
)

func (r *RegisterPeripclkenType) GetUart1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldUart1clkenMask) != 0
}

func (r *RegisterPeripclkenType) SetUart1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldUart1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldUart1clkenMask)
	}
}

const (
	RegisterPeripclkenFieldSpi2clkenShift = 6
	RegisterPeripclkenFieldSpi2clkenMask  = 0x40
)

func (r *RegisterPeripclkenType) GetSpi2clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldSpi2clkenMask) != 0
}

func (r *RegisterPeripclkenType) SetSpi2clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldSpi2clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldSpi2clkenMask)
	}
}

const (
	RegisterPeripclkenFieldI2c0ext0clkenShift = 7
	RegisterPeripclkenFieldI2c0ext0clkenMask  = 0x80
)

func (r *RegisterPeripclkenType) GetI2c0ext0clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldI2c0ext0clkenMask) != 0
}

func (r *RegisterPeripclkenType) SetI2c0ext0clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldI2c0ext0clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldI2c0ext0clkenMask)
	}
}

const (
	RegisterPeripclkenFieldUhci0clkenShift = 8
	RegisterPeripclkenFieldUhci0clkenMask  = 0x100
)

func (r *RegisterPeripclkenType) GetUhci0clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldUhci0clkenMask) != 0
}

func (r *RegisterPeripclkenType) SetUhci0clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldUhci0clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldUhci0clkenMask)
	}
}

const (
	RegisterPeripclkenFieldRmtclkenShift = 9
	RegisterPeripclkenFieldRmtclkenMask  = 0x200
)

func (r *RegisterPeripclkenType) GetRmtclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldRmtclkenMask) != 0
}

func (r *RegisterPeripclkenType) SetRmtclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldRmtclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldRmtclkenMask)
	}
}

const (
	RegisterPeripclkenFieldPcntclkenShift = 10
	RegisterPeripclkenFieldPcntclkenMask  = 0x400
)

func (r *RegisterPeripclkenType) GetPcntclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldPcntclkenMask) != 0
}

func (r *RegisterPeripclkenType) SetPcntclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldPcntclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldPcntclkenMask)
	}
}

const (
	RegisterPeripclkenFieldLedcclkenShift = 11
	RegisterPeripclkenFieldLedcclkenMask  = 0x800
)

func (r *RegisterPeripclkenType) GetLedcclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldLedcclkenMask) != 0
}

func (r *RegisterPeripclkenType) SetLedcclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldLedcclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldLedcclkenMask)
	}
}

const (
	RegisterPeripclkenFieldUhci1clkenShift = 12
	RegisterPeripclkenFieldUhci1clkenMask  = 0x1000
)

func (r *RegisterPeripclkenType) GetUhci1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldUhci1clkenMask) != 0
}

func (r *RegisterPeripclkenType) SetUhci1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldUhci1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldUhci1clkenMask)
	}
}

const (
	RegisterPeripclkenFieldTimergroupclkenShift = 13
	RegisterPeripclkenFieldTimergroupclkenMask  = 0x2000
)

func (r *RegisterPeripclkenType) GetTimergroupclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldTimergroupclkenMask) != 0
}

func (r *RegisterPeripclkenType) SetTimergroupclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldTimergroupclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldTimergroupclkenMask)
	}
}

const (
	RegisterPeripclkenFieldEfuseclkenShift = 14
	RegisterPeripclkenFieldEfuseclkenMask  = 0x4000
)

func (r *RegisterPeripclkenType) GetEfuseclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldEfuseclkenMask) != 0
}

func (r *RegisterPeripclkenType) SetEfuseclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldEfuseclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldEfuseclkenMask)
	}
}

const (
	RegisterPeripclkenFieldTimergroup1clkenShift = 15
	RegisterPeripclkenFieldTimergroup1clkenMask  = 0x8000
)

func (r *RegisterPeripclkenType) GetTimergroup1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldTimergroup1clkenMask) != 0
}

func (r *RegisterPeripclkenType) SetTimergroup1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldTimergroup1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldTimergroup1clkenMask)
	}
}

const (
	RegisterPeripclkenFieldSpi3clkenShift = 16
	RegisterPeripclkenFieldSpi3clkenMask  = 0x10000
)

func (r *RegisterPeripclkenType) GetSpi3clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldSpi3clkenMask) != 0
}

func (r *RegisterPeripclkenType) SetSpi3clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldSpi3clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldSpi3clkenMask)
	}
}

const (
	RegisterPeripclkenFieldPwm0clkenShift = 17
	RegisterPeripclkenFieldPwm0clkenMask  = 0x20000
)

func (r *RegisterPeripclkenType) GetPwm0clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldPwm0clkenMask) != 0
}

func (r *RegisterPeripclkenType) SetPwm0clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldPwm0clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldPwm0clkenMask)
	}
}

const (
	RegisterPeripclkenFieldI2cext1clkenShift = 18
	RegisterPeripclkenFieldI2cext1clkenMask  = 0x40000
)

func (r *RegisterPeripclkenType) GetI2cext1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldI2cext1clkenMask) != 0
}

func (r *RegisterPeripclkenType) SetI2cext1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldI2cext1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldI2cext1clkenMask)
	}
}

const (
	RegisterPeripclkenFieldTwaiclkenShift = 19
	RegisterPeripclkenFieldTwaiclkenMask  = 0x80000
)

func (r *RegisterPeripclkenType) GetTwaiclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldTwaiclkenMask) != 0
}

func (r *RegisterPeripclkenType) SetTwaiclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldTwaiclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldTwaiclkenMask)
	}
}

const (
	RegisterPeripclkenFieldPwm1clkenShift = 20
	RegisterPeripclkenFieldPwm1clkenMask  = 0x100000
)

func (r *RegisterPeripclkenType) GetPwm1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldPwm1clkenMask) != 0
}

func (r *RegisterPeripclkenType) SetPwm1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldPwm1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldPwm1clkenMask)
	}
}

const (
	RegisterPeripclkenFieldI2s1clkenShift = 21
	RegisterPeripclkenFieldI2s1clkenMask  = 0x200000
)

func (r *RegisterPeripclkenType) GetI2s1clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldI2s1clkenMask) != 0
}

func (r *RegisterPeripclkenType) SetI2s1clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldI2s1clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldI2s1clkenMask)
	}
}

const (
	RegisterPeripclkenFieldSpidmaclkenShift = 22
	RegisterPeripclkenFieldSpidmaclkenMask  = 0x400000
)

func (r *RegisterPeripclkenType) GetSpidmaclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldSpidmaclkenMask) != 0
}

func (r *RegisterPeripclkenType) SetSpidmaclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldSpidmaclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldSpidmaclkenMask)
	}
}

const (
	RegisterPeripclkenFieldUart2clkenShift = 23
	RegisterPeripclkenFieldUart2clkenMask  = 0x800000
)

func (r *RegisterPeripclkenType) GetUart2clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldUart2clkenMask) != 0
}

func (r *RegisterPeripclkenType) SetUart2clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldUart2clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldUart2clkenMask)
	}
}

const (
	RegisterPeripclkenFieldUartmemclkenShift = 24
	RegisterPeripclkenFieldUartmemclkenMask  = 0x1000000
)

func (r *RegisterPeripclkenType) GetUartmemclken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldUartmemclkenMask) != 0
}

func (r *RegisterPeripclkenType) SetUartmemclken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldUartmemclkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldUartmemclkenMask)
	}
}

const (
	RegisterPeripclkenFieldPwm2clkenShift = 25
	RegisterPeripclkenFieldPwm2clkenMask  = 0x2000000
)

func (r *RegisterPeripclkenType) GetPwm2clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldPwm2clkenMask) != 0
}

func (r *RegisterPeripclkenType) SetPwm2clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldPwm2clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldPwm2clkenMask)
	}
}

const (
	RegisterPeripclkenFieldPwm3clkenShift = 26
	RegisterPeripclkenFieldPwm3clkenMask  = 0x4000000
)

func (r *RegisterPeripclkenType) GetPwm3clken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeripclkenFieldPwm3clkenMask) != 0
}

func (r *RegisterPeripclkenType) SetPwm3clken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeripclkenFieldPwm3clkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeripclkenFieldPwm3clkenMask)
	}
}

type RegisterPeriprstenType uint32

func (r *RegisterPeriprstenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPeriprstenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPeriprstenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPeriprstenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPeriprstenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPeriprstenFieldTimersrstShift = 0
	RegisterPeriprstenFieldTimersrstMask  = 0x1
)

func (r *RegisterPeriprstenType) GetTimersrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldTimersrstMask) != 0
}

func (r *RegisterPeriprstenType) SetTimersrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldTimersrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldTimersrstMask)
	}
}

const (
	RegisterPeriprstenFieldSpi01rstShift = 1
	RegisterPeriprstenFieldSpi01rstMask  = 0x2
)

func (r *RegisterPeriprstenType) GetSpi01rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldSpi01rstMask) != 0
}

func (r *RegisterPeriprstenType) SetSpi01rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldSpi01rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldSpi01rstMask)
	}
}

const (
	RegisterPeriprstenFieldUartrstShift = 2
	RegisterPeriprstenFieldUartrstMask  = 0x4
)

func (r *RegisterPeriprstenType) GetUartrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldUartrstMask) != 0
}

func (r *RegisterPeriprstenType) SetUartrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldUartrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldUartrstMask)
	}
}

const (
	RegisterPeriprstenFieldWdgrstShift = 3
	RegisterPeriprstenFieldWdgrstMask  = 0x8
)

func (r *RegisterPeriprstenType) GetWdgrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldWdgrstMask) != 0
}

func (r *RegisterPeriprstenType) SetWdgrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldWdgrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldWdgrstMask)
	}
}

const (
	RegisterPeriprstenFieldI2s0rstShift = 4
	RegisterPeriprstenFieldI2s0rstMask  = 0x10
)

func (r *RegisterPeriprstenType) GetI2s0rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldI2s0rstMask) != 0
}

func (r *RegisterPeriprstenType) SetI2s0rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldI2s0rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldI2s0rstMask)
	}
}

const (
	RegisterPeriprstenFieldUart1rstShift = 5
	RegisterPeriprstenFieldUart1rstMask  = 0x20
)

func (r *RegisterPeriprstenType) GetUart1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldUart1rstMask) != 0
}

func (r *RegisterPeriprstenType) SetUart1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldUart1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldUart1rstMask)
	}
}

const (
	RegisterPeriprstenFieldSpi2rstShift = 6
	RegisterPeriprstenFieldSpi2rstMask  = 0x40
)

func (r *RegisterPeriprstenType) GetSpi2rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldSpi2rstMask) != 0
}

func (r *RegisterPeriprstenType) SetSpi2rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldSpi2rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldSpi2rstMask)
	}
}

const (
	RegisterPeriprstenFieldI2c0ext0rstShift = 7
	RegisterPeriprstenFieldI2c0ext0rstMask  = 0x80
)

func (r *RegisterPeriprstenType) GetI2c0ext0rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldI2c0ext0rstMask) != 0
}

func (r *RegisterPeriprstenType) SetI2c0ext0rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldI2c0ext0rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldI2c0ext0rstMask)
	}
}

const (
	RegisterPeriprstenFieldUhci0rstShift = 8
	RegisterPeriprstenFieldUhci0rstMask  = 0x100
)

func (r *RegisterPeriprstenType) GetUhci0rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldUhci0rstMask) != 0
}

func (r *RegisterPeriprstenType) SetUhci0rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldUhci0rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldUhci0rstMask)
	}
}

const (
	RegisterPeriprstenFieldRmtrstShift = 9
	RegisterPeriprstenFieldRmtrstMask  = 0x200
)

func (r *RegisterPeriprstenType) GetRmtrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldRmtrstMask) != 0
}

func (r *RegisterPeriprstenType) SetRmtrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldRmtrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldRmtrstMask)
	}
}

const (
	RegisterPeriprstenFieldPcntrstShift = 10
	RegisterPeriprstenFieldPcntrstMask  = 0x400
)

func (r *RegisterPeriprstenType) GetPcntrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldPcntrstMask) != 0
}

func (r *RegisterPeriprstenType) SetPcntrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldPcntrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldPcntrstMask)
	}
}

const (
	RegisterPeriprstenFieldLedcrstShift = 11
	RegisterPeriprstenFieldLedcrstMask  = 0x800
)

func (r *RegisterPeriprstenType) GetLedcrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldLedcrstMask) != 0
}

func (r *RegisterPeriprstenType) SetLedcrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldLedcrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldLedcrstMask)
	}
}

const (
	RegisterPeriprstenFieldUhci1rstShift = 12
	RegisterPeriprstenFieldUhci1rstMask  = 0x1000
)

func (r *RegisterPeriprstenType) GetUhci1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldUhci1rstMask) != 0
}

func (r *RegisterPeriprstenType) SetUhci1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldUhci1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldUhci1rstMask)
	}
}

const (
	RegisterPeriprstenFieldTimergrouprstShift = 13
	RegisterPeriprstenFieldTimergrouprstMask  = 0x2000
)

func (r *RegisterPeriprstenType) GetTimergrouprst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldTimergrouprstMask) != 0
}

func (r *RegisterPeriprstenType) SetTimergrouprst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldTimergrouprstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldTimergrouprstMask)
	}
}

const (
	RegisterPeriprstenFieldEfuserstShift = 14
	RegisterPeriprstenFieldEfuserstMask  = 0x4000
)

func (r *RegisterPeriprstenType) GetEfuserst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldEfuserstMask) != 0
}

func (r *RegisterPeriprstenType) SetEfuserst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldEfuserstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldEfuserstMask)
	}
}

const (
	RegisterPeriprstenFieldTimergroup1rstShift = 15
	RegisterPeriprstenFieldTimergroup1rstMask  = 0x8000
)

func (r *RegisterPeriprstenType) GetTimergroup1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldTimergroup1rstMask) != 0
}

func (r *RegisterPeriprstenType) SetTimergroup1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldTimergroup1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldTimergroup1rstMask)
	}
}

const (
	RegisterPeriprstenFieldSpi3rstShift = 16
	RegisterPeriprstenFieldSpi3rstMask  = 0x10000
)

func (r *RegisterPeriprstenType) GetSpi3rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldSpi3rstMask) != 0
}

func (r *RegisterPeriprstenType) SetSpi3rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldSpi3rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldSpi3rstMask)
	}
}

const (
	RegisterPeriprstenFieldPwm0rstShift = 17
	RegisterPeriprstenFieldPwm0rstMask  = 0x20000
)

func (r *RegisterPeriprstenType) GetPwm0rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldPwm0rstMask) != 0
}

func (r *RegisterPeriprstenType) SetPwm0rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldPwm0rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldPwm0rstMask)
	}
}

const (
	RegisterPeriprstenFieldI2cext1rstShift = 18
	RegisterPeriprstenFieldI2cext1rstMask  = 0x40000
)

func (r *RegisterPeriprstenType) GetI2cext1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldI2cext1rstMask) != 0
}

func (r *RegisterPeriprstenType) SetI2cext1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldI2cext1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldI2cext1rstMask)
	}
}

const (
	RegisterPeriprstenFieldTwairstShift = 19
	RegisterPeriprstenFieldTwairstMask  = 0x80000
)

func (r *RegisterPeriprstenType) GetTwairst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldTwairstMask) != 0
}

func (r *RegisterPeriprstenType) SetTwairst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldTwairstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldTwairstMask)
	}
}

const (
	RegisterPeriprstenFieldPwm1rstShift = 20
	RegisterPeriprstenFieldPwm1rstMask  = 0x100000
)

func (r *RegisterPeriprstenType) GetPwm1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldPwm1rstMask) != 0
}

func (r *RegisterPeriprstenType) SetPwm1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldPwm1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldPwm1rstMask)
	}
}

const (
	RegisterPeriprstenFieldI2s1rstShift = 21
	RegisterPeriprstenFieldI2s1rstMask  = 0x200000
)

func (r *RegisterPeriprstenType) GetI2s1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldI2s1rstMask) != 0
}

func (r *RegisterPeriprstenType) SetI2s1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldI2s1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldI2s1rstMask)
	}
}

const (
	RegisterPeriprstenFieldSpidmarstShift = 22
	RegisterPeriprstenFieldSpidmarstMask  = 0x400000
)

func (r *RegisterPeriprstenType) GetSpidmarst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldSpidmarstMask) != 0
}

func (r *RegisterPeriprstenType) SetSpidmarst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldSpidmarstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldSpidmarstMask)
	}
}

const (
	RegisterPeriprstenFieldUart2rstShift = 23
	RegisterPeriprstenFieldUart2rstMask  = 0x800000
)

func (r *RegisterPeriprstenType) GetUart2rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldUart2rstMask) != 0
}

func (r *RegisterPeriprstenType) SetUart2rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldUart2rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldUart2rstMask)
	}
}

const (
	RegisterPeriprstenFieldUartmemrstShift = 24
	RegisterPeriprstenFieldUartmemrstMask  = 0x1000000
)

func (r *RegisterPeriprstenType) GetUartmemrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldUartmemrstMask) != 0
}

func (r *RegisterPeriprstenType) SetUartmemrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldUartmemrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldUartmemrstMask)
	}
}

const (
	RegisterPeriprstenFieldPwm2rstShift = 25
	RegisterPeriprstenFieldPwm2rstMask  = 0x2000000
)

func (r *RegisterPeriprstenType) GetPwm2rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldPwm2rstMask) != 0
}

func (r *RegisterPeriprstenType) SetPwm2rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldPwm2rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldPwm2rstMask)
	}
}

const (
	RegisterPeriprstenFieldPwm3rstShift = 26
	RegisterPeriprstenFieldPwm3rstMask  = 0x4000000
)

func (r *RegisterPeriprstenType) GetPwm3rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPeriprstenFieldPwm3rstMask) != 0
}

func (r *RegisterPeriprstenType) SetPwm3rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterPeriprstenFieldPwm3rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterPeriprstenFieldPwm3rstMask)
	}
}

type RegisterSlavespiconfigType uint32

func (r *RegisterSlavespiconfigType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSlavespiconfigType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSlavespiconfigType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSlavespiconfigType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSlavespiconfigType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSlavespiconfigFieldSlavespimaskproShift = 0
	RegisterSlavespiconfigFieldSlavespimaskproMask  = 0x1
)

func (r *RegisterSlavespiconfigType) GetSlavespimaskpro() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlavespiconfigFieldSlavespimaskproMask) != 0
}

func (r *RegisterSlavespiconfigType) SetSlavespimaskpro(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlavespiconfigFieldSlavespimaskproMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlavespiconfigFieldSlavespimaskproMask)
	}
}

const (
	RegisterSlavespiconfigFieldSlavespimaskappShift = 4
	RegisterSlavespiconfigFieldSlavespimaskappMask  = 0x10
)

func (r *RegisterSlavespiconfigType) GetSlavespimaskapp() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlavespiconfigFieldSlavespimaskappMask) != 0
}

func (r *RegisterSlavespiconfigType) SetSlavespimaskapp(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlavespiconfigFieldSlavespimaskappMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlavespiconfigFieldSlavespimaskappMask)
	}
}

const (
	RegisterSlavespiconfigFieldSpiencryptenableShift = 8
	RegisterSlavespiconfigFieldSpiencryptenableMask  = 0x100
)

func (r *RegisterSlavespiconfigType) GetSpiencryptenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlavespiconfigFieldSpiencryptenableMask) != 0
}

func (r *RegisterSlavespiconfigType) SetSpiencryptenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlavespiconfigFieldSpiencryptenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlavespiconfigFieldSpiencryptenableMask)
	}
}

const (
	RegisterSlavespiconfigFieldSpidecryptenableShift = 12
	RegisterSlavespiconfigFieldSpidecryptenableMask  = 0x1000
)

func (r *RegisterSlavespiconfigType) GetSpidecryptenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSlavespiconfigFieldSpidecryptenableMask) != 0
}

func (r *RegisterSlavespiconfigType) SetSpidecryptenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSlavespiconfigFieldSpidecryptenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSlavespiconfigFieldSpidecryptenableMask)
	}
}

type RegisterWificlkenType uint32

func (r *RegisterWificlkenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWificlkenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWificlkenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWificlkenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWificlkenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWificlkenFieldWificlkenShift = 0
	RegisterWificlkenFieldWificlkenMask  = 0xffffffff
)

func (r *RegisterWificlkenType) GetWificlken() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWificlkenFieldWificlkenMask) >> RegisterWificlkenFieldWificlkenShift)
}

func (r *RegisterWificlkenType) SetWificlken(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWificlkenFieldWificlkenMask)|(uint32(value)<<RegisterWificlkenFieldWificlkenShift))
}

const (
	RegisterWificlkenFieldWificlkwifienShift = 0
	RegisterWificlkenFieldWificlkwifienMask  = 0x7
)

func (r *RegisterWificlkenType) GetWificlkwifien() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWificlkenFieldWificlkwifienMask) >> RegisterWificlkenFieldWificlkwifienShift)
}

func (r *RegisterWificlkenType) SetWificlkwifien(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWificlkenFieldWificlkwifienMask)|(uint32(value)<<RegisterWificlkenFieldWificlkwifienShift))
}

const (
	RegisterWificlkenFieldWificlkwifibtcommonShift = 0
	RegisterWificlkenFieldWificlkwifibtcommonMask  = 0x3f
)

func (r *RegisterWificlkenType) GetWificlkwifibtcommon() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWificlkenFieldWificlkwifibtcommonMask) >> RegisterWificlkenFieldWificlkwifibtcommonShift)
}

func (r *RegisterWificlkenType) SetWificlkwifibtcommon(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWificlkenFieldWificlkwifibtcommonMask)|(uint32(value)<<RegisterWificlkenFieldWificlkwifibtcommonShift))
}

const (
	RegisterWificlkenFieldWificlkbtenShift = 11
	RegisterWificlkenFieldWificlkbtenMask  = 0x3800
)

func (r *RegisterWificlkenType) GetWificlkbten() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterWificlkenFieldWificlkbtenMask) >> RegisterWificlkenFieldWificlkbtenShift)
}

func (r *RegisterWificlkenType) SetWificlkbten(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWificlkenFieldWificlkbtenMask)|(uint32(value)<<RegisterWificlkenFieldWificlkbtenShift))
}

type RegisterCorerstenType uint32

func (r *RegisterCorerstenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCorerstenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCorerstenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCorerstenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCorerstenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCorerstenFieldCorerstShift = 0
	RegisterCorerstenFieldCorerstMask  = 0xff
)

func (r *RegisterCorerstenType) GetCorerst() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCorerstenFieldCorerstMask) >> RegisterCorerstenFieldCorerstShift)
}

func (r *RegisterCorerstenType) SetCorerst(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCorerstenFieldCorerstMask)|(uint32(value)<<RegisterCorerstenFieldCorerstShift))
}

type RegisterBtlpckdivintType uint32

func (r *RegisterBtlpckdivintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBtlpckdivintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBtlpckdivintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBtlpckdivintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBtlpckdivintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBtlpckdivintFieldBtlpckdivnumShift = 0
	RegisterBtlpckdivintFieldBtlpckdivnumMask  = 0xfff
)

func (r *RegisterBtlpckdivintType) GetBtlpckdivnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivintFieldBtlpckdivnumMask) >> RegisterBtlpckdivintFieldBtlpckdivnumShift)
}

func (r *RegisterBtlpckdivintType) SetBtlpckdivnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivintFieldBtlpckdivnumMask)|(uint32(value)<<RegisterBtlpckdivintFieldBtlpckdivnumShift))
}

const (
	RegisterBtlpckdivintFieldBtextwakeupreqShift = 12
	RegisterBtlpckdivintFieldBtextwakeupreqMask  = 0x1000
)

func (r *RegisterBtlpckdivintType) GetBtextwakeupreq() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivintFieldBtextwakeupreqMask) != 0
}

func (r *RegisterBtlpckdivintType) SetBtextwakeupreq(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBtlpckdivintFieldBtextwakeupreqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivintFieldBtextwakeupreqMask)
	}
}

type RegisterBtlpckdivfracType uint32

func (r *RegisterBtlpckdivfracType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBtlpckdivfracType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBtlpckdivfracType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBtlpckdivfracType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBtlpckdivfracType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBtlpckdivfracFieldBtlpckdivbShift = 0
	RegisterBtlpckdivfracFieldBtlpckdivbMask  = 0xfff
)

func (r *RegisterBtlpckdivfracType) GetBtlpckdivb() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldBtlpckdivbMask) >> RegisterBtlpckdivfracFieldBtlpckdivbShift)
}

func (r *RegisterBtlpckdivfracType) SetBtlpckdivb(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldBtlpckdivbMask)|(uint32(value)<<RegisterBtlpckdivfracFieldBtlpckdivbShift))
}

const (
	RegisterBtlpckdivfracFieldBtlpckdivaShift = 12
	RegisterBtlpckdivfracFieldBtlpckdivaMask  = 0xfff000
)

func (r *RegisterBtlpckdivfracType) GetBtlpckdiva() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldBtlpckdivaMask) >> RegisterBtlpckdivfracFieldBtlpckdivaShift)
}

func (r *RegisterBtlpckdivfracType) SetBtlpckdiva(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldBtlpckdivaMask)|(uint32(value)<<RegisterBtlpckdivfracFieldBtlpckdivaShift))
}

const (
	RegisterBtlpckdivfracFieldLpclkselrtcslowShift = 24
	RegisterBtlpckdivfracFieldLpclkselrtcslowMask  = 0x1000000
)

func (r *RegisterBtlpckdivfracType) GetLpclkselrtcslow() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclkselrtcslowMask) != 0
}

func (r *RegisterBtlpckdivfracType) SetLpclkselrtcslow(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBtlpckdivfracFieldLpclkselrtcslowMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldLpclkselrtcslowMask)
	}
}

const (
	RegisterBtlpckdivfracFieldLpclksel8mShift = 25
	RegisterBtlpckdivfracFieldLpclksel8mMask  = 0x2000000
)

func (r *RegisterBtlpckdivfracType) GetLpclksel8m() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclksel8mMask) != 0
}

func (r *RegisterBtlpckdivfracType) SetLpclksel8m(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBtlpckdivfracFieldLpclksel8mMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldLpclksel8mMask)
	}
}

const (
	RegisterBtlpckdivfracFieldLpclkselxtalShift = 26
	RegisterBtlpckdivfracFieldLpclkselxtalMask  = 0x4000000
)

func (r *RegisterBtlpckdivfracType) GetLpclkselxtal() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclkselxtalMask) != 0
}

func (r *RegisterBtlpckdivfracType) SetLpclkselxtal(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBtlpckdivfracFieldLpclkselxtalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldLpclkselxtalMask)
	}
}

const (
	RegisterBtlpckdivfracFieldLpclkselxtal32kShift = 27
	RegisterBtlpckdivfracFieldLpclkselxtal32kMask  = 0x8000000
)

func (r *RegisterBtlpckdivfracType) GetLpclkselxtal32k() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBtlpckdivfracFieldLpclkselxtal32kMask) != 0
}

func (r *RegisterBtlpckdivfracType) SetLpclkselxtal32k(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBtlpckdivfracFieldLpclkselxtal32kMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBtlpckdivfracFieldLpclkselxtal32kMask)
	}
}

type RegisterCpuintrfromcpu0Type uint32

func (r *RegisterCpuintrfromcpu0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintrfromcpu0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintrfromcpu0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintrfromcpu0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintrfromcpu0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Shift = 0
	RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Mask  = 0x1
)

func (r *RegisterCpuintrfromcpu0Type) GetCpuintrfromcpu0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Mask) != 0
}

func (r *RegisterCpuintrfromcpu0Type) SetCpuintrfromcpu0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu0FieldCpuintrfromcpu0Mask)
	}
}

type RegisterCpuintrfromcpu1Type uint32

func (r *RegisterCpuintrfromcpu1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintrfromcpu1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintrfromcpu1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintrfromcpu1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintrfromcpu1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Shift = 0
	RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Mask  = 0x1
)

func (r *RegisterCpuintrfromcpu1Type) GetCpuintrfromcpu1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Mask) != 0
}

func (r *RegisterCpuintrfromcpu1Type) SetCpuintrfromcpu1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu1FieldCpuintrfromcpu1Mask)
	}
}

type RegisterCpuintrfromcpu2Type uint32

func (r *RegisterCpuintrfromcpu2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintrfromcpu2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintrfromcpu2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintrfromcpu2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintrfromcpu2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Shift = 0
	RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Mask  = 0x1
)

func (r *RegisterCpuintrfromcpu2Type) GetCpuintrfromcpu2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Mask) != 0
}

func (r *RegisterCpuintrfromcpu2Type) SetCpuintrfromcpu2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu2FieldCpuintrfromcpu2Mask)
	}
}

type RegisterCpuintrfromcpu3Type uint32

func (r *RegisterCpuintrfromcpu3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpuintrfromcpu3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpuintrfromcpu3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpuintrfromcpu3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpuintrfromcpu3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpuintrfromcpu3FieldCpuintrfromcpu3Shift = 0
	RegisterCpuintrfromcpu3FieldCpuintrfromcpu3Mask  = 0x1
)

func (r *RegisterCpuintrfromcpu3Type) GetCpuintrfromcpu3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpuintrfromcpu3FieldCpuintrfromcpu3Mask) != 0
}

func (r *RegisterCpuintrfromcpu3Type) SetCpuintrfromcpu3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpuintrfromcpu3FieldCpuintrfromcpu3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpuintrfromcpu3FieldCpuintrfromcpu3Mask)
	}
}

type RegisterProintrstatus0Type uint32

func (r *RegisterProintrstatus0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProintrstatus0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProintrstatus0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProintrstatus0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProintrstatus0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProintrstatus0FieldProintrstatus0Shift = 0
	RegisterProintrstatus0FieldProintrstatus0Mask  = 0xffffffff
)

func (r *RegisterProintrstatus0Type) GetProintrstatus0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProintrstatus0FieldProintrstatus0Mask) >> RegisterProintrstatus0FieldProintrstatus0Shift)
}

type RegisterProintrstatus1Type uint32

func (r *RegisterProintrstatus1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProintrstatus1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProintrstatus1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProintrstatus1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProintrstatus1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProintrstatus1FieldProintrstatus1Shift = 0
	RegisterProintrstatus1FieldProintrstatus1Mask  = 0xffffffff
)

func (r *RegisterProintrstatus1Type) GetProintrstatus1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProintrstatus1FieldProintrstatus1Mask) >> RegisterProintrstatus1FieldProintrstatus1Shift)
}

type RegisterProintrstatus2Type uint32

func (r *RegisterProintrstatus2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProintrstatus2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProintrstatus2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProintrstatus2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProintrstatus2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProintrstatus2FieldProintrstatus2Shift = 0
	RegisterProintrstatus2FieldProintrstatus2Mask  = 0xffffffff
)

func (r *RegisterProintrstatus2Type) GetProintrstatus2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProintrstatus2FieldProintrstatus2Mask) >> RegisterProintrstatus2FieldProintrstatus2Shift)
}

type RegisterAppintrstatus0Type uint32

func (r *RegisterAppintrstatus0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppintrstatus0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppintrstatus0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppintrstatus0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppintrstatus0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppintrstatus0FieldAppintrstatus0Shift = 0
	RegisterAppintrstatus0FieldAppintrstatus0Mask  = 0xffffffff
)

func (r *RegisterAppintrstatus0Type) GetAppintrstatus0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppintrstatus0FieldAppintrstatus0Mask) >> RegisterAppintrstatus0FieldAppintrstatus0Shift)
}

type RegisterAppintrstatus1Type uint32

func (r *RegisterAppintrstatus1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppintrstatus1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppintrstatus1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppintrstatus1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppintrstatus1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppintrstatus1FieldAppintrstatus1Shift = 0
	RegisterAppintrstatus1FieldAppintrstatus1Mask  = 0xffffffff
)

func (r *RegisterAppintrstatus1Type) GetAppintrstatus1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppintrstatus1FieldAppintrstatus1Mask) >> RegisterAppintrstatus1FieldAppintrstatus1Shift)
}

type RegisterAppintrstatus2Type uint32

func (r *RegisterAppintrstatus2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppintrstatus2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppintrstatus2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppintrstatus2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppintrstatus2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppintrstatus2FieldAppintrstatus2Shift = 0
	RegisterAppintrstatus2FieldAppintrstatus2Mask  = 0xffffffff
)

func (r *RegisterAppintrstatus2Type) GetAppintrstatus2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppintrstatus2FieldAppintrstatus2Mask) >> RegisterAppintrstatus2FieldAppintrstatus2Shift)
}

type RegisterPromacintrmapType uint32

func (r *RegisterPromacintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPromacintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPromacintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPromacintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPromacintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPromacintrmapFieldPromacintrmapShift = 0
	RegisterPromacintrmapFieldPromacintrmapMask  = 0x1f
)

func (r *RegisterPromacintrmapType) GetPromacintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPromacintrmapFieldPromacintrmapMask) >> RegisterPromacintrmapFieldPromacintrmapShift)
}

func (r *RegisterPromacintrmapType) SetPromacintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPromacintrmapFieldPromacintrmapMask)|(uint32(value)<<RegisterPromacintrmapFieldPromacintrmapShift))
}

type RegisterPromacnmimapType uint32

func (r *RegisterPromacnmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPromacnmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPromacnmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPromacnmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPromacnmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPromacnmimapFieldPromacnmimapShift = 0
	RegisterPromacnmimapFieldPromacnmimapMask  = 0x1f
)

func (r *RegisterPromacnmimapType) GetPromacnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPromacnmimapFieldPromacnmimapMask) >> RegisterPromacnmimapFieldPromacnmimapShift)
}

func (r *RegisterPromacnmimapType) SetPromacnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPromacnmimapFieldPromacnmimapMask)|(uint32(value)<<RegisterPromacnmimapFieldPromacnmimapShift))
}

type RegisterProbbintmapType uint32

func (r *RegisterProbbintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProbbintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProbbintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProbbintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProbbintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProbbintmapFieldProbbintmapShift = 0
	RegisterProbbintmapFieldProbbintmapMask  = 0x1f
)

func (r *RegisterProbbintmapType) GetProbbintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProbbintmapFieldProbbintmapMask) >> RegisterProbbintmapFieldProbbintmapShift)
}

func (r *RegisterProbbintmapType) SetProbbintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProbbintmapFieldProbbintmapMask)|(uint32(value)<<RegisterProbbintmapFieldProbbintmapShift))
}

type RegisterProbtmacintmapType uint32

func (r *RegisterProbtmacintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProbtmacintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProbtmacintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProbtmacintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProbtmacintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProbtmacintmapFieldProbtmacintmapShift = 0
	RegisterProbtmacintmapFieldProbtmacintmapMask  = 0x1f
)

func (r *RegisterProbtmacintmapType) GetProbtmacintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProbtmacintmapFieldProbtmacintmapMask) >> RegisterProbtmacintmapFieldProbtmacintmapShift)
}

func (r *RegisterProbtmacintmapType) SetProbtmacintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProbtmacintmapFieldProbtmacintmapMask)|(uint32(value)<<RegisterProbtmacintmapFieldProbtmacintmapShift))
}

type RegisterProbtbbintmapType uint32

func (r *RegisterProbtbbintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProbtbbintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProbtbbintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProbtbbintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProbtbbintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProbtbbintmapFieldProbtbbintmapShift = 0
	RegisterProbtbbintmapFieldProbtbbintmapMask  = 0x1f
)

func (r *RegisterProbtbbintmapType) GetProbtbbintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProbtbbintmapFieldProbtbbintmapMask) >> RegisterProbtbbintmapFieldProbtbbintmapShift)
}

func (r *RegisterProbtbbintmapType) SetProbtbbintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProbtbbintmapFieldProbtbbintmapMask)|(uint32(value)<<RegisterProbtbbintmapFieldProbtbbintmapShift))
}

type RegisterProbtbbnmimapType uint32

func (r *RegisterProbtbbnmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProbtbbnmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProbtbbnmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProbtbbnmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProbtbbnmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProbtbbnmimapFieldProbtbbnmimapShift = 0
	RegisterProbtbbnmimapFieldProbtbbnmimapMask  = 0x1f
)

func (r *RegisterProbtbbnmimapType) GetProbtbbnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProbtbbnmimapFieldProbtbbnmimapMask) >> RegisterProbtbbnmimapFieldProbtbbnmimapShift)
}

func (r *RegisterProbtbbnmimapType) SetProbtbbnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProbtbbnmimapFieldProbtbbnmimapMask)|(uint32(value)<<RegisterProbtbbnmimapFieldProbtbbnmimapShift))
}

type RegisterProrwbtirqmapType uint32

func (r *RegisterProrwbtirqmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProrwbtirqmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProrwbtirqmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProrwbtirqmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProrwbtirqmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProrwbtirqmapFieldProrwbtirqmapShift = 0
	RegisterProrwbtirqmapFieldProrwbtirqmapMask  = 0x1f
)

func (r *RegisterProrwbtirqmapType) GetProrwbtirqmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProrwbtirqmapFieldProrwbtirqmapMask) >> RegisterProrwbtirqmapFieldProrwbtirqmapShift)
}

func (r *RegisterProrwbtirqmapType) SetProrwbtirqmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProrwbtirqmapFieldProrwbtirqmapMask)|(uint32(value)<<RegisterProrwbtirqmapFieldProrwbtirqmapShift))
}

type RegisterProrwbleirqmapType uint32

func (r *RegisterProrwbleirqmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProrwbleirqmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProrwbleirqmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProrwbleirqmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProrwbleirqmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProrwbleirqmapFieldProrwbleirqmapShift = 0
	RegisterProrwbleirqmapFieldProrwbleirqmapMask  = 0x1f
)

func (r *RegisterProrwbleirqmapType) GetProrwbleirqmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProrwbleirqmapFieldProrwbleirqmapMask) >> RegisterProrwbleirqmapFieldProrwbleirqmapShift)
}

func (r *RegisterProrwbleirqmapType) SetProrwbleirqmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProrwbleirqmapFieldProrwbleirqmapMask)|(uint32(value)<<RegisterProrwbleirqmapFieldProrwbleirqmapShift))
}

type RegisterProrwbtnmimapType uint32

func (r *RegisterProrwbtnmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProrwbtnmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProrwbtnmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProrwbtnmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProrwbtnmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProrwbtnmimapFieldProrwbtnmimapShift = 0
	RegisterProrwbtnmimapFieldProrwbtnmimapMask  = 0x1f
)

func (r *RegisterProrwbtnmimapType) GetProrwbtnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProrwbtnmimapFieldProrwbtnmimapMask) >> RegisterProrwbtnmimapFieldProrwbtnmimapShift)
}

func (r *RegisterProrwbtnmimapType) SetProrwbtnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProrwbtnmimapFieldProrwbtnmimapMask)|(uint32(value)<<RegisterProrwbtnmimapFieldProrwbtnmimapShift))
}

type RegisterProrwblenmimapType uint32

func (r *RegisterProrwblenmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProrwblenmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProrwblenmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProrwblenmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProrwblenmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProrwblenmimapFieldProrwblenmimapShift = 0
	RegisterProrwblenmimapFieldProrwblenmimapMask  = 0x1f
)

func (r *RegisterProrwblenmimapType) GetProrwblenmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProrwblenmimapFieldProrwblenmimapMask) >> RegisterProrwblenmimapFieldProrwblenmimapShift)
}

func (r *RegisterProrwblenmimapType) SetProrwblenmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProrwblenmimapFieldProrwblenmimapMask)|(uint32(value)<<RegisterProrwblenmimapFieldProrwblenmimapShift))
}

type RegisterProslc0intrmapType uint32

func (r *RegisterProslc0intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProslc0intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProslc0intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProslc0intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProslc0intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProslc0intrmapFieldProslc0intrmapShift = 0
	RegisterProslc0intrmapFieldProslc0intrmapMask  = 0x1f
)

func (r *RegisterProslc0intrmapType) GetProslc0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProslc0intrmapFieldProslc0intrmapMask) >> RegisterProslc0intrmapFieldProslc0intrmapShift)
}

func (r *RegisterProslc0intrmapType) SetProslc0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProslc0intrmapFieldProslc0intrmapMask)|(uint32(value)<<RegisterProslc0intrmapFieldProslc0intrmapShift))
}

type RegisterProslc1intrmapType uint32

func (r *RegisterProslc1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProslc1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProslc1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProslc1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProslc1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProslc1intrmapFieldProslc1intrmapShift = 0
	RegisterProslc1intrmapFieldProslc1intrmapMask  = 0x1f
)

func (r *RegisterProslc1intrmapType) GetProslc1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProslc1intrmapFieldProslc1intrmapMask) >> RegisterProslc1intrmapFieldProslc1intrmapShift)
}

func (r *RegisterProslc1intrmapType) SetProslc1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProslc1intrmapFieldProslc1intrmapMask)|(uint32(value)<<RegisterProslc1intrmapFieldProslc1intrmapShift))
}

type RegisterProuhci0intrmapType uint32

func (r *RegisterProuhci0intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProuhci0intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProuhci0intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProuhci0intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProuhci0intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProuhci0intrmapFieldProuhci0intrmapShift = 0
	RegisterProuhci0intrmapFieldProuhci0intrmapMask  = 0x1f
)

func (r *RegisterProuhci0intrmapType) GetProuhci0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProuhci0intrmapFieldProuhci0intrmapMask) >> RegisterProuhci0intrmapFieldProuhci0intrmapShift)
}

func (r *RegisterProuhci0intrmapType) SetProuhci0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProuhci0intrmapFieldProuhci0intrmapMask)|(uint32(value)<<RegisterProuhci0intrmapFieldProuhci0intrmapShift))
}

type RegisterProuhci1intrmapType uint32

func (r *RegisterProuhci1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProuhci1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProuhci1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProuhci1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProuhci1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProuhci1intrmapFieldProuhci1intrmapShift = 0
	RegisterProuhci1intrmapFieldProuhci1intrmapMask  = 0x1f
)

func (r *RegisterProuhci1intrmapType) GetProuhci1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProuhci1intrmapFieldProuhci1intrmapMask) >> RegisterProuhci1intrmapFieldProuhci1intrmapShift)
}

func (r *RegisterProuhci1intrmapType) SetProuhci1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProuhci1intrmapFieldProuhci1intrmapMask)|(uint32(value)<<RegisterProuhci1intrmapFieldProuhci1intrmapShift))
}

type RegisterProtgt0levelintmapType uint32

func (r *RegisterProtgt0levelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtgt0levelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtgt0levelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtgt0levelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtgt0levelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtgt0levelintmapFieldProtgt0levelintmapShift = 0
	RegisterProtgt0levelintmapFieldProtgt0levelintmapMask  = 0x1f
)

func (r *RegisterProtgt0levelintmapType) GetProtgt0levelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtgt0levelintmapFieldProtgt0levelintmapMask) >> RegisterProtgt0levelintmapFieldProtgt0levelintmapShift)
}

func (r *RegisterProtgt0levelintmapType) SetProtgt0levelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtgt0levelintmapFieldProtgt0levelintmapMask)|(uint32(value)<<RegisterProtgt0levelintmapFieldProtgt0levelintmapShift))
}

type RegisterProtgt1levelintmapType uint32

func (r *RegisterProtgt1levelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtgt1levelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtgt1levelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtgt1levelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtgt1levelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtgt1levelintmapFieldProtgt1levelintmapShift = 0
	RegisterProtgt1levelintmapFieldProtgt1levelintmapMask  = 0x1f
)

func (r *RegisterProtgt1levelintmapType) GetProtgt1levelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtgt1levelintmapFieldProtgt1levelintmapMask) >> RegisterProtgt1levelintmapFieldProtgt1levelintmapShift)
}

func (r *RegisterProtgt1levelintmapType) SetProtgt1levelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtgt1levelintmapFieldProtgt1levelintmapMask)|(uint32(value)<<RegisterProtgt1levelintmapFieldProtgt1levelintmapShift))
}

type RegisterProtgwdtlevelintmapType uint32

func (r *RegisterProtgwdtlevelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtgwdtlevelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtgwdtlevelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtgwdtlevelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtgwdtlevelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtgwdtlevelintmapFieldProtgwdtlevelintmapShift = 0
	RegisterProtgwdtlevelintmapFieldProtgwdtlevelintmapMask  = 0x1f
)

func (r *RegisterProtgwdtlevelintmapType) GetProtgwdtlevelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtgwdtlevelintmapFieldProtgwdtlevelintmapMask) >> RegisterProtgwdtlevelintmapFieldProtgwdtlevelintmapShift)
}

func (r *RegisterProtgwdtlevelintmapType) SetProtgwdtlevelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtgwdtlevelintmapFieldProtgwdtlevelintmapMask)|(uint32(value)<<RegisterProtgwdtlevelintmapFieldProtgwdtlevelintmapShift))
}

type RegisterProtglactlevelintmapType uint32

func (r *RegisterProtglactlevelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtglactlevelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtglactlevelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtglactlevelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtglactlevelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtglactlevelintmapFieldProtglactlevelintmapShift = 0
	RegisterProtglactlevelintmapFieldProtglactlevelintmapMask  = 0x1f
)

func (r *RegisterProtglactlevelintmapType) GetProtglactlevelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtglactlevelintmapFieldProtglactlevelintmapMask) >> RegisterProtglactlevelintmapFieldProtglactlevelintmapShift)
}

func (r *RegisterProtglactlevelintmapType) SetProtglactlevelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtglactlevelintmapFieldProtglactlevelintmapMask)|(uint32(value)<<RegisterProtglactlevelintmapFieldProtglactlevelintmapShift))
}

type RegisterProtg1t0levelintmapType uint32

func (r *RegisterProtg1t0levelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtg1t0levelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtg1t0levelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtg1t0levelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtg1t0levelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtg1t0levelintmapFieldProtg1t0levelintmapShift = 0
	RegisterProtg1t0levelintmapFieldProtg1t0levelintmapMask  = 0x1f
)

func (r *RegisterProtg1t0levelintmapType) GetProtg1t0levelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtg1t0levelintmapFieldProtg1t0levelintmapMask) >> RegisterProtg1t0levelintmapFieldProtg1t0levelintmapShift)
}

func (r *RegisterProtg1t0levelintmapType) SetProtg1t0levelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtg1t0levelintmapFieldProtg1t0levelintmapMask)|(uint32(value)<<RegisterProtg1t0levelintmapFieldProtg1t0levelintmapShift))
}

type RegisterProtg1t1levelintmapType uint32

func (r *RegisterProtg1t1levelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtg1t1levelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtg1t1levelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtg1t1levelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtg1t1levelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtg1t1levelintmapFieldProtg1t1levelintmapShift = 0
	RegisterProtg1t1levelintmapFieldProtg1t1levelintmapMask  = 0x1f
)

func (r *RegisterProtg1t1levelintmapType) GetProtg1t1levelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtg1t1levelintmapFieldProtg1t1levelintmapMask) >> RegisterProtg1t1levelintmapFieldProtg1t1levelintmapShift)
}

func (r *RegisterProtg1t1levelintmapType) SetProtg1t1levelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtg1t1levelintmapFieldProtg1t1levelintmapMask)|(uint32(value)<<RegisterProtg1t1levelintmapFieldProtg1t1levelintmapShift))
}

type RegisterProtg1wdtlevelintmapType uint32

func (r *RegisterProtg1wdtlevelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtg1wdtlevelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtg1wdtlevelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtg1wdtlevelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtg1wdtlevelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtg1wdtlevelintmapFieldProtg1wdtlevelintmapShift = 0
	RegisterProtg1wdtlevelintmapFieldProtg1wdtlevelintmapMask  = 0x1f
)

func (r *RegisterProtg1wdtlevelintmapType) GetProtg1wdtlevelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtg1wdtlevelintmapFieldProtg1wdtlevelintmapMask) >> RegisterProtg1wdtlevelintmapFieldProtg1wdtlevelintmapShift)
}

func (r *RegisterProtg1wdtlevelintmapType) SetProtg1wdtlevelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtg1wdtlevelintmapFieldProtg1wdtlevelintmapMask)|(uint32(value)<<RegisterProtg1wdtlevelintmapFieldProtg1wdtlevelintmapShift))
}

type RegisterProtg1lactlevelintmapType uint32

func (r *RegisterProtg1lactlevelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtg1lactlevelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtg1lactlevelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtg1lactlevelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtg1lactlevelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtg1lactlevelintmapFieldProtg1lactlevelintmapShift = 0
	RegisterProtg1lactlevelintmapFieldProtg1lactlevelintmapMask  = 0x1f
)

func (r *RegisterProtg1lactlevelintmapType) GetProtg1lactlevelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtg1lactlevelintmapFieldProtg1lactlevelintmapMask) >> RegisterProtg1lactlevelintmapFieldProtg1lactlevelintmapShift)
}

func (r *RegisterProtg1lactlevelintmapType) SetProtg1lactlevelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtg1lactlevelintmapFieldProtg1lactlevelintmapMask)|(uint32(value)<<RegisterProtg1lactlevelintmapFieldProtg1lactlevelintmapShift))
}

type RegisterProgpiointerruptmapType uint32

func (r *RegisterProgpiointerruptmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProgpiointerruptmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProgpiointerruptmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProgpiointerruptmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProgpiointerruptmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProgpiointerruptmapFieldProgpiointerruptpromapShift = 0
	RegisterProgpiointerruptmapFieldProgpiointerruptpromapMask  = 0x1f
)

func (r *RegisterProgpiointerruptmapType) GetProgpiointerruptpromap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProgpiointerruptmapFieldProgpiointerruptpromapMask) >> RegisterProgpiointerruptmapFieldProgpiointerruptpromapShift)
}

func (r *RegisterProgpiointerruptmapType) SetProgpiointerruptpromap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProgpiointerruptmapFieldProgpiointerruptpromapMask)|(uint32(value)<<RegisterProgpiointerruptmapFieldProgpiointerruptpromapShift))
}

type RegisterProgpiointerruptnmimapType uint32

func (r *RegisterProgpiointerruptnmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProgpiointerruptnmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProgpiointerruptnmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProgpiointerruptnmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProgpiointerruptnmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProgpiointerruptnmimapFieldProgpiointerruptpronmimapShift = 0
	RegisterProgpiointerruptnmimapFieldProgpiointerruptpronmimapMask  = 0x1f
)

func (r *RegisterProgpiointerruptnmimapType) GetProgpiointerruptpronmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProgpiointerruptnmimapFieldProgpiointerruptpronmimapMask) >> RegisterProgpiointerruptnmimapFieldProgpiointerruptpronmimapShift)
}

func (r *RegisterProgpiointerruptnmimapType) SetProgpiointerruptpronmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProgpiointerruptnmimapFieldProgpiointerruptpronmimapMask)|(uint32(value)<<RegisterProgpiointerruptnmimapFieldProgpiointerruptpronmimapShift))
}

type RegisterProcpuintrfromcpu0mapType uint32

func (r *RegisterProcpuintrfromcpu0mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpuintrfromcpu0mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpuintrfromcpu0mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpuintrfromcpu0mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpuintrfromcpu0mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpuintrfromcpu0mapFieldProcpuintrfromcpu0mapShift = 0
	RegisterProcpuintrfromcpu0mapFieldProcpuintrfromcpu0mapMask  = 0x1f
)

func (r *RegisterProcpuintrfromcpu0mapType) GetProcpuintrfromcpu0map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpuintrfromcpu0mapFieldProcpuintrfromcpu0mapMask) >> RegisterProcpuintrfromcpu0mapFieldProcpuintrfromcpu0mapShift)
}

func (r *RegisterProcpuintrfromcpu0mapType) SetProcpuintrfromcpu0map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpuintrfromcpu0mapFieldProcpuintrfromcpu0mapMask)|(uint32(value)<<RegisterProcpuintrfromcpu0mapFieldProcpuintrfromcpu0mapShift))
}

type RegisterProcpuintrfromcpu1mapType uint32

func (r *RegisterProcpuintrfromcpu1mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpuintrfromcpu1mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpuintrfromcpu1mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpuintrfromcpu1mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpuintrfromcpu1mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpuintrfromcpu1mapFieldProcpuintrfromcpu1mapShift = 0
	RegisterProcpuintrfromcpu1mapFieldProcpuintrfromcpu1mapMask  = 0x1f
)

func (r *RegisterProcpuintrfromcpu1mapType) GetProcpuintrfromcpu1map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpuintrfromcpu1mapFieldProcpuintrfromcpu1mapMask) >> RegisterProcpuintrfromcpu1mapFieldProcpuintrfromcpu1mapShift)
}

func (r *RegisterProcpuintrfromcpu1mapType) SetProcpuintrfromcpu1map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpuintrfromcpu1mapFieldProcpuintrfromcpu1mapMask)|(uint32(value)<<RegisterProcpuintrfromcpu1mapFieldProcpuintrfromcpu1mapShift))
}

type RegisterProcpuintrfromcpu2mapType uint32

func (r *RegisterProcpuintrfromcpu2mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpuintrfromcpu2mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpuintrfromcpu2mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpuintrfromcpu2mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpuintrfromcpu2mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpuintrfromcpu2mapFieldProcpuintrfromcpu2mapShift = 0
	RegisterProcpuintrfromcpu2mapFieldProcpuintrfromcpu2mapMask  = 0x1f
)

func (r *RegisterProcpuintrfromcpu2mapType) GetProcpuintrfromcpu2map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpuintrfromcpu2mapFieldProcpuintrfromcpu2mapMask) >> RegisterProcpuintrfromcpu2mapFieldProcpuintrfromcpu2mapShift)
}

func (r *RegisterProcpuintrfromcpu2mapType) SetProcpuintrfromcpu2map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpuintrfromcpu2mapFieldProcpuintrfromcpu2mapMask)|(uint32(value)<<RegisterProcpuintrfromcpu2mapFieldProcpuintrfromcpu2mapShift))
}

type RegisterProcpuintrfromcpu3mapType uint32

func (r *RegisterProcpuintrfromcpu3mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpuintrfromcpu3mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpuintrfromcpu3mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpuintrfromcpu3mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpuintrfromcpu3mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpuintrfromcpu3mapFieldProcpuintrfromcpu3mapShift = 0
	RegisterProcpuintrfromcpu3mapFieldProcpuintrfromcpu3mapMask  = 0x1f
)

func (r *RegisterProcpuintrfromcpu3mapType) GetProcpuintrfromcpu3map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpuintrfromcpu3mapFieldProcpuintrfromcpu3mapMask) >> RegisterProcpuintrfromcpu3mapFieldProcpuintrfromcpu3mapShift)
}

func (r *RegisterProcpuintrfromcpu3mapType) SetProcpuintrfromcpu3map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpuintrfromcpu3mapFieldProcpuintrfromcpu3mapMask)|(uint32(value)<<RegisterProcpuintrfromcpu3mapFieldProcpuintrfromcpu3mapShift))
}

type RegisterProspiintr0mapType uint32

func (r *RegisterProspiintr0mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProspiintr0mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProspiintr0mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProspiintr0mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProspiintr0mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProspiintr0mapFieldProspiintr0mapShift = 0
	RegisterProspiintr0mapFieldProspiintr0mapMask  = 0x1f
)

func (r *RegisterProspiintr0mapType) GetProspiintr0map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProspiintr0mapFieldProspiintr0mapMask) >> RegisterProspiintr0mapFieldProspiintr0mapShift)
}

func (r *RegisterProspiintr0mapType) SetProspiintr0map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProspiintr0mapFieldProspiintr0mapMask)|(uint32(value)<<RegisterProspiintr0mapFieldProspiintr0mapShift))
}

type RegisterProspiintr1mapType uint32

func (r *RegisterProspiintr1mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProspiintr1mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProspiintr1mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProspiintr1mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProspiintr1mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProspiintr1mapFieldProspiintr1mapShift = 0
	RegisterProspiintr1mapFieldProspiintr1mapMask  = 0x1f
)

func (r *RegisterProspiintr1mapType) GetProspiintr1map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProspiintr1mapFieldProspiintr1mapMask) >> RegisterProspiintr1mapFieldProspiintr1mapShift)
}

func (r *RegisterProspiintr1mapType) SetProspiintr1map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProspiintr1mapFieldProspiintr1mapMask)|(uint32(value)<<RegisterProspiintr1mapFieldProspiintr1mapShift))
}

type RegisterProspiintr2mapType uint32

func (r *RegisterProspiintr2mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProspiintr2mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProspiintr2mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProspiintr2mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProspiintr2mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProspiintr2mapFieldProspiintr2mapShift = 0
	RegisterProspiintr2mapFieldProspiintr2mapMask  = 0x1f
)

func (r *RegisterProspiintr2mapType) GetProspiintr2map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProspiintr2mapFieldProspiintr2mapMask) >> RegisterProspiintr2mapFieldProspiintr2mapShift)
}

func (r *RegisterProspiintr2mapType) SetProspiintr2map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProspiintr2mapFieldProspiintr2mapMask)|(uint32(value)<<RegisterProspiintr2mapFieldProspiintr2mapShift))
}

type RegisterProspiintr3mapType uint32

func (r *RegisterProspiintr3mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProspiintr3mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProspiintr3mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProspiintr3mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProspiintr3mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProspiintr3mapFieldProspiintr3mapShift = 0
	RegisterProspiintr3mapFieldProspiintr3mapMask  = 0x1f
)

func (r *RegisterProspiintr3mapType) GetProspiintr3map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProspiintr3mapFieldProspiintr3mapMask) >> RegisterProspiintr3mapFieldProspiintr3mapShift)
}

func (r *RegisterProspiintr3mapType) SetProspiintr3map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProspiintr3mapFieldProspiintr3mapMask)|(uint32(value)<<RegisterProspiintr3mapFieldProspiintr3mapShift))
}

type RegisterProi2s0intmapType uint32

func (r *RegisterProi2s0intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProi2s0intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProi2s0intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProi2s0intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProi2s0intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProi2s0intmapFieldProi2s0intmapShift = 0
	RegisterProi2s0intmapFieldProi2s0intmapMask  = 0x1f
)

func (r *RegisterProi2s0intmapType) GetProi2s0intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProi2s0intmapFieldProi2s0intmapMask) >> RegisterProi2s0intmapFieldProi2s0intmapShift)
}

func (r *RegisterProi2s0intmapType) SetProi2s0intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProi2s0intmapFieldProi2s0intmapMask)|(uint32(value)<<RegisterProi2s0intmapFieldProi2s0intmapShift))
}

type RegisterProi2s1intmapType uint32

func (r *RegisterProi2s1intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProi2s1intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProi2s1intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProi2s1intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProi2s1intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProi2s1intmapFieldProi2s1intmapShift = 0
	RegisterProi2s1intmapFieldProi2s1intmapMask  = 0x1f
)

func (r *RegisterProi2s1intmapType) GetProi2s1intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProi2s1intmapFieldProi2s1intmapMask) >> RegisterProi2s1intmapFieldProi2s1intmapShift)
}

func (r *RegisterProi2s1intmapType) SetProi2s1intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProi2s1intmapFieldProi2s1intmapMask)|(uint32(value)<<RegisterProi2s1intmapFieldProi2s1intmapShift))
}

type RegisterProuartintrmapType uint32

func (r *RegisterProuartintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProuartintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProuartintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProuartintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProuartintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProuartintrmapFieldProuartintrmapShift = 0
	RegisterProuartintrmapFieldProuartintrmapMask  = 0x1f
)

func (r *RegisterProuartintrmapType) GetProuartintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProuartintrmapFieldProuartintrmapMask) >> RegisterProuartintrmapFieldProuartintrmapShift)
}

func (r *RegisterProuartintrmapType) SetProuartintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProuartintrmapFieldProuartintrmapMask)|(uint32(value)<<RegisterProuartintrmapFieldProuartintrmapShift))
}

type RegisterProuart1intrmapType uint32

func (r *RegisterProuart1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProuart1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProuart1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProuart1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProuart1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProuart1intrmapFieldProuart1intrmapShift = 0
	RegisterProuart1intrmapFieldProuart1intrmapMask  = 0x1f
)

func (r *RegisterProuart1intrmapType) GetProuart1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProuart1intrmapFieldProuart1intrmapMask) >> RegisterProuart1intrmapFieldProuart1intrmapShift)
}

func (r *RegisterProuart1intrmapType) SetProuart1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProuart1intrmapFieldProuart1intrmapMask)|(uint32(value)<<RegisterProuart1intrmapFieldProuart1intrmapShift))
}

type RegisterProuart2intrmapType uint32

func (r *RegisterProuart2intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProuart2intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProuart2intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProuart2intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProuart2intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProuart2intrmapFieldProuart2intrmapShift = 0
	RegisterProuart2intrmapFieldProuart2intrmapMask  = 0x1f
)

func (r *RegisterProuart2intrmapType) GetProuart2intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProuart2intrmapFieldProuart2intrmapMask) >> RegisterProuart2intrmapFieldProuart2intrmapShift)
}

func (r *RegisterProuart2intrmapType) SetProuart2intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProuart2intrmapFieldProuart2intrmapMask)|(uint32(value)<<RegisterProuart2intrmapFieldProuart2intrmapShift))
}

type RegisterProsdiohostinterruptmapType uint32

func (r *RegisterProsdiohostinterruptmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProsdiohostinterruptmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProsdiohostinterruptmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProsdiohostinterruptmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProsdiohostinterruptmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProsdiohostinterruptmapFieldProsdiohostinterruptmapShift = 0
	RegisterProsdiohostinterruptmapFieldProsdiohostinterruptmapMask  = 0x1f
)

func (r *RegisterProsdiohostinterruptmapType) GetProsdiohostinterruptmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProsdiohostinterruptmapFieldProsdiohostinterruptmapMask) >> RegisterProsdiohostinterruptmapFieldProsdiohostinterruptmapShift)
}

func (r *RegisterProsdiohostinterruptmapType) SetProsdiohostinterruptmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProsdiohostinterruptmapFieldProsdiohostinterruptmapMask)|(uint32(value)<<RegisterProsdiohostinterruptmapFieldProsdiohostinterruptmapShift))
}

type RegisterProemacintmapType uint32

func (r *RegisterProemacintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProemacintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProemacintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProemacintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProemacintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProemacintmapFieldProemacintmapShift = 0
	RegisterProemacintmapFieldProemacintmapMask  = 0x1f
)

func (r *RegisterProemacintmapType) GetProemacintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProemacintmapFieldProemacintmapMask) >> RegisterProemacintmapFieldProemacintmapShift)
}

func (r *RegisterProemacintmapType) SetProemacintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProemacintmapFieldProemacintmapMask)|(uint32(value)<<RegisterProemacintmapFieldProemacintmapShift))
}

type RegisterPropwm0intrmapType uint32

func (r *RegisterPropwm0intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropwm0intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropwm0intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropwm0intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropwm0intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropwm0intrmapFieldPropwm0intrmapShift = 0
	RegisterPropwm0intrmapFieldPropwm0intrmapMask  = 0x1f
)

func (r *RegisterPropwm0intrmapType) GetPropwm0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropwm0intrmapFieldPropwm0intrmapMask) >> RegisterPropwm0intrmapFieldPropwm0intrmapShift)
}

func (r *RegisterPropwm0intrmapType) SetPropwm0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropwm0intrmapFieldPropwm0intrmapMask)|(uint32(value)<<RegisterPropwm0intrmapFieldPropwm0intrmapShift))
}

type RegisterPropwm1intrmapType uint32

func (r *RegisterPropwm1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropwm1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropwm1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropwm1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropwm1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropwm1intrmapFieldPropwm1intrmapShift = 0
	RegisterPropwm1intrmapFieldPropwm1intrmapMask  = 0x1f
)

func (r *RegisterPropwm1intrmapType) GetPropwm1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropwm1intrmapFieldPropwm1intrmapMask) >> RegisterPropwm1intrmapFieldPropwm1intrmapShift)
}

func (r *RegisterPropwm1intrmapType) SetPropwm1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropwm1intrmapFieldPropwm1intrmapMask)|(uint32(value)<<RegisterPropwm1intrmapFieldPropwm1intrmapShift))
}

type RegisterPropwm2intrmapType uint32

func (r *RegisterPropwm2intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropwm2intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropwm2intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropwm2intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropwm2intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropwm2intrmapFieldPropwm2intrmapShift = 0
	RegisterPropwm2intrmapFieldPropwm2intrmapMask  = 0x1f
)

func (r *RegisterPropwm2intrmapType) GetPropwm2intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropwm2intrmapFieldPropwm2intrmapMask) >> RegisterPropwm2intrmapFieldPropwm2intrmapShift)
}

func (r *RegisterPropwm2intrmapType) SetPropwm2intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropwm2intrmapFieldPropwm2intrmapMask)|(uint32(value)<<RegisterPropwm2intrmapFieldPropwm2intrmapShift))
}

type RegisterPropwm3intrmapType uint32

func (r *RegisterPropwm3intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropwm3intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropwm3intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropwm3intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropwm3intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropwm3intrmapFieldPropwm3intrmapShift = 0
	RegisterPropwm3intrmapFieldPropwm3intrmapMask  = 0x1f
)

func (r *RegisterPropwm3intrmapType) GetPropwm3intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropwm3intrmapFieldPropwm3intrmapMask) >> RegisterPropwm3intrmapFieldPropwm3intrmapShift)
}

func (r *RegisterPropwm3intrmapType) SetPropwm3intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropwm3intrmapFieldPropwm3intrmapMask)|(uint32(value)<<RegisterPropwm3intrmapFieldPropwm3intrmapShift))
}

type RegisterProledcintmapType uint32

func (r *RegisterProledcintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProledcintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProledcintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProledcintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProledcintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProledcintmapFieldProledcintmapShift = 0
	RegisterProledcintmapFieldProledcintmapMask  = 0x1f
)

func (r *RegisterProledcintmapType) GetProledcintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProledcintmapFieldProledcintmapMask) >> RegisterProledcintmapFieldProledcintmapShift)
}

func (r *RegisterProledcintmapType) SetProledcintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProledcintmapFieldProledcintmapMask)|(uint32(value)<<RegisterProledcintmapFieldProledcintmapShift))
}

type RegisterProefuseintmapType uint32

func (r *RegisterProefuseintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProefuseintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProefuseintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProefuseintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProefuseintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProefuseintmapFieldProefuseintmapShift = 0
	RegisterProefuseintmapFieldProefuseintmapMask  = 0x1f
)

func (r *RegisterProefuseintmapType) GetProefuseintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProefuseintmapFieldProefuseintmapMask) >> RegisterProefuseintmapFieldProefuseintmapShift)
}

func (r *RegisterProefuseintmapType) SetProefuseintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProefuseintmapFieldProefuseintmapMask)|(uint32(value)<<RegisterProefuseintmapFieldProefuseintmapShift))
}

type RegisterProcanintmapType uint32

func (r *RegisterProcanintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcanintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcanintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcanintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcanintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcanintmapFieldProcanintmapShift = 0
	RegisterProcanintmapFieldProcanintmapMask  = 0x1f
)

func (r *RegisterProcanintmapType) GetProcanintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcanintmapFieldProcanintmapMask) >> RegisterProcanintmapFieldProcanintmapShift)
}

func (r *RegisterProcanintmapType) SetProcanintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcanintmapFieldProcanintmapMask)|(uint32(value)<<RegisterProcanintmapFieldProcanintmapShift))
}

type RegisterPrortccoreintrmapType uint32

func (r *RegisterPrortccoreintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrortccoreintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrortccoreintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrortccoreintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrortccoreintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPrortccoreintrmapFieldPrortccoreintrmapShift = 0
	RegisterPrortccoreintrmapFieldPrortccoreintrmapMask  = 0x1f
)

func (r *RegisterPrortccoreintrmapType) GetPrortccoreintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrortccoreintrmapFieldPrortccoreintrmapMask) >> RegisterPrortccoreintrmapFieldPrortccoreintrmapShift)
}

func (r *RegisterPrortccoreintrmapType) SetPrortccoreintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrortccoreintrmapFieldPrortccoreintrmapMask)|(uint32(value)<<RegisterPrortccoreintrmapFieldPrortccoreintrmapShift))
}

type RegisterPrormtintrmapType uint32

func (r *RegisterPrormtintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrormtintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrormtintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrormtintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrormtintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPrormtintrmapFieldPrormtintrmapShift = 0
	RegisterPrormtintrmapFieldPrormtintrmapMask  = 0x1f
)

func (r *RegisterPrormtintrmapType) GetPrormtintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrormtintrmapFieldPrormtintrmapMask) >> RegisterPrormtintrmapFieldPrormtintrmapShift)
}

func (r *RegisterPrormtintrmapType) SetPrormtintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrormtintrmapFieldPrormtintrmapMask)|(uint32(value)<<RegisterPrormtintrmapFieldPrormtintrmapShift))
}

type RegisterPropcntintrmapType uint32

func (r *RegisterPropcntintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPropcntintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPropcntintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPropcntintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPropcntintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPropcntintrmapFieldPropcntintrmapShift = 0
	RegisterPropcntintrmapFieldPropcntintrmapMask  = 0x1f
)

func (r *RegisterPropcntintrmapType) GetPropcntintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPropcntintrmapFieldPropcntintrmapMask) >> RegisterPropcntintrmapFieldPropcntintrmapShift)
}

func (r *RegisterPropcntintrmapType) SetPropcntintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPropcntintrmapFieldPropcntintrmapMask)|(uint32(value)<<RegisterPropcntintrmapFieldPropcntintrmapShift))
}

type RegisterProi2cext0intrmapType uint32

func (r *RegisterProi2cext0intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProi2cext0intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProi2cext0intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProi2cext0intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProi2cext0intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProi2cext0intrmapFieldProi2cext0intrmapShift = 0
	RegisterProi2cext0intrmapFieldProi2cext0intrmapMask  = 0x1f
)

func (r *RegisterProi2cext0intrmapType) GetProi2cext0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProi2cext0intrmapFieldProi2cext0intrmapMask) >> RegisterProi2cext0intrmapFieldProi2cext0intrmapShift)
}

func (r *RegisterProi2cext0intrmapType) SetProi2cext0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProi2cext0intrmapFieldProi2cext0intrmapMask)|(uint32(value)<<RegisterProi2cext0intrmapFieldProi2cext0intrmapShift))
}

type RegisterProi2cext1intrmapType uint32

func (r *RegisterProi2cext1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProi2cext1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProi2cext1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProi2cext1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProi2cext1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProi2cext1intrmapFieldProi2cext1intrmapShift = 0
	RegisterProi2cext1intrmapFieldProi2cext1intrmapMask  = 0x1f
)

func (r *RegisterProi2cext1intrmapType) GetProi2cext1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProi2cext1intrmapFieldProi2cext1intrmapMask) >> RegisterProi2cext1intrmapFieldProi2cext1intrmapShift)
}

func (r *RegisterProi2cext1intrmapType) SetProi2cext1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProi2cext1intrmapFieldProi2cext1intrmapMask)|(uint32(value)<<RegisterProi2cext1intrmapFieldProi2cext1intrmapShift))
}

type RegisterProrsaintrmapType uint32

func (r *RegisterProrsaintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProrsaintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProrsaintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProrsaintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProrsaintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProrsaintrmapFieldProrsaintrmapShift = 0
	RegisterProrsaintrmapFieldProrsaintrmapMask  = 0x1f
)

func (r *RegisterProrsaintrmapType) GetProrsaintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProrsaintrmapFieldProrsaintrmapMask) >> RegisterProrsaintrmapFieldProrsaintrmapShift)
}

func (r *RegisterProrsaintrmapType) SetProrsaintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProrsaintrmapFieldProrsaintrmapMask)|(uint32(value)<<RegisterProrsaintrmapFieldProrsaintrmapShift))
}

type RegisterProspi1dmaintmapType uint32

func (r *RegisterProspi1dmaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProspi1dmaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProspi1dmaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProspi1dmaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProspi1dmaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProspi1dmaintmapFieldProspi1dmaintmapShift = 0
	RegisterProspi1dmaintmapFieldProspi1dmaintmapMask  = 0x1f
)

func (r *RegisterProspi1dmaintmapType) GetProspi1dmaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProspi1dmaintmapFieldProspi1dmaintmapMask) >> RegisterProspi1dmaintmapFieldProspi1dmaintmapShift)
}

func (r *RegisterProspi1dmaintmapType) SetProspi1dmaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProspi1dmaintmapFieldProspi1dmaintmapMask)|(uint32(value)<<RegisterProspi1dmaintmapFieldProspi1dmaintmapShift))
}

type RegisterProspi2dmaintmapType uint32

func (r *RegisterProspi2dmaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProspi2dmaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProspi2dmaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProspi2dmaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProspi2dmaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProspi2dmaintmapFieldProspi2dmaintmapShift = 0
	RegisterProspi2dmaintmapFieldProspi2dmaintmapMask  = 0x1f
)

func (r *RegisterProspi2dmaintmapType) GetProspi2dmaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProspi2dmaintmapFieldProspi2dmaintmapMask) >> RegisterProspi2dmaintmapFieldProspi2dmaintmapShift)
}

func (r *RegisterProspi2dmaintmapType) SetProspi2dmaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProspi2dmaintmapFieldProspi2dmaintmapMask)|(uint32(value)<<RegisterProspi2dmaintmapFieldProspi2dmaintmapShift))
}

type RegisterProspi3dmaintmapType uint32

func (r *RegisterProspi3dmaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProspi3dmaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProspi3dmaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProspi3dmaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProspi3dmaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProspi3dmaintmapFieldProspi3dmaintmapShift = 0
	RegisterProspi3dmaintmapFieldProspi3dmaintmapMask  = 0x1f
)

func (r *RegisterProspi3dmaintmapType) GetProspi3dmaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProspi3dmaintmapFieldProspi3dmaintmapMask) >> RegisterProspi3dmaintmapFieldProspi3dmaintmapShift)
}

func (r *RegisterProspi3dmaintmapType) SetProspi3dmaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProspi3dmaintmapFieldProspi3dmaintmapMask)|(uint32(value)<<RegisterProspi3dmaintmapFieldProspi3dmaintmapShift))
}

type RegisterProwdgintmapType uint32

func (r *RegisterProwdgintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProwdgintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProwdgintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProwdgintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProwdgintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProwdgintmapFieldProwdgintmapShift = 0
	RegisterProwdgintmapFieldProwdgintmapMask  = 0x1f
)

func (r *RegisterProwdgintmapType) GetProwdgintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProwdgintmapFieldProwdgintmapMask) >> RegisterProwdgintmapFieldProwdgintmapShift)
}

func (r *RegisterProwdgintmapType) SetProwdgintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProwdgintmapFieldProwdgintmapMask)|(uint32(value)<<RegisterProwdgintmapFieldProwdgintmapShift))
}

type RegisterProtimerint1mapType uint32

func (r *RegisterProtimerint1mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtimerint1mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtimerint1mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtimerint1mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtimerint1mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtimerint1mapFieldProtimerint1mapShift = 0
	RegisterProtimerint1mapFieldProtimerint1mapMask  = 0x1f
)

func (r *RegisterProtimerint1mapType) GetProtimerint1map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtimerint1mapFieldProtimerint1mapMask) >> RegisterProtimerint1mapFieldProtimerint1mapShift)
}

func (r *RegisterProtimerint1mapType) SetProtimerint1map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtimerint1mapFieldProtimerint1mapMask)|(uint32(value)<<RegisterProtimerint1mapFieldProtimerint1mapShift))
}

type RegisterProtimerint2mapType uint32

func (r *RegisterProtimerint2mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtimerint2mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtimerint2mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtimerint2mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtimerint2mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtimerint2mapFieldProtimerint2mapShift = 0
	RegisterProtimerint2mapFieldProtimerint2mapMask  = 0x1f
)

func (r *RegisterProtimerint2mapType) GetProtimerint2map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtimerint2mapFieldProtimerint2mapMask) >> RegisterProtimerint2mapFieldProtimerint2mapShift)
}

func (r *RegisterProtimerint2mapType) SetProtimerint2map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtimerint2mapFieldProtimerint2mapMask)|(uint32(value)<<RegisterProtimerint2mapFieldProtimerint2mapShift))
}

type RegisterProtgt0edgeintmapType uint32

func (r *RegisterProtgt0edgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtgt0edgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtgt0edgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtgt0edgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtgt0edgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtgt0edgeintmapFieldProtgt0edgeintmapShift = 0
	RegisterProtgt0edgeintmapFieldProtgt0edgeintmapMask  = 0x1f
)

func (r *RegisterProtgt0edgeintmapType) GetProtgt0edgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtgt0edgeintmapFieldProtgt0edgeintmapMask) >> RegisterProtgt0edgeintmapFieldProtgt0edgeintmapShift)
}

func (r *RegisterProtgt0edgeintmapType) SetProtgt0edgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtgt0edgeintmapFieldProtgt0edgeintmapMask)|(uint32(value)<<RegisterProtgt0edgeintmapFieldProtgt0edgeintmapShift))
}

type RegisterProtgt1edgeintmapType uint32

func (r *RegisterProtgt1edgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtgt1edgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtgt1edgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtgt1edgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtgt1edgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtgt1edgeintmapFieldProtgt1edgeintmapShift = 0
	RegisterProtgt1edgeintmapFieldProtgt1edgeintmapMask  = 0x1f
)

func (r *RegisterProtgt1edgeintmapType) GetProtgt1edgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtgt1edgeintmapFieldProtgt1edgeintmapMask) >> RegisterProtgt1edgeintmapFieldProtgt1edgeintmapShift)
}

func (r *RegisterProtgt1edgeintmapType) SetProtgt1edgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtgt1edgeintmapFieldProtgt1edgeintmapMask)|(uint32(value)<<RegisterProtgt1edgeintmapFieldProtgt1edgeintmapShift))
}

type RegisterProtgwdtedgeintmapType uint32

func (r *RegisterProtgwdtedgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtgwdtedgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtgwdtedgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtgwdtedgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtgwdtedgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtgwdtedgeintmapFieldProtgwdtedgeintmapShift = 0
	RegisterProtgwdtedgeintmapFieldProtgwdtedgeintmapMask  = 0x1f
)

func (r *RegisterProtgwdtedgeintmapType) GetProtgwdtedgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtgwdtedgeintmapFieldProtgwdtedgeintmapMask) >> RegisterProtgwdtedgeintmapFieldProtgwdtedgeintmapShift)
}

func (r *RegisterProtgwdtedgeintmapType) SetProtgwdtedgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtgwdtedgeintmapFieldProtgwdtedgeintmapMask)|(uint32(value)<<RegisterProtgwdtedgeintmapFieldProtgwdtedgeintmapShift))
}

type RegisterProtglactedgeintmapType uint32

func (r *RegisterProtglactedgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtglactedgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtglactedgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtglactedgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtglactedgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtglactedgeintmapFieldProtglactedgeintmapShift = 0
	RegisterProtglactedgeintmapFieldProtglactedgeintmapMask  = 0x1f
)

func (r *RegisterProtglactedgeintmapType) GetProtglactedgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtglactedgeintmapFieldProtglactedgeintmapMask) >> RegisterProtglactedgeintmapFieldProtglactedgeintmapShift)
}

func (r *RegisterProtglactedgeintmapType) SetProtglactedgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtglactedgeintmapFieldProtglactedgeintmapMask)|(uint32(value)<<RegisterProtglactedgeintmapFieldProtglactedgeintmapShift))
}

type RegisterProtg1t0edgeintmapType uint32

func (r *RegisterProtg1t0edgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtg1t0edgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtg1t0edgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtg1t0edgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtg1t0edgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtg1t0edgeintmapFieldProtg1t0edgeintmapShift = 0
	RegisterProtg1t0edgeintmapFieldProtg1t0edgeintmapMask  = 0x1f
)

func (r *RegisterProtg1t0edgeintmapType) GetProtg1t0edgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtg1t0edgeintmapFieldProtg1t0edgeintmapMask) >> RegisterProtg1t0edgeintmapFieldProtg1t0edgeintmapShift)
}

func (r *RegisterProtg1t0edgeintmapType) SetProtg1t0edgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtg1t0edgeintmapFieldProtg1t0edgeintmapMask)|(uint32(value)<<RegisterProtg1t0edgeintmapFieldProtg1t0edgeintmapShift))
}

type RegisterProtg1t1edgeintmapType uint32

func (r *RegisterProtg1t1edgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtg1t1edgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtg1t1edgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtg1t1edgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtg1t1edgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtg1t1edgeintmapFieldProtg1t1edgeintmapShift = 0
	RegisterProtg1t1edgeintmapFieldProtg1t1edgeintmapMask  = 0x1f
)

func (r *RegisterProtg1t1edgeintmapType) GetProtg1t1edgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtg1t1edgeintmapFieldProtg1t1edgeintmapMask) >> RegisterProtg1t1edgeintmapFieldProtg1t1edgeintmapShift)
}

func (r *RegisterProtg1t1edgeintmapType) SetProtg1t1edgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtg1t1edgeintmapFieldProtg1t1edgeintmapMask)|(uint32(value)<<RegisterProtg1t1edgeintmapFieldProtg1t1edgeintmapShift))
}

type RegisterProtg1wdtedgeintmapType uint32

func (r *RegisterProtg1wdtedgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtg1wdtedgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtg1wdtedgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtg1wdtedgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtg1wdtedgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtg1wdtedgeintmapFieldProtg1wdtedgeintmapShift = 0
	RegisterProtg1wdtedgeintmapFieldProtg1wdtedgeintmapMask  = 0x1f
)

func (r *RegisterProtg1wdtedgeintmapType) GetProtg1wdtedgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtg1wdtedgeintmapFieldProtg1wdtedgeintmapMask) >> RegisterProtg1wdtedgeintmapFieldProtg1wdtedgeintmapShift)
}

func (r *RegisterProtg1wdtedgeintmapType) SetProtg1wdtedgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtg1wdtedgeintmapFieldProtg1wdtedgeintmapMask)|(uint32(value)<<RegisterProtg1wdtedgeintmapFieldProtg1wdtedgeintmapShift))
}

type RegisterProtg1lactedgeintmapType uint32

func (r *RegisterProtg1lactedgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProtg1lactedgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProtg1lactedgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProtg1lactedgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProtg1lactedgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProtg1lactedgeintmapFieldProtg1lactedgeintmapShift = 0
	RegisterProtg1lactedgeintmapFieldProtg1lactedgeintmapMask  = 0x1f
)

func (r *RegisterProtg1lactedgeintmapType) GetProtg1lactedgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProtg1lactedgeintmapFieldProtg1lactedgeintmapMask) >> RegisterProtg1lactedgeintmapFieldProtg1lactedgeintmapShift)
}

func (r *RegisterProtg1lactedgeintmapType) SetProtg1lactedgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProtg1lactedgeintmapFieldProtg1lactedgeintmapMask)|(uint32(value)<<RegisterProtg1lactedgeintmapFieldProtg1lactedgeintmapShift))
}

type RegisterPrommuiaintmapType uint32

func (r *RegisterPrommuiaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrommuiaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrommuiaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrommuiaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrommuiaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPrommuiaintmapFieldPrommuiaintmapShift = 0
	RegisterPrommuiaintmapFieldPrommuiaintmapMask  = 0x1f
)

func (r *RegisterPrommuiaintmapType) GetPrommuiaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrommuiaintmapFieldPrommuiaintmapMask) >> RegisterPrommuiaintmapFieldPrommuiaintmapShift)
}

func (r *RegisterPrommuiaintmapType) SetPrommuiaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrommuiaintmapFieldPrommuiaintmapMask)|(uint32(value)<<RegisterPrommuiaintmapFieldPrommuiaintmapShift))
}

type RegisterPrompuiaintmapType uint32

func (r *RegisterPrompuiaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPrompuiaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPrompuiaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPrompuiaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPrompuiaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPrompuiaintmapFieldPrompuiaintmapShift = 0
	RegisterPrompuiaintmapFieldPrompuiaintmapMask  = 0x1f
)

func (r *RegisterPrompuiaintmapType) GetPrompuiaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterPrompuiaintmapFieldPrompuiaintmapMask) >> RegisterPrompuiaintmapFieldPrompuiaintmapShift)
}

func (r *RegisterPrompuiaintmapType) SetPrompuiaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPrompuiaintmapFieldPrompuiaintmapMask)|(uint32(value)<<RegisterPrompuiaintmapFieldPrompuiaintmapShift))
}

type RegisterProcacheiaintmapType uint32

func (r *RegisterProcacheiaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcacheiaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcacheiaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcacheiaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcacheiaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcacheiaintmapFieldProcacheiaintmapShift = 0
	RegisterProcacheiaintmapFieldProcacheiaintmapMask  = 0x1f
)

func (r *RegisterProcacheiaintmapType) GetProcacheiaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcacheiaintmapFieldProcacheiaintmapMask) >> RegisterProcacheiaintmapFieldProcacheiaintmapShift)
}

func (r *RegisterProcacheiaintmapType) SetProcacheiaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcacheiaintmapFieldProcacheiaintmapMask)|(uint32(value)<<RegisterProcacheiaintmapFieldProcacheiaintmapShift))
}

type RegisterAppmacintrmapType uint32

func (r *RegisterAppmacintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppmacintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppmacintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppmacintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppmacintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppmacintrmapFieldAppmacintrmapShift = 0
	RegisterAppmacintrmapFieldAppmacintrmapMask  = 0x1f
)

func (r *RegisterAppmacintrmapType) GetAppmacintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppmacintrmapFieldAppmacintrmapMask) >> RegisterAppmacintrmapFieldAppmacintrmapShift)
}

func (r *RegisterAppmacintrmapType) SetAppmacintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppmacintrmapFieldAppmacintrmapMask)|(uint32(value)<<RegisterAppmacintrmapFieldAppmacintrmapShift))
}

type RegisterAppmacnmimapType uint32

func (r *RegisterAppmacnmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppmacnmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppmacnmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppmacnmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppmacnmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppmacnmimapFieldAppmacnmimapShift = 0
	RegisterAppmacnmimapFieldAppmacnmimapMask  = 0x1f
)

func (r *RegisterAppmacnmimapType) GetAppmacnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppmacnmimapFieldAppmacnmimapMask) >> RegisterAppmacnmimapFieldAppmacnmimapShift)
}

func (r *RegisterAppmacnmimapType) SetAppmacnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppmacnmimapFieldAppmacnmimapMask)|(uint32(value)<<RegisterAppmacnmimapFieldAppmacnmimapShift))
}

type RegisterAppbbintmapType uint32

func (r *RegisterAppbbintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppbbintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppbbintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppbbintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppbbintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppbbintmapFieldAppbbintmapShift = 0
	RegisterAppbbintmapFieldAppbbintmapMask  = 0x1f
)

func (r *RegisterAppbbintmapType) GetAppbbintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppbbintmapFieldAppbbintmapMask) >> RegisterAppbbintmapFieldAppbbintmapShift)
}

func (r *RegisterAppbbintmapType) SetAppbbintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppbbintmapFieldAppbbintmapMask)|(uint32(value)<<RegisterAppbbintmapFieldAppbbintmapShift))
}

type RegisterAppbtmacintmapType uint32

func (r *RegisterAppbtmacintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppbtmacintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppbtmacintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppbtmacintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppbtmacintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppbtmacintmapFieldAppbtmacintmapShift = 0
	RegisterAppbtmacintmapFieldAppbtmacintmapMask  = 0x1f
)

func (r *RegisterAppbtmacintmapType) GetAppbtmacintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppbtmacintmapFieldAppbtmacintmapMask) >> RegisterAppbtmacintmapFieldAppbtmacintmapShift)
}

func (r *RegisterAppbtmacintmapType) SetAppbtmacintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppbtmacintmapFieldAppbtmacintmapMask)|(uint32(value)<<RegisterAppbtmacintmapFieldAppbtmacintmapShift))
}

type RegisterAppbtbbintmapType uint32

func (r *RegisterAppbtbbintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppbtbbintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppbtbbintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppbtbbintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppbtbbintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppbtbbintmapFieldAppbtbbintmapShift = 0
	RegisterAppbtbbintmapFieldAppbtbbintmapMask  = 0x1f
)

func (r *RegisterAppbtbbintmapType) GetAppbtbbintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppbtbbintmapFieldAppbtbbintmapMask) >> RegisterAppbtbbintmapFieldAppbtbbintmapShift)
}

func (r *RegisterAppbtbbintmapType) SetAppbtbbintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppbtbbintmapFieldAppbtbbintmapMask)|(uint32(value)<<RegisterAppbtbbintmapFieldAppbtbbintmapShift))
}

type RegisterAppbtbbnmimapType uint32

func (r *RegisterAppbtbbnmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppbtbbnmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppbtbbnmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppbtbbnmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppbtbbnmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppbtbbnmimapFieldAppbtbbnmimapShift = 0
	RegisterAppbtbbnmimapFieldAppbtbbnmimapMask  = 0x1f
)

func (r *RegisterAppbtbbnmimapType) GetAppbtbbnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppbtbbnmimapFieldAppbtbbnmimapMask) >> RegisterAppbtbbnmimapFieldAppbtbbnmimapShift)
}

func (r *RegisterAppbtbbnmimapType) SetAppbtbbnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppbtbbnmimapFieldAppbtbbnmimapMask)|(uint32(value)<<RegisterAppbtbbnmimapFieldAppbtbbnmimapShift))
}

type RegisterApprwbtirqmapType uint32

func (r *RegisterApprwbtirqmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApprwbtirqmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApprwbtirqmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApprwbtirqmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApprwbtirqmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApprwbtirqmapFieldApprwbtirqmapShift = 0
	RegisterApprwbtirqmapFieldApprwbtirqmapMask  = 0x1f
)

func (r *RegisterApprwbtirqmapType) GetApprwbtirqmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApprwbtirqmapFieldApprwbtirqmapMask) >> RegisterApprwbtirqmapFieldApprwbtirqmapShift)
}

func (r *RegisterApprwbtirqmapType) SetApprwbtirqmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApprwbtirqmapFieldApprwbtirqmapMask)|(uint32(value)<<RegisterApprwbtirqmapFieldApprwbtirqmapShift))
}

type RegisterApprwbleirqmapType uint32

func (r *RegisterApprwbleirqmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApprwbleirqmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApprwbleirqmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApprwbleirqmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApprwbleirqmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApprwbleirqmapFieldApprwbleirqmapShift = 0
	RegisterApprwbleirqmapFieldApprwbleirqmapMask  = 0x1f
)

func (r *RegisterApprwbleirqmapType) GetApprwbleirqmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApprwbleirqmapFieldApprwbleirqmapMask) >> RegisterApprwbleirqmapFieldApprwbleirqmapShift)
}

func (r *RegisterApprwbleirqmapType) SetApprwbleirqmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApprwbleirqmapFieldApprwbleirqmapMask)|(uint32(value)<<RegisterApprwbleirqmapFieldApprwbleirqmapShift))
}

type RegisterApprwbtnmimapType uint32

func (r *RegisterApprwbtnmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApprwbtnmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApprwbtnmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApprwbtnmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApprwbtnmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApprwbtnmimapFieldApprwbtnmimapShift = 0
	RegisterApprwbtnmimapFieldApprwbtnmimapMask  = 0x1f
)

func (r *RegisterApprwbtnmimapType) GetApprwbtnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApprwbtnmimapFieldApprwbtnmimapMask) >> RegisterApprwbtnmimapFieldApprwbtnmimapShift)
}

func (r *RegisterApprwbtnmimapType) SetApprwbtnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApprwbtnmimapFieldApprwbtnmimapMask)|(uint32(value)<<RegisterApprwbtnmimapFieldApprwbtnmimapShift))
}

type RegisterApprwblenmimapType uint32

func (r *RegisterApprwblenmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApprwblenmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApprwblenmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApprwblenmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApprwblenmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApprwblenmimapFieldApprwblenmimapShift = 0
	RegisterApprwblenmimapFieldApprwblenmimapMask  = 0x1f
)

func (r *RegisterApprwblenmimapType) GetApprwblenmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApprwblenmimapFieldApprwblenmimapMask) >> RegisterApprwblenmimapFieldApprwblenmimapShift)
}

func (r *RegisterApprwblenmimapType) SetApprwblenmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApprwblenmimapFieldApprwblenmimapMask)|(uint32(value)<<RegisterApprwblenmimapFieldApprwblenmimapShift))
}

type RegisterAppslc0intrmapType uint32

func (r *RegisterAppslc0intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppslc0intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppslc0intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppslc0intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppslc0intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppslc0intrmapFieldAppslc0intrmapShift = 0
	RegisterAppslc0intrmapFieldAppslc0intrmapMask  = 0x1f
)

func (r *RegisterAppslc0intrmapType) GetAppslc0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppslc0intrmapFieldAppslc0intrmapMask) >> RegisterAppslc0intrmapFieldAppslc0intrmapShift)
}

func (r *RegisterAppslc0intrmapType) SetAppslc0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppslc0intrmapFieldAppslc0intrmapMask)|(uint32(value)<<RegisterAppslc0intrmapFieldAppslc0intrmapShift))
}

type RegisterAppslc1intrmapType uint32

func (r *RegisterAppslc1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppslc1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppslc1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppslc1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppslc1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppslc1intrmapFieldAppslc1intrmapShift = 0
	RegisterAppslc1intrmapFieldAppslc1intrmapMask  = 0x1f
)

func (r *RegisterAppslc1intrmapType) GetAppslc1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppslc1intrmapFieldAppslc1intrmapMask) >> RegisterAppslc1intrmapFieldAppslc1intrmapShift)
}

func (r *RegisterAppslc1intrmapType) SetAppslc1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppslc1intrmapFieldAppslc1intrmapMask)|(uint32(value)<<RegisterAppslc1intrmapFieldAppslc1intrmapShift))
}

type RegisterAppuhci0intrmapType uint32

func (r *RegisterAppuhci0intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppuhci0intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppuhci0intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppuhci0intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppuhci0intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppuhci0intrmapFieldAppuhci0intrmapShift = 0
	RegisterAppuhci0intrmapFieldAppuhci0intrmapMask  = 0x1f
)

func (r *RegisterAppuhci0intrmapType) GetAppuhci0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppuhci0intrmapFieldAppuhci0intrmapMask) >> RegisterAppuhci0intrmapFieldAppuhci0intrmapShift)
}

func (r *RegisterAppuhci0intrmapType) SetAppuhci0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppuhci0intrmapFieldAppuhci0intrmapMask)|(uint32(value)<<RegisterAppuhci0intrmapFieldAppuhci0intrmapShift))
}

type RegisterAppuhci1intrmapType uint32

func (r *RegisterAppuhci1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppuhci1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppuhci1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppuhci1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppuhci1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppuhci1intrmapFieldAppuhci1intrmapShift = 0
	RegisterAppuhci1intrmapFieldAppuhci1intrmapMask  = 0x1f
)

func (r *RegisterAppuhci1intrmapType) GetAppuhci1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppuhci1intrmapFieldAppuhci1intrmapMask) >> RegisterAppuhci1intrmapFieldAppuhci1intrmapShift)
}

func (r *RegisterAppuhci1intrmapType) SetAppuhci1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppuhci1intrmapFieldAppuhci1intrmapMask)|(uint32(value)<<RegisterAppuhci1intrmapFieldAppuhci1intrmapShift))
}

type RegisterApptgt0levelintmapType uint32

func (r *RegisterApptgt0levelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptgt0levelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptgt0levelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptgt0levelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptgt0levelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptgt0levelintmapFieldApptgt0levelintmapShift = 0
	RegisterApptgt0levelintmapFieldApptgt0levelintmapMask  = 0x1f
)

func (r *RegisterApptgt0levelintmapType) GetApptgt0levelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptgt0levelintmapFieldApptgt0levelintmapMask) >> RegisterApptgt0levelintmapFieldApptgt0levelintmapShift)
}

func (r *RegisterApptgt0levelintmapType) SetApptgt0levelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptgt0levelintmapFieldApptgt0levelintmapMask)|(uint32(value)<<RegisterApptgt0levelintmapFieldApptgt0levelintmapShift))
}

type RegisterApptgt1levelintmapType uint32

func (r *RegisterApptgt1levelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptgt1levelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptgt1levelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptgt1levelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptgt1levelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptgt1levelintmapFieldApptgt1levelintmapShift = 0
	RegisterApptgt1levelintmapFieldApptgt1levelintmapMask  = 0x1f
)

func (r *RegisterApptgt1levelintmapType) GetApptgt1levelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptgt1levelintmapFieldApptgt1levelintmapMask) >> RegisterApptgt1levelintmapFieldApptgt1levelintmapShift)
}

func (r *RegisterApptgt1levelintmapType) SetApptgt1levelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptgt1levelintmapFieldApptgt1levelintmapMask)|(uint32(value)<<RegisterApptgt1levelintmapFieldApptgt1levelintmapShift))
}

type RegisterApptgwdtlevelintmapType uint32

func (r *RegisterApptgwdtlevelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptgwdtlevelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptgwdtlevelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptgwdtlevelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptgwdtlevelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptgwdtlevelintmapFieldApptgwdtlevelintmapShift = 0
	RegisterApptgwdtlevelintmapFieldApptgwdtlevelintmapMask  = 0x1f
)

func (r *RegisterApptgwdtlevelintmapType) GetApptgwdtlevelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptgwdtlevelintmapFieldApptgwdtlevelintmapMask) >> RegisterApptgwdtlevelintmapFieldApptgwdtlevelintmapShift)
}

func (r *RegisterApptgwdtlevelintmapType) SetApptgwdtlevelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptgwdtlevelintmapFieldApptgwdtlevelintmapMask)|(uint32(value)<<RegisterApptgwdtlevelintmapFieldApptgwdtlevelintmapShift))
}

type RegisterApptglactlevelintmapType uint32

func (r *RegisterApptglactlevelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptglactlevelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptglactlevelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptglactlevelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptglactlevelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptglactlevelintmapFieldApptglactlevelintmapShift = 0
	RegisterApptglactlevelintmapFieldApptglactlevelintmapMask  = 0x1f
)

func (r *RegisterApptglactlevelintmapType) GetApptglactlevelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptglactlevelintmapFieldApptglactlevelintmapMask) >> RegisterApptglactlevelintmapFieldApptglactlevelintmapShift)
}

func (r *RegisterApptglactlevelintmapType) SetApptglactlevelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptglactlevelintmapFieldApptglactlevelintmapMask)|(uint32(value)<<RegisterApptglactlevelintmapFieldApptglactlevelintmapShift))
}

type RegisterApptg1t0levelintmapType uint32

func (r *RegisterApptg1t0levelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptg1t0levelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptg1t0levelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptg1t0levelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptg1t0levelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptg1t0levelintmapFieldApptg1t0levelintmapShift = 0
	RegisterApptg1t0levelintmapFieldApptg1t0levelintmapMask  = 0x1f
)

func (r *RegisterApptg1t0levelintmapType) GetApptg1t0levelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptg1t0levelintmapFieldApptg1t0levelintmapMask) >> RegisterApptg1t0levelintmapFieldApptg1t0levelintmapShift)
}

func (r *RegisterApptg1t0levelintmapType) SetApptg1t0levelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptg1t0levelintmapFieldApptg1t0levelintmapMask)|(uint32(value)<<RegisterApptg1t0levelintmapFieldApptg1t0levelintmapShift))
}

type RegisterApptg1t1levelintmapType uint32

func (r *RegisterApptg1t1levelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptg1t1levelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptg1t1levelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptg1t1levelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptg1t1levelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptg1t1levelintmapFieldApptg1t1levelintmapShift = 0
	RegisterApptg1t1levelintmapFieldApptg1t1levelintmapMask  = 0x1f
)

func (r *RegisterApptg1t1levelintmapType) GetApptg1t1levelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptg1t1levelintmapFieldApptg1t1levelintmapMask) >> RegisterApptg1t1levelintmapFieldApptg1t1levelintmapShift)
}

func (r *RegisterApptg1t1levelintmapType) SetApptg1t1levelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptg1t1levelintmapFieldApptg1t1levelintmapMask)|(uint32(value)<<RegisterApptg1t1levelintmapFieldApptg1t1levelintmapShift))
}

type RegisterApptg1wdtlevelintmapType uint32

func (r *RegisterApptg1wdtlevelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptg1wdtlevelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptg1wdtlevelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptg1wdtlevelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptg1wdtlevelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptg1wdtlevelintmapFieldApptg1wdtlevelintmapShift = 0
	RegisterApptg1wdtlevelintmapFieldApptg1wdtlevelintmapMask  = 0x1f
)

func (r *RegisterApptg1wdtlevelintmapType) GetApptg1wdtlevelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptg1wdtlevelintmapFieldApptg1wdtlevelintmapMask) >> RegisterApptg1wdtlevelintmapFieldApptg1wdtlevelintmapShift)
}

func (r *RegisterApptg1wdtlevelintmapType) SetApptg1wdtlevelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptg1wdtlevelintmapFieldApptg1wdtlevelintmapMask)|(uint32(value)<<RegisterApptg1wdtlevelintmapFieldApptg1wdtlevelintmapShift))
}

type RegisterApptg1lactlevelintmapType uint32

func (r *RegisterApptg1lactlevelintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptg1lactlevelintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptg1lactlevelintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptg1lactlevelintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptg1lactlevelintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptg1lactlevelintmapFieldApptg1lactlevelintmapShift = 0
	RegisterApptg1lactlevelintmapFieldApptg1lactlevelintmapMask  = 0x1f
)

func (r *RegisterApptg1lactlevelintmapType) GetApptg1lactlevelintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptg1lactlevelintmapFieldApptg1lactlevelintmapMask) >> RegisterApptg1lactlevelintmapFieldApptg1lactlevelintmapShift)
}

func (r *RegisterApptg1lactlevelintmapType) SetApptg1lactlevelintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptg1lactlevelintmapFieldApptg1lactlevelintmapMask)|(uint32(value)<<RegisterApptg1lactlevelintmapFieldApptg1lactlevelintmapShift))
}

type RegisterAppgpiointerruptmapType uint32

func (r *RegisterAppgpiointerruptmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppgpiointerruptmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppgpiointerruptmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppgpiointerruptmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppgpiointerruptmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppgpiointerruptmapFieldAppgpiointerruptappmapShift = 0
	RegisterAppgpiointerruptmapFieldAppgpiointerruptappmapMask  = 0x1f
)

func (r *RegisterAppgpiointerruptmapType) GetAppgpiointerruptappmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppgpiointerruptmapFieldAppgpiointerruptappmapMask) >> RegisterAppgpiointerruptmapFieldAppgpiointerruptappmapShift)
}

func (r *RegisterAppgpiointerruptmapType) SetAppgpiointerruptappmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppgpiointerruptmapFieldAppgpiointerruptappmapMask)|(uint32(value)<<RegisterAppgpiointerruptmapFieldAppgpiointerruptappmapShift))
}

type RegisterAppgpiointerruptnmimapType uint32

func (r *RegisterAppgpiointerruptnmimapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppgpiointerruptnmimapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppgpiointerruptnmimapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppgpiointerruptnmimapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppgpiointerruptnmimapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppgpiointerruptnmimapFieldAppgpiointerruptappnmimapShift = 0
	RegisterAppgpiointerruptnmimapFieldAppgpiointerruptappnmimapMask  = 0x1f
)

func (r *RegisterAppgpiointerruptnmimapType) GetAppgpiointerruptappnmimap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppgpiointerruptnmimapFieldAppgpiointerruptappnmimapMask) >> RegisterAppgpiointerruptnmimapFieldAppgpiointerruptappnmimapShift)
}

func (r *RegisterAppgpiointerruptnmimapType) SetAppgpiointerruptappnmimap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppgpiointerruptnmimapFieldAppgpiointerruptappnmimapMask)|(uint32(value)<<RegisterAppgpiointerruptnmimapFieldAppgpiointerruptappnmimapShift))
}

type RegisterAppcpuintrfromcpu0mapType uint32

func (r *RegisterAppcpuintrfromcpu0mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpuintrfromcpu0mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpuintrfromcpu0mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpuintrfromcpu0mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpuintrfromcpu0mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpuintrfromcpu0mapFieldAppcpuintrfromcpu0mapShift = 0
	RegisterAppcpuintrfromcpu0mapFieldAppcpuintrfromcpu0mapMask  = 0x1f
)

func (r *RegisterAppcpuintrfromcpu0mapType) GetAppcpuintrfromcpu0map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcpuintrfromcpu0mapFieldAppcpuintrfromcpu0mapMask) >> RegisterAppcpuintrfromcpu0mapFieldAppcpuintrfromcpu0mapShift)
}

func (r *RegisterAppcpuintrfromcpu0mapType) SetAppcpuintrfromcpu0map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcpuintrfromcpu0mapFieldAppcpuintrfromcpu0mapMask)|(uint32(value)<<RegisterAppcpuintrfromcpu0mapFieldAppcpuintrfromcpu0mapShift))
}

type RegisterAppcpuintrfromcpu1mapType uint32

func (r *RegisterAppcpuintrfromcpu1mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpuintrfromcpu1mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpuintrfromcpu1mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpuintrfromcpu1mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpuintrfromcpu1mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpuintrfromcpu1mapFieldAppcpuintrfromcpu1mapShift = 0
	RegisterAppcpuintrfromcpu1mapFieldAppcpuintrfromcpu1mapMask  = 0x1f
)

func (r *RegisterAppcpuintrfromcpu1mapType) GetAppcpuintrfromcpu1map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcpuintrfromcpu1mapFieldAppcpuintrfromcpu1mapMask) >> RegisterAppcpuintrfromcpu1mapFieldAppcpuintrfromcpu1mapShift)
}

func (r *RegisterAppcpuintrfromcpu1mapType) SetAppcpuintrfromcpu1map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcpuintrfromcpu1mapFieldAppcpuintrfromcpu1mapMask)|(uint32(value)<<RegisterAppcpuintrfromcpu1mapFieldAppcpuintrfromcpu1mapShift))
}

type RegisterAppcpuintrfromcpu2mapType uint32

func (r *RegisterAppcpuintrfromcpu2mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpuintrfromcpu2mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpuintrfromcpu2mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpuintrfromcpu2mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpuintrfromcpu2mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpuintrfromcpu2mapFieldAppcpuintrfromcpu2mapShift = 0
	RegisterAppcpuintrfromcpu2mapFieldAppcpuintrfromcpu2mapMask  = 0x1f
)

func (r *RegisterAppcpuintrfromcpu2mapType) GetAppcpuintrfromcpu2map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcpuintrfromcpu2mapFieldAppcpuintrfromcpu2mapMask) >> RegisterAppcpuintrfromcpu2mapFieldAppcpuintrfromcpu2mapShift)
}

func (r *RegisterAppcpuintrfromcpu2mapType) SetAppcpuintrfromcpu2map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcpuintrfromcpu2mapFieldAppcpuintrfromcpu2mapMask)|(uint32(value)<<RegisterAppcpuintrfromcpu2mapFieldAppcpuintrfromcpu2mapShift))
}

type RegisterAppcpuintrfromcpu3mapType uint32

func (r *RegisterAppcpuintrfromcpu3mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpuintrfromcpu3mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpuintrfromcpu3mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpuintrfromcpu3mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpuintrfromcpu3mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpuintrfromcpu3mapFieldAppcpuintrfromcpu3mapShift = 0
	RegisterAppcpuintrfromcpu3mapFieldAppcpuintrfromcpu3mapMask  = 0x1f
)

func (r *RegisterAppcpuintrfromcpu3mapType) GetAppcpuintrfromcpu3map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcpuintrfromcpu3mapFieldAppcpuintrfromcpu3mapMask) >> RegisterAppcpuintrfromcpu3mapFieldAppcpuintrfromcpu3mapShift)
}

func (r *RegisterAppcpuintrfromcpu3mapType) SetAppcpuintrfromcpu3map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcpuintrfromcpu3mapFieldAppcpuintrfromcpu3mapMask)|(uint32(value)<<RegisterAppcpuintrfromcpu3mapFieldAppcpuintrfromcpu3mapShift))
}

type RegisterAppspiintr0mapType uint32

func (r *RegisterAppspiintr0mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppspiintr0mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppspiintr0mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppspiintr0mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppspiintr0mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppspiintr0mapFieldAppspiintr0mapShift = 0
	RegisterAppspiintr0mapFieldAppspiintr0mapMask  = 0x1f
)

func (r *RegisterAppspiintr0mapType) GetAppspiintr0map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppspiintr0mapFieldAppspiintr0mapMask) >> RegisterAppspiintr0mapFieldAppspiintr0mapShift)
}

func (r *RegisterAppspiintr0mapType) SetAppspiintr0map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppspiintr0mapFieldAppspiintr0mapMask)|(uint32(value)<<RegisterAppspiintr0mapFieldAppspiintr0mapShift))
}

type RegisterAppspiintr1mapType uint32

func (r *RegisterAppspiintr1mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppspiintr1mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppspiintr1mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppspiintr1mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppspiintr1mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppspiintr1mapFieldAppspiintr1mapShift = 0
	RegisterAppspiintr1mapFieldAppspiintr1mapMask  = 0x1f
)

func (r *RegisterAppspiintr1mapType) GetAppspiintr1map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppspiintr1mapFieldAppspiintr1mapMask) >> RegisterAppspiintr1mapFieldAppspiintr1mapShift)
}

func (r *RegisterAppspiintr1mapType) SetAppspiintr1map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppspiintr1mapFieldAppspiintr1mapMask)|(uint32(value)<<RegisterAppspiintr1mapFieldAppspiintr1mapShift))
}

type RegisterAppspiintr2mapType uint32

func (r *RegisterAppspiintr2mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppspiintr2mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppspiintr2mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppspiintr2mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppspiintr2mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppspiintr2mapFieldAppspiintr2mapShift = 0
	RegisterAppspiintr2mapFieldAppspiintr2mapMask  = 0x1f
)

func (r *RegisterAppspiintr2mapType) GetAppspiintr2map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppspiintr2mapFieldAppspiintr2mapMask) >> RegisterAppspiintr2mapFieldAppspiintr2mapShift)
}

func (r *RegisterAppspiintr2mapType) SetAppspiintr2map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppspiintr2mapFieldAppspiintr2mapMask)|(uint32(value)<<RegisterAppspiintr2mapFieldAppspiintr2mapShift))
}

type RegisterAppspiintr3mapType uint32

func (r *RegisterAppspiintr3mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppspiintr3mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppspiintr3mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppspiintr3mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppspiintr3mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppspiintr3mapFieldAppspiintr3mapShift = 0
	RegisterAppspiintr3mapFieldAppspiintr3mapMask  = 0x1f
)

func (r *RegisterAppspiintr3mapType) GetAppspiintr3map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppspiintr3mapFieldAppspiintr3mapMask) >> RegisterAppspiintr3mapFieldAppspiintr3mapShift)
}

func (r *RegisterAppspiintr3mapType) SetAppspiintr3map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppspiintr3mapFieldAppspiintr3mapMask)|(uint32(value)<<RegisterAppspiintr3mapFieldAppspiintr3mapShift))
}

type RegisterAppi2s0intmapType uint32

func (r *RegisterAppi2s0intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppi2s0intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppi2s0intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppi2s0intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppi2s0intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppi2s0intmapFieldAppi2s0intmapShift = 0
	RegisterAppi2s0intmapFieldAppi2s0intmapMask  = 0x1f
)

func (r *RegisterAppi2s0intmapType) GetAppi2s0intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppi2s0intmapFieldAppi2s0intmapMask) >> RegisterAppi2s0intmapFieldAppi2s0intmapShift)
}

func (r *RegisterAppi2s0intmapType) SetAppi2s0intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppi2s0intmapFieldAppi2s0intmapMask)|(uint32(value)<<RegisterAppi2s0intmapFieldAppi2s0intmapShift))
}

type RegisterAppi2s1intmapType uint32

func (r *RegisterAppi2s1intmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppi2s1intmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppi2s1intmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppi2s1intmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppi2s1intmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppi2s1intmapFieldAppi2s1intmapShift = 0
	RegisterAppi2s1intmapFieldAppi2s1intmapMask  = 0x1f
)

func (r *RegisterAppi2s1intmapType) GetAppi2s1intmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppi2s1intmapFieldAppi2s1intmapMask) >> RegisterAppi2s1intmapFieldAppi2s1intmapShift)
}

func (r *RegisterAppi2s1intmapType) SetAppi2s1intmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppi2s1intmapFieldAppi2s1intmapMask)|(uint32(value)<<RegisterAppi2s1intmapFieldAppi2s1intmapShift))
}

type RegisterAppuartintrmapType uint32

func (r *RegisterAppuartintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppuartintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppuartintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppuartintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppuartintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppuartintrmapFieldAppuartintrmapShift = 0
	RegisterAppuartintrmapFieldAppuartintrmapMask  = 0x1f
)

func (r *RegisterAppuartintrmapType) GetAppuartintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppuartintrmapFieldAppuartintrmapMask) >> RegisterAppuartintrmapFieldAppuartintrmapShift)
}

func (r *RegisterAppuartintrmapType) SetAppuartintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppuartintrmapFieldAppuartintrmapMask)|(uint32(value)<<RegisterAppuartintrmapFieldAppuartintrmapShift))
}

type RegisterAppuart1intrmapType uint32

func (r *RegisterAppuart1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppuart1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppuart1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppuart1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppuart1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppuart1intrmapFieldAppuart1intrmapShift = 0
	RegisterAppuart1intrmapFieldAppuart1intrmapMask  = 0x1f
)

func (r *RegisterAppuart1intrmapType) GetAppuart1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppuart1intrmapFieldAppuart1intrmapMask) >> RegisterAppuart1intrmapFieldAppuart1intrmapShift)
}

func (r *RegisterAppuart1intrmapType) SetAppuart1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppuart1intrmapFieldAppuart1intrmapMask)|(uint32(value)<<RegisterAppuart1intrmapFieldAppuart1intrmapShift))
}

type RegisterAppuart2intrmapType uint32

func (r *RegisterAppuart2intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppuart2intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppuart2intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppuart2intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppuart2intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppuart2intrmapFieldAppuart2intrmapShift = 0
	RegisterAppuart2intrmapFieldAppuart2intrmapMask  = 0x1f
)

func (r *RegisterAppuart2intrmapType) GetAppuart2intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppuart2intrmapFieldAppuart2intrmapMask) >> RegisterAppuart2intrmapFieldAppuart2intrmapShift)
}

func (r *RegisterAppuart2intrmapType) SetAppuart2intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppuart2intrmapFieldAppuart2intrmapMask)|(uint32(value)<<RegisterAppuart2intrmapFieldAppuart2intrmapShift))
}

type RegisterAppsdiohostinterruptmapType uint32

func (r *RegisterAppsdiohostinterruptmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppsdiohostinterruptmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppsdiohostinterruptmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppsdiohostinterruptmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppsdiohostinterruptmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppsdiohostinterruptmapFieldAppsdiohostinterruptmapShift = 0
	RegisterAppsdiohostinterruptmapFieldAppsdiohostinterruptmapMask  = 0x1f
)

func (r *RegisterAppsdiohostinterruptmapType) GetAppsdiohostinterruptmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppsdiohostinterruptmapFieldAppsdiohostinterruptmapMask) >> RegisterAppsdiohostinterruptmapFieldAppsdiohostinterruptmapShift)
}

func (r *RegisterAppsdiohostinterruptmapType) SetAppsdiohostinterruptmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppsdiohostinterruptmapFieldAppsdiohostinterruptmapMask)|(uint32(value)<<RegisterAppsdiohostinterruptmapFieldAppsdiohostinterruptmapShift))
}

type RegisterAppemacintmapType uint32

func (r *RegisterAppemacintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppemacintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppemacintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppemacintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppemacintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppemacintmapFieldAppemacintmapShift = 0
	RegisterAppemacintmapFieldAppemacintmapMask  = 0x1f
)

func (r *RegisterAppemacintmapType) GetAppemacintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppemacintmapFieldAppemacintmapMask) >> RegisterAppemacintmapFieldAppemacintmapShift)
}

func (r *RegisterAppemacintmapType) SetAppemacintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppemacintmapFieldAppemacintmapMask)|(uint32(value)<<RegisterAppemacintmapFieldAppemacintmapShift))
}

type RegisterApppwm0intrmapType uint32

func (r *RegisterApppwm0intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApppwm0intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApppwm0intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApppwm0intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApppwm0intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApppwm0intrmapFieldApppwm0intrmapShift = 0
	RegisterApppwm0intrmapFieldApppwm0intrmapMask  = 0x1f
)

func (r *RegisterApppwm0intrmapType) GetApppwm0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApppwm0intrmapFieldApppwm0intrmapMask) >> RegisterApppwm0intrmapFieldApppwm0intrmapShift)
}

func (r *RegisterApppwm0intrmapType) SetApppwm0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApppwm0intrmapFieldApppwm0intrmapMask)|(uint32(value)<<RegisterApppwm0intrmapFieldApppwm0intrmapShift))
}

type RegisterApppwm1intrmapType uint32

func (r *RegisterApppwm1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApppwm1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApppwm1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApppwm1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApppwm1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApppwm1intrmapFieldApppwm1intrmapShift = 0
	RegisterApppwm1intrmapFieldApppwm1intrmapMask  = 0x1f
)

func (r *RegisterApppwm1intrmapType) GetApppwm1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApppwm1intrmapFieldApppwm1intrmapMask) >> RegisterApppwm1intrmapFieldApppwm1intrmapShift)
}

func (r *RegisterApppwm1intrmapType) SetApppwm1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApppwm1intrmapFieldApppwm1intrmapMask)|(uint32(value)<<RegisterApppwm1intrmapFieldApppwm1intrmapShift))
}

type RegisterApppwm2intrmapType uint32

func (r *RegisterApppwm2intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApppwm2intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApppwm2intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApppwm2intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApppwm2intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApppwm2intrmapFieldApppwm2intrmapShift = 0
	RegisterApppwm2intrmapFieldApppwm2intrmapMask  = 0x1f
)

func (r *RegisterApppwm2intrmapType) GetApppwm2intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApppwm2intrmapFieldApppwm2intrmapMask) >> RegisterApppwm2intrmapFieldApppwm2intrmapShift)
}

func (r *RegisterApppwm2intrmapType) SetApppwm2intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApppwm2intrmapFieldApppwm2intrmapMask)|(uint32(value)<<RegisterApppwm2intrmapFieldApppwm2intrmapShift))
}

type RegisterApppwm3intrmapType uint32

func (r *RegisterApppwm3intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApppwm3intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApppwm3intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApppwm3intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApppwm3intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApppwm3intrmapFieldApppwm3intrmapShift = 0
	RegisterApppwm3intrmapFieldApppwm3intrmapMask  = 0x1f
)

func (r *RegisterApppwm3intrmapType) GetApppwm3intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApppwm3intrmapFieldApppwm3intrmapMask) >> RegisterApppwm3intrmapFieldApppwm3intrmapShift)
}

func (r *RegisterApppwm3intrmapType) SetApppwm3intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApppwm3intrmapFieldApppwm3intrmapMask)|(uint32(value)<<RegisterApppwm3intrmapFieldApppwm3intrmapShift))
}

type RegisterAppledcintmapType uint32

func (r *RegisterAppledcintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppledcintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppledcintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppledcintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppledcintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppledcintmapFieldAppledcintmapShift = 0
	RegisterAppledcintmapFieldAppledcintmapMask  = 0x1f
)

func (r *RegisterAppledcintmapType) GetAppledcintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppledcintmapFieldAppledcintmapMask) >> RegisterAppledcintmapFieldAppledcintmapShift)
}

func (r *RegisterAppledcintmapType) SetAppledcintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppledcintmapFieldAppledcintmapMask)|(uint32(value)<<RegisterAppledcintmapFieldAppledcintmapShift))
}

type RegisterAppefuseintmapType uint32

func (r *RegisterAppefuseintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppefuseintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppefuseintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppefuseintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppefuseintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppefuseintmapFieldAppefuseintmapShift = 0
	RegisterAppefuseintmapFieldAppefuseintmapMask  = 0x1f
)

func (r *RegisterAppefuseintmapType) GetAppefuseintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppefuseintmapFieldAppefuseintmapMask) >> RegisterAppefuseintmapFieldAppefuseintmapShift)
}

func (r *RegisterAppefuseintmapType) SetAppefuseintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppefuseintmapFieldAppefuseintmapMask)|(uint32(value)<<RegisterAppefuseintmapFieldAppefuseintmapShift))
}

type RegisterAppcanintmapType uint32

func (r *RegisterAppcanintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcanintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcanintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcanintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcanintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcanintmapFieldAppcanintmapShift = 0
	RegisterAppcanintmapFieldAppcanintmapMask  = 0x1f
)

func (r *RegisterAppcanintmapType) GetAppcanintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcanintmapFieldAppcanintmapMask) >> RegisterAppcanintmapFieldAppcanintmapShift)
}

func (r *RegisterAppcanintmapType) SetAppcanintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcanintmapFieldAppcanintmapMask)|(uint32(value)<<RegisterAppcanintmapFieldAppcanintmapShift))
}

type RegisterApprtccoreintrmapType uint32

func (r *RegisterApprtccoreintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApprtccoreintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApprtccoreintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApprtccoreintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApprtccoreintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApprtccoreintrmapFieldApprtccoreintrmapShift = 0
	RegisterApprtccoreintrmapFieldApprtccoreintrmapMask  = 0x1f
)

func (r *RegisterApprtccoreintrmapType) GetApprtccoreintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApprtccoreintrmapFieldApprtccoreintrmapMask) >> RegisterApprtccoreintrmapFieldApprtccoreintrmapShift)
}

func (r *RegisterApprtccoreintrmapType) SetApprtccoreintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApprtccoreintrmapFieldApprtccoreintrmapMask)|(uint32(value)<<RegisterApprtccoreintrmapFieldApprtccoreintrmapShift))
}

type RegisterApprmtintrmapType uint32

func (r *RegisterApprmtintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApprmtintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApprmtintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApprmtintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApprmtintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApprmtintrmapFieldApprmtintrmapShift = 0
	RegisterApprmtintrmapFieldApprmtintrmapMask  = 0x1f
)

func (r *RegisterApprmtintrmapType) GetApprmtintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApprmtintrmapFieldApprmtintrmapMask) >> RegisterApprmtintrmapFieldApprmtintrmapShift)
}

func (r *RegisterApprmtintrmapType) SetApprmtintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApprmtintrmapFieldApprmtintrmapMask)|(uint32(value)<<RegisterApprmtintrmapFieldApprmtintrmapShift))
}

type RegisterApppcntintrmapType uint32

func (r *RegisterApppcntintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApppcntintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApppcntintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApppcntintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApppcntintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApppcntintrmapFieldApppcntintrmapShift = 0
	RegisterApppcntintrmapFieldApppcntintrmapMask  = 0x1f
)

func (r *RegisterApppcntintrmapType) GetApppcntintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApppcntintrmapFieldApppcntintrmapMask) >> RegisterApppcntintrmapFieldApppcntintrmapShift)
}

func (r *RegisterApppcntintrmapType) SetApppcntintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApppcntintrmapFieldApppcntintrmapMask)|(uint32(value)<<RegisterApppcntintrmapFieldApppcntintrmapShift))
}

type RegisterAppi2cext0intrmapType uint32

func (r *RegisterAppi2cext0intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppi2cext0intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppi2cext0intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppi2cext0intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppi2cext0intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppi2cext0intrmapFieldAppi2cext0intrmapShift = 0
	RegisterAppi2cext0intrmapFieldAppi2cext0intrmapMask  = 0x1f
)

func (r *RegisterAppi2cext0intrmapType) GetAppi2cext0intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppi2cext0intrmapFieldAppi2cext0intrmapMask) >> RegisterAppi2cext0intrmapFieldAppi2cext0intrmapShift)
}

func (r *RegisterAppi2cext0intrmapType) SetAppi2cext0intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppi2cext0intrmapFieldAppi2cext0intrmapMask)|(uint32(value)<<RegisterAppi2cext0intrmapFieldAppi2cext0intrmapShift))
}

type RegisterAppi2cext1intrmapType uint32

func (r *RegisterAppi2cext1intrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppi2cext1intrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppi2cext1intrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppi2cext1intrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppi2cext1intrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppi2cext1intrmapFieldAppi2cext1intrmapShift = 0
	RegisterAppi2cext1intrmapFieldAppi2cext1intrmapMask  = 0x1f
)

func (r *RegisterAppi2cext1intrmapType) GetAppi2cext1intrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppi2cext1intrmapFieldAppi2cext1intrmapMask) >> RegisterAppi2cext1intrmapFieldAppi2cext1intrmapShift)
}

func (r *RegisterAppi2cext1intrmapType) SetAppi2cext1intrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppi2cext1intrmapFieldAppi2cext1intrmapMask)|(uint32(value)<<RegisterAppi2cext1intrmapFieldAppi2cext1intrmapShift))
}

type RegisterApprsaintrmapType uint32

func (r *RegisterApprsaintrmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApprsaintrmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApprsaintrmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApprsaintrmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApprsaintrmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApprsaintrmapFieldApprsaintrmapShift = 0
	RegisterApprsaintrmapFieldApprsaintrmapMask  = 0x1f
)

func (r *RegisterApprsaintrmapType) GetApprsaintrmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApprsaintrmapFieldApprsaintrmapMask) >> RegisterApprsaintrmapFieldApprsaintrmapShift)
}

func (r *RegisterApprsaintrmapType) SetApprsaintrmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApprsaintrmapFieldApprsaintrmapMask)|(uint32(value)<<RegisterApprsaintrmapFieldApprsaintrmapShift))
}

type RegisterAppspi1dmaintmapType uint32

func (r *RegisterAppspi1dmaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppspi1dmaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppspi1dmaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppspi1dmaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppspi1dmaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppspi1dmaintmapFieldAppspi1dmaintmapShift = 0
	RegisterAppspi1dmaintmapFieldAppspi1dmaintmapMask  = 0x1f
)

func (r *RegisterAppspi1dmaintmapType) GetAppspi1dmaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppspi1dmaintmapFieldAppspi1dmaintmapMask) >> RegisterAppspi1dmaintmapFieldAppspi1dmaintmapShift)
}

func (r *RegisterAppspi1dmaintmapType) SetAppspi1dmaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppspi1dmaintmapFieldAppspi1dmaintmapMask)|(uint32(value)<<RegisterAppspi1dmaintmapFieldAppspi1dmaintmapShift))
}

type RegisterAppspi2dmaintmapType uint32

func (r *RegisterAppspi2dmaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppspi2dmaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppspi2dmaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppspi2dmaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppspi2dmaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppspi2dmaintmapFieldAppspi2dmaintmapShift = 0
	RegisterAppspi2dmaintmapFieldAppspi2dmaintmapMask  = 0x1f
)

func (r *RegisterAppspi2dmaintmapType) GetAppspi2dmaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppspi2dmaintmapFieldAppspi2dmaintmapMask) >> RegisterAppspi2dmaintmapFieldAppspi2dmaintmapShift)
}

func (r *RegisterAppspi2dmaintmapType) SetAppspi2dmaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppspi2dmaintmapFieldAppspi2dmaintmapMask)|(uint32(value)<<RegisterAppspi2dmaintmapFieldAppspi2dmaintmapShift))
}

type RegisterAppspi3dmaintmapType uint32

func (r *RegisterAppspi3dmaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppspi3dmaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppspi3dmaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppspi3dmaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppspi3dmaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppspi3dmaintmapFieldAppspi3dmaintmapShift = 0
	RegisterAppspi3dmaintmapFieldAppspi3dmaintmapMask  = 0x1f
)

func (r *RegisterAppspi3dmaintmapType) GetAppspi3dmaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppspi3dmaintmapFieldAppspi3dmaintmapMask) >> RegisterAppspi3dmaintmapFieldAppspi3dmaintmapShift)
}

func (r *RegisterAppspi3dmaintmapType) SetAppspi3dmaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppspi3dmaintmapFieldAppspi3dmaintmapMask)|(uint32(value)<<RegisterAppspi3dmaintmapFieldAppspi3dmaintmapShift))
}

type RegisterAppwdgintmapType uint32

func (r *RegisterAppwdgintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppwdgintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppwdgintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppwdgintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppwdgintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppwdgintmapFieldAppwdgintmapShift = 0
	RegisterAppwdgintmapFieldAppwdgintmapMask  = 0x1f
)

func (r *RegisterAppwdgintmapType) GetAppwdgintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppwdgintmapFieldAppwdgintmapMask) >> RegisterAppwdgintmapFieldAppwdgintmapShift)
}

func (r *RegisterAppwdgintmapType) SetAppwdgintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppwdgintmapFieldAppwdgintmapMask)|(uint32(value)<<RegisterAppwdgintmapFieldAppwdgintmapShift))
}

type RegisterApptimerint1mapType uint32

func (r *RegisterApptimerint1mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptimerint1mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptimerint1mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptimerint1mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptimerint1mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptimerint1mapFieldApptimerint1mapShift = 0
	RegisterApptimerint1mapFieldApptimerint1mapMask  = 0x1f
)

func (r *RegisterApptimerint1mapType) GetApptimerint1map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptimerint1mapFieldApptimerint1mapMask) >> RegisterApptimerint1mapFieldApptimerint1mapShift)
}

func (r *RegisterApptimerint1mapType) SetApptimerint1map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptimerint1mapFieldApptimerint1mapMask)|(uint32(value)<<RegisterApptimerint1mapFieldApptimerint1mapShift))
}

type RegisterApptimerint2mapType uint32

func (r *RegisterApptimerint2mapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptimerint2mapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptimerint2mapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptimerint2mapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptimerint2mapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptimerint2mapFieldApptimerint2mapShift = 0
	RegisterApptimerint2mapFieldApptimerint2mapMask  = 0x1f
)

func (r *RegisterApptimerint2mapType) GetApptimerint2map() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptimerint2mapFieldApptimerint2mapMask) >> RegisterApptimerint2mapFieldApptimerint2mapShift)
}

func (r *RegisterApptimerint2mapType) SetApptimerint2map(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptimerint2mapFieldApptimerint2mapMask)|(uint32(value)<<RegisterApptimerint2mapFieldApptimerint2mapShift))
}

type RegisterApptgt0edgeintmapType uint32

func (r *RegisterApptgt0edgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptgt0edgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptgt0edgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptgt0edgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptgt0edgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptgt0edgeintmapFieldApptgt0edgeintmapShift = 0
	RegisterApptgt0edgeintmapFieldApptgt0edgeintmapMask  = 0x1f
)

func (r *RegisterApptgt0edgeintmapType) GetApptgt0edgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptgt0edgeintmapFieldApptgt0edgeintmapMask) >> RegisterApptgt0edgeintmapFieldApptgt0edgeintmapShift)
}

func (r *RegisterApptgt0edgeintmapType) SetApptgt0edgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptgt0edgeintmapFieldApptgt0edgeintmapMask)|(uint32(value)<<RegisterApptgt0edgeintmapFieldApptgt0edgeintmapShift))
}

type RegisterApptgt1edgeintmapType uint32

func (r *RegisterApptgt1edgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptgt1edgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptgt1edgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptgt1edgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptgt1edgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptgt1edgeintmapFieldApptgt1edgeintmapShift = 0
	RegisterApptgt1edgeintmapFieldApptgt1edgeintmapMask  = 0x1f
)

func (r *RegisterApptgt1edgeintmapType) GetApptgt1edgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptgt1edgeintmapFieldApptgt1edgeintmapMask) >> RegisterApptgt1edgeintmapFieldApptgt1edgeintmapShift)
}

func (r *RegisterApptgt1edgeintmapType) SetApptgt1edgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptgt1edgeintmapFieldApptgt1edgeintmapMask)|(uint32(value)<<RegisterApptgt1edgeintmapFieldApptgt1edgeintmapShift))
}

type RegisterApptgwdtedgeintmapType uint32

func (r *RegisterApptgwdtedgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptgwdtedgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptgwdtedgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptgwdtedgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptgwdtedgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptgwdtedgeintmapFieldApptgwdtedgeintmapShift = 0
	RegisterApptgwdtedgeintmapFieldApptgwdtedgeintmapMask  = 0x1f
)

func (r *RegisterApptgwdtedgeintmapType) GetApptgwdtedgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptgwdtedgeintmapFieldApptgwdtedgeintmapMask) >> RegisterApptgwdtedgeintmapFieldApptgwdtedgeintmapShift)
}

func (r *RegisterApptgwdtedgeintmapType) SetApptgwdtedgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptgwdtedgeintmapFieldApptgwdtedgeintmapMask)|(uint32(value)<<RegisterApptgwdtedgeintmapFieldApptgwdtedgeintmapShift))
}

type RegisterApptglactedgeintmapType uint32

func (r *RegisterApptglactedgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptglactedgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptglactedgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptglactedgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptglactedgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptglactedgeintmapFieldApptglactedgeintmapShift = 0
	RegisterApptglactedgeintmapFieldApptglactedgeintmapMask  = 0x1f
)

func (r *RegisterApptglactedgeintmapType) GetApptglactedgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptglactedgeintmapFieldApptglactedgeintmapMask) >> RegisterApptglactedgeintmapFieldApptglactedgeintmapShift)
}

func (r *RegisterApptglactedgeintmapType) SetApptglactedgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptglactedgeintmapFieldApptglactedgeintmapMask)|(uint32(value)<<RegisterApptglactedgeintmapFieldApptglactedgeintmapShift))
}

type RegisterApptg1t0edgeintmapType uint32

func (r *RegisterApptg1t0edgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptg1t0edgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptg1t0edgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptg1t0edgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptg1t0edgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptg1t0edgeintmapFieldApptg1t0edgeintmapShift = 0
	RegisterApptg1t0edgeintmapFieldApptg1t0edgeintmapMask  = 0x1f
)

func (r *RegisterApptg1t0edgeintmapType) GetApptg1t0edgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptg1t0edgeintmapFieldApptg1t0edgeintmapMask) >> RegisterApptg1t0edgeintmapFieldApptg1t0edgeintmapShift)
}

func (r *RegisterApptg1t0edgeintmapType) SetApptg1t0edgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptg1t0edgeintmapFieldApptg1t0edgeintmapMask)|(uint32(value)<<RegisterApptg1t0edgeintmapFieldApptg1t0edgeintmapShift))
}

type RegisterApptg1t1edgeintmapType uint32

func (r *RegisterApptg1t1edgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptg1t1edgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptg1t1edgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptg1t1edgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptg1t1edgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptg1t1edgeintmapFieldApptg1t1edgeintmapShift = 0
	RegisterApptg1t1edgeintmapFieldApptg1t1edgeintmapMask  = 0x1f
)

func (r *RegisterApptg1t1edgeintmapType) GetApptg1t1edgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptg1t1edgeintmapFieldApptg1t1edgeintmapMask) >> RegisterApptg1t1edgeintmapFieldApptg1t1edgeintmapShift)
}

func (r *RegisterApptg1t1edgeintmapType) SetApptg1t1edgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptg1t1edgeintmapFieldApptg1t1edgeintmapMask)|(uint32(value)<<RegisterApptg1t1edgeintmapFieldApptg1t1edgeintmapShift))
}

type RegisterApptg1wdtedgeintmapType uint32

func (r *RegisterApptg1wdtedgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptg1wdtedgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptg1wdtedgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptg1wdtedgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptg1wdtedgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptg1wdtedgeintmapFieldApptg1wdtedgeintmapShift = 0
	RegisterApptg1wdtedgeintmapFieldApptg1wdtedgeintmapMask  = 0x1f
)

func (r *RegisterApptg1wdtedgeintmapType) GetApptg1wdtedgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptg1wdtedgeintmapFieldApptg1wdtedgeintmapMask) >> RegisterApptg1wdtedgeintmapFieldApptg1wdtedgeintmapShift)
}

func (r *RegisterApptg1wdtedgeintmapType) SetApptg1wdtedgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptg1wdtedgeintmapFieldApptg1wdtedgeintmapMask)|(uint32(value)<<RegisterApptg1wdtedgeintmapFieldApptg1wdtedgeintmapShift))
}

type RegisterApptg1lactedgeintmapType uint32

func (r *RegisterApptg1lactedgeintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterApptg1lactedgeintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterApptg1lactedgeintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterApptg1lactedgeintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterApptg1lactedgeintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterApptg1lactedgeintmapFieldApptg1lactedgeintmapShift = 0
	RegisterApptg1lactedgeintmapFieldApptg1lactedgeintmapMask  = 0x1f
)

func (r *RegisterApptg1lactedgeintmapType) GetApptg1lactedgeintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterApptg1lactedgeintmapFieldApptg1lactedgeintmapMask) >> RegisterApptg1lactedgeintmapFieldApptg1lactedgeintmapShift)
}

func (r *RegisterApptg1lactedgeintmapType) SetApptg1lactedgeintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterApptg1lactedgeintmapFieldApptg1lactedgeintmapMask)|(uint32(value)<<RegisterApptg1lactedgeintmapFieldApptg1lactedgeintmapShift))
}

type RegisterAppmmuiaintmapType uint32

func (r *RegisterAppmmuiaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppmmuiaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppmmuiaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppmmuiaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppmmuiaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppmmuiaintmapFieldAppmmuiaintmapShift = 0
	RegisterAppmmuiaintmapFieldAppmmuiaintmapMask  = 0x1f
)

func (r *RegisterAppmmuiaintmapType) GetAppmmuiaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppmmuiaintmapFieldAppmmuiaintmapMask) >> RegisterAppmmuiaintmapFieldAppmmuiaintmapShift)
}

func (r *RegisterAppmmuiaintmapType) SetAppmmuiaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppmmuiaintmapFieldAppmmuiaintmapMask)|(uint32(value)<<RegisterAppmmuiaintmapFieldAppmmuiaintmapShift))
}

type RegisterAppmpuiaintmapType uint32

func (r *RegisterAppmpuiaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppmpuiaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppmpuiaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppmpuiaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppmpuiaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppmpuiaintmapFieldAppmpuiaintmapShift = 0
	RegisterAppmpuiaintmapFieldAppmpuiaintmapMask  = 0x1f
)

func (r *RegisterAppmpuiaintmapType) GetAppmpuiaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppmpuiaintmapFieldAppmpuiaintmapMask) >> RegisterAppmpuiaintmapFieldAppmpuiaintmapShift)
}

func (r *RegisterAppmpuiaintmapType) SetAppmpuiaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppmpuiaintmapFieldAppmpuiaintmapMask)|(uint32(value)<<RegisterAppmpuiaintmapFieldAppmpuiaintmapShift))
}

type RegisterAppcacheiaintmapType uint32

func (r *RegisterAppcacheiaintmapType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcacheiaintmapType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcacheiaintmapType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcacheiaintmapType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcacheiaintmapType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcacheiaintmapFieldAppcacheiaintmapShift = 0
	RegisterAppcacheiaintmapFieldAppcacheiaintmapMask  = 0x1f
)

func (r *RegisterAppcacheiaintmapType) GetAppcacheiaintmap() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcacheiaintmapFieldAppcacheiaintmapMask) >> RegisterAppcacheiaintmapFieldAppcacheiaintmapShift)
}

func (r *RegisterAppcacheiaintmapType) SetAppcacheiaintmap(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppcacheiaintmapFieldAppcacheiaintmapMask)|(uint32(value)<<RegisterAppcacheiaintmapFieldAppcacheiaintmapShift))
}

type RegisterAhblitemputableuartType uint32

func (r *RegisterAhblitemputableuartType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputableuartType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputableuartType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputableuartType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputableuartType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputableuartFieldUartaccessgrantconfigShift = 0
	RegisterAhblitemputableuartFieldUartaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputableuartType) GetUartaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputableuartFieldUartaccessgrantconfigMask) >> RegisterAhblitemputableuartFieldUartaccessgrantconfigShift)
}

func (r *RegisterAhblitemputableuartType) SetUartaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputableuartFieldUartaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputableuartFieldUartaccessgrantconfigShift))
}

type RegisterAhblitemputablespi1Type uint32

func (r *RegisterAhblitemputablespi1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablespi1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablespi1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablespi1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablespi1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablespi1FieldSpi1accessgrantconfigShift = 0
	RegisterAhblitemputablespi1FieldSpi1accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablespi1Type) GetSpi1accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablespi1FieldSpi1accessgrantconfigMask) >> RegisterAhblitemputablespi1FieldSpi1accessgrantconfigShift)
}

func (r *RegisterAhblitemputablespi1Type) SetSpi1accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablespi1FieldSpi1accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablespi1FieldSpi1accessgrantconfigShift))
}

type RegisterAhblitemputablespi0Type uint32

func (r *RegisterAhblitemputablespi0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablespi0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablespi0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablespi0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablespi0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablespi0FieldSpi0accessgrantconfigShift = 0
	RegisterAhblitemputablespi0FieldSpi0accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablespi0Type) GetSpi0accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablespi0FieldSpi0accessgrantconfigMask) >> RegisterAhblitemputablespi0FieldSpi0accessgrantconfigShift)
}

func (r *RegisterAhblitemputablespi0Type) SetSpi0accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablespi0FieldSpi0accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablespi0FieldSpi0accessgrantconfigShift))
}

type RegisterAhblitemputablegpioType uint32

func (r *RegisterAhblitemputablegpioType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablegpioType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablegpioType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablegpioType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablegpioType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablegpioFieldGpioaccessgrantconfigShift = 0
	RegisterAhblitemputablegpioFieldGpioaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablegpioType) GetGpioaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablegpioFieldGpioaccessgrantconfigMask) >> RegisterAhblitemputablegpioFieldGpioaccessgrantconfigShift)
}

func (r *RegisterAhblitemputablegpioType) SetGpioaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablegpioFieldGpioaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablegpioFieldGpioaccessgrantconfigShift))
}

type RegisterAhblitemputablefe2Type uint32

func (r *RegisterAhblitemputablefe2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablefe2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablefe2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablefe2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablefe2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablefe2FieldFe2accessgrantconfigShift = 0
	RegisterAhblitemputablefe2FieldFe2accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablefe2Type) GetFe2accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablefe2FieldFe2accessgrantconfigMask) >> RegisterAhblitemputablefe2FieldFe2accessgrantconfigShift)
}

func (r *RegisterAhblitemputablefe2Type) SetFe2accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablefe2FieldFe2accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablefe2FieldFe2accessgrantconfigShift))
}

type RegisterAhblitemputablefeType uint32

func (r *RegisterAhblitemputablefeType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablefeType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablefeType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablefeType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablefeType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablefeFieldFeaccessgrantconfigShift = 0
	RegisterAhblitemputablefeFieldFeaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablefeType) GetFeaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablefeFieldFeaccessgrantconfigMask) >> RegisterAhblitemputablefeFieldFeaccessgrantconfigShift)
}

func (r *RegisterAhblitemputablefeType) SetFeaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablefeFieldFeaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablefeFieldFeaccessgrantconfigShift))
}

type RegisterAhblitemputabletimerType uint32

func (r *RegisterAhblitemputabletimerType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputabletimerType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputabletimerType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputabletimerType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputabletimerType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputabletimerFieldTimeraccessgrantconfigShift = 0
	RegisterAhblitemputabletimerFieldTimeraccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputabletimerType) GetTimeraccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputabletimerFieldTimeraccessgrantconfigMask) >> RegisterAhblitemputabletimerFieldTimeraccessgrantconfigShift)
}

func (r *RegisterAhblitemputabletimerType) SetTimeraccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputabletimerFieldTimeraccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputabletimerFieldTimeraccessgrantconfigShift))
}

type RegisterAhblitemputablertcType uint32

func (r *RegisterAhblitemputablertcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablertcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablertcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablertcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablertcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablertcFieldRtcaccessgrantconfigShift = 0
	RegisterAhblitemputablertcFieldRtcaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablertcType) GetRtcaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablertcFieldRtcaccessgrantconfigMask) >> RegisterAhblitemputablertcFieldRtcaccessgrantconfigShift)
}

func (r *RegisterAhblitemputablertcType) SetRtcaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablertcFieldRtcaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablertcFieldRtcaccessgrantconfigShift))
}

type RegisterAhblitemputableiomuxType uint32

func (r *RegisterAhblitemputableiomuxType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputableiomuxType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputableiomuxType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputableiomuxType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputableiomuxType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputableiomuxFieldIomuxaccessgrantconfigShift = 0
	RegisterAhblitemputableiomuxFieldIomuxaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputableiomuxType) GetIomuxaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputableiomuxFieldIomuxaccessgrantconfigMask) >> RegisterAhblitemputableiomuxFieldIomuxaccessgrantconfigShift)
}

func (r *RegisterAhblitemputableiomuxType) SetIomuxaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputableiomuxFieldIomuxaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputableiomuxFieldIomuxaccessgrantconfigShift))
}

type RegisterAhblitemputablewdgType uint32

func (r *RegisterAhblitemputablewdgType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablewdgType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablewdgType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablewdgType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablewdgType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablewdgFieldWdgaccessgrantconfigShift = 0
	RegisterAhblitemputablewdgFieldWdgaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablewdgType) GetWdgaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablewdgFieldWdgaccessgrantconfigMask) >> RegisterAhblitemputablewdgFieldWdgaccessgrantconfigShift)
}

func (r *RegisterAhblitemputablewdgType) SetWdgaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablewdgFieldWdgaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablewdgFieldWdgaccessgrantconfigShift))
}

type RegisterAhblitemputablehinfType uint32

func (r *RegisterAhblitemputablehinfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablehinfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablehinfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablehinfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablehinfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablehinfFieldHinfaccessgrantconfigShift = 0
	RegisterAhblitemputablehinfFieldHinfaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablehinfType) GetHinfaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablehinfFieldHinfaccessgrantconfigMask) >> RegisterAhblitemputablehinfFieldHinfaccessgrantconfigShift)
}

func (r *RegisterAhblitemputablehinfType) SetHinfaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablehinfFieldHinfaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablehinfFieldHinfaccessgrantconfigShift))
}

type RegisterAhblitemputableuhci1Type uint32

func (r *RegisterAhblitemputableuhci1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputableuhci1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputableuhci1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputableuhci1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputableuhci1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputableuhci1FieldUhci1accessgrantconfigShift = 0
	RegisterAhblitemputableuhci1FieldUhci1accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputableuhci1Type) GetUhci1accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputableuhci1FieldUhci1accessgrantconfigMask) >> RegisterAhblitemputableuhci1FieldUhci1accessgrantconfigShift)
}

func (r *RegisterAhblitemputableuhci1Type) SetUhci1accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputableuhci1FieldUhci1accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputableuhci1FieldUhci1accessgrantconfigShift))
}

type RegisterAhblitemputablemiscType uint32

func (r *RegisterAhblitemputablemiscType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablemiscType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablemiscType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablemiscType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablemiscType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablemiscFieldMiscaccessgrantconfigShift = 0
	RegisterAhblitemputablemiscFieldMiscaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablemiscType) GetMiscaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablemiscFieldMiscaccessgrantconfigMask) >> RegisterAhblitemputablemiscFieldMiscaccessgrantconfigShift)
}

func (r *RegisterAhblitemputablemiscType) SetMiscaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablemiscFieldMiscaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablemiscFieldMiscaccessgrantconfigShift))
}

type RegisterAhblitemputablei2cType uint32

func (r *RegisterAhblitemputablei2cType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablei2cType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablei2cType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablei2cType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablei2cType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablei2cFieldI2caccessgrantconfigShift = 0
	RegisterAhblitemputablei2cFieldI2caccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablei2cType) GetI2caccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablei2cFieldI2caccessgrantconfigMask) >> RegisterAhblitemputablei2cFieldI2caccessgrantconfigShift)
}

func (r *RegisterAhblitemputablei2cType) SetI2caccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablei2cFieldI2caccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablei2cFieldI2caccessgrantconfigShift))
}

type RegisterAhblitemputablei2s0Type uint32

func (r *RegisterAhblitemputablei2s0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablei2s0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablei2s0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablei2s0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablei2s0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablei2s0FieldI2s0accessgrantconfigShift = 0
	RegisterAhblitemputablei2s0FieldI2s0accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablei2s0Type) GetI2s0accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablei2s0FieldI2s0accessgrantconfigMask) >> RegisterAhblitemputablei2s0FieldI2s0accessgrantconfigShift)
}

func (r *RegisterAhblitemputablei2s0Type) SetI2s0accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablei2s0FieldI2s0accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablei2s0FieldI2s0accessgrantconfigShift))
}

type RegisterAhblitemputableuart1Type uint32

func (r *RegisterAhblitemputableuart1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputableuart1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputableuart1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputableuart1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputableuart1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputableuart1FieldUart1accessgrantconfigShift = 0
	RegisterAhblitemputableuart1FieldUart1accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputableuart1Type) GetUart1accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputableuart1FieldUart1accessgrantconfigMask) >> RegisterAhblitemputableuart1FieldUart1accessgrantconfigShift)
}

func (r *RegisterAhblitemputableuart1Type) SetUart1accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputableuart1FieldUart1accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputableuart1FieldUart1accessgrantconfigShift))
}

type RegisterAhblitemputablebtType uint32

func (r *RegisterAhblitemputablebtType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablebtType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablebtType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablebtType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablebtType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablebtFieldBtaccessgrantconfigShift = 0
	RegisterAhblitemputablebtFieldBtaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablebtType) GetBtaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablebtFieldBtaccessgrantconfigMask) >> RegisterAhblitemputablebtFieldBtaccessgrantconfigShift)
}

func (r *RegisterAhblitemputablebtType) SetBtaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablebtFieldBtaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablebtFieldBtaccessgrantconfigShift))
}

type RegisterAhblitemputablebtbufferType uint32

func (r *RegisterAhblitemputablebtbufferType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablebtbufferType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablebtbufferType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablebtbufferType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablebtbufferType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablebtbufferFieldBtbufferaccessgrantconfigShift = 0
	RegisterAhblitemputablebtbufferFieldBtbufferaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablebtbufferType) GetBtbufferaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablebtbufferFieldBtbufferaccessgrantconfigMask) >> RegisterAhblitemputablebtbufferFieldBtbufferaccessgrantconfigShift)
}

func (r *RegisterAhblitemputablebtbufferType) SetBtbufferaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablebtbufferFieldBtbufferaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablebtbufferFieldBtbufferaccessgrantconfigShift))
}

type RegisterAhblitemputablei2cext0Type uint32

func (r *RegisterAhblitemputablei2cext0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablei2cext0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablei2cext0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablei2cext0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablei2cext0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablei2cext0FieldI2cext0accessgrantconfigShift = 0
	RegisterAhblitemputablei2cext0FieldI2cext0accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablei2cext0Type) GetI2cext0accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablei2cext0FieldI2cext0accessgrantconfigMask) >> RegisterAhblitemputablei2cext0FieldI2cext0accessgrantconfigShift)
}

func (r *RegisterAhblitemputablei2cext0Type) SetI2cext0accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablei2cext0FieldI2cext0accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablei2cext0FieldI2cext0accessgrantconfigShift))
}

type RegisterAhblitemputableuhci0Type uint32

func (r *RegisterAhblitemputableuhci0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputableuhci0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputableuhci0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputableuhci0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputableuhci0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputableuhci0FieldUhci0accessgrantconfigShift = 0
	RegisterAhblitemputableuhci0FieldUhci0accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputableuhci0Type) GetUhci0accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputableuhci0FieldUhci0accessgrantconfigMask) >> RegisterAhblitemputableuhci0FieldUhci0accessgrantconfigShift)
}

func (r *RegisterAhblitemputableuhci0Type) SetUhci0accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputableuhci0FieldUhci0accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputableuhci0FieldUhci0accessgrantconfigShift))
}

type RegisterAhblitemputableslchostType uint32

func (r *RegisterAhblitemputableslchostType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputableslchostType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputableslchostType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputableslchostType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputableslchostType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputableslchostFieldSlchostaccessgrantconfigShift = 0
	RegisterAhblitemputableslchostFieldSlchostaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputableslchostType) GetSlchostaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputableslchostFieldSlchostaccessgrantconfigMask) >> RegisterAhblitemputableslchostFieldSlchostaccessgrantconfigShift)
}

func (r *RegisterAhblitemputableslchostType) SetSlchostaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputableslchostFieldSlchostaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputableslchostFieldSlchostaccessgrantconfigShift))
}

type RegisterAhblitemputablermtType uint32

func (r *RegisterAhblitemputablermtType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablermtType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablermtType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablermtType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablermtType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablermtFieldRmtaccessgrantconfigShift = 0
	RegisterAhblitemputablermtFieldRmtaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablermtType) GetRmtaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablermtFieldRmtaccessgrantconfigMask) >> RegisterAhblitemputablermtFieldRmtaccessgrantconfigShift)
}

func (r *RegisterAhblitemputablermtType) SetRmtaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablermtFieldRmtaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablermtFieldRmtaccessgrantconfigShift))
}

type RegisterAhblitemputablepcntType uint32

func (r *RegisterAhblitemputablepcntType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablepcntType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablepcntType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablepcntType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablepcntType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablepcntFieldPcntaccessgrantconfigShift = 0
	RegisterAhblitemputablepcntFieldPcntaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablepcntType) GetPcntaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablepcntFieldPcntaccessgrantconfigMask) >> RegisterAhblitemputablepcntFieldPcntaccessgrantconfigShift)
}

func (r *RegisterAhblitemputablepcntType) SetPcntaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablepcntFieldPcntaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablepcntFieldPcntaccessgrantconfigShift))
}

type RegisterAhblitemputableslcType uint32

func (r *RegisterAhblitemputableslcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputableslcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputableslcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputableslcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputableslcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputableslcFieldSlcaccessgrantconfigShift = 0
	RegisterAhblitemputableslcFieldSlcaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputableslcType) GetSlcaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputableslcFieldSlcaccessgrantconfigMask) >> RegisterAhblitemputableslcFieldSlcaccessgrantconfigShift)
}

func (r *RegisterAhblitemputableslcType) SetSlcaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputableslcFieldSlcaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputableslcFieldSlcaccessgrantconfigShift))
}

type RegisterAhblitemputableledcType uint32

func (r *RegisterAhblitemputableledcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputableledcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputableledcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputableledcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputableledcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputableledcFieldLedcaccessgrantconfigShift = 0
	RegisterAhblitemputableledcFieldLedcaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputableledcType) GetLedcaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputableledcFieldLedcaccessgrantconfigMask) >> RegisterAhblitemputableledcFieldLedcaccessgrantconfigShift)
}

func (r *RegisterAhblitemputableledcType) SetLedcaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputableledcFieldLedcaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputableledcFieldLedcaccessgrantconfigShift))
}

type RegisterAhblitemputableefuseType uint32

func (r *RegisterAhblitemputableefuseType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputableefuseType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputableefuseType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputableefuseType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputableefuseType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputableefuseFieldEfuseaccessgrantconfigShift = 0
	RegisterAhblitemputableefuseFieldEfuseaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputableefuseType) GetEfuseaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputableefuseFieldEfuseaccessgrantconfigMask) >> RegisterAhblitemputableefuseFieldEfuseaccessgrantconfigShift)
}

func (r *RegisterAhblitemputableefuseType) SetEfuseaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputableefuseFieldEfuseaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputableefuseFieldEfuseaccessgrantconfigShift))
}

type RegisterAhblitemputablespiencryptType uint32

func (r *RegisterAhblitemputablespiencryptType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablespiencryptType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablespiencryptType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablespiencryptType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablespiencryptType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablespiencryptFieldSpiencrypyaccessgrantconfigShift = 0
	RegisterAhblitemputablespiencryptFieldSpiencrypyaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablespiencryptType) GetSpiencrypyaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablespiencryptFieldSpiencrypyaccessgrantconfigMask) >> RegisterAhblitemputablespiencryptFieldSpiencrypyaccessgrantconfigShift)
}

func (r *RegisterAhblitemputablespiencryptType) SetSpiencrypyaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablespiencryptFieldSpiencrypyaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablespiencryptFieldSpiencrypyaccessgrantconfigShift))
}

type RegisterAhblitemputablebbType uint32

func (r *RegisterAhblitemputablebbType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablebbType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablebbType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablebbType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablebbType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablebbFieldBbaccessgrantconfigShift = 0
	RegisterAhblitemputablebbFieldBbaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablebbType) GetBbaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablebbFieldBbaccessgrantconfigMask) >> RegisterAhblitemputablebbFieldBbaccessgrantconfigShift)
}

func (r *RegisterAhblitemputablebbType) SetBbaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablebbFieldBbaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablebbFieldBbaccessgrantconfigShift))
}

type RegisterAhblitemputablepwm0Type uint32

func (r *RegisterAhblitemputablepwm0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablepwm0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablepwm0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablepwm0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablepwm0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablepwm0FieldPwm0accessgrantconfigShift = 0
	RegisterAhblitemputablepwm0FieldPwm0accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablepwm0Type) GetPwm0accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablepwm0FieldPwm0accessgrantconfigMask) >> RegisterAhblitemputablepwm0FieldPwm0accessgrantconfigShift)
}

func (r *RegisterAhblitemputablepwm0Type) SetPwm0accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablepwm0FieldPwm0accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablepwm0FieldPwm0accessgrantconfigShift))
}

type RegisterAhblitemputabletimergroupType uint32

func (r *RegisterAhblitemputabletimergroupType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputabletimergroupType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputabletimergroupType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputabletimergroupType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputabletimergroupType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputabletimergroupFieldTimergroupaccessgrantconfigShift = 0
	RegisterAhblitemputabletimergroupFieldTimergroupaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputabletimergroupType) GetTimergroupaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputabletimergroupFieldTimergroupaccessgrantconfigMask) >> RegisterAhblitemputabletimergroupFieldTimergroupaccessgrantconfigShift)
}

func (r *RegisterAhblitemputabletimergroupType) SetTimergroupaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputabletimergroupFieldTimergroupaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputabletimergroupFieldTimergroupaccessgrantconfigShift))
}

type RegisterAhblitemputabletimergroup1Type uint32

func (r *RegisterAhblitemputabletimergroup1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputabletimergroup1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputabletimergroup1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputabletimergroup1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputabletimergroup1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputabletimergroup1FieldTimergroup1accessgrantconfigShift = 0
	RegisterAhblitemputabletimergroup1FieldTimergroup1accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputabletimergroup1Type) GetTimergroup1accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputabletimergroup1FieldTimergroup1accessgrantconfigMask) >> RegisterAhblitemputabletimergroup1FieldTimergroup1accessgrantconfigShift)
}

func (r *RegisterAhblitemputabletimergroup1Type) SetTimergroup1accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputabletimergroup1FieldTimergroup1accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputabletimergroup1FieldTimergroup1accessgrantconfigShift))
}

type RegisterAhblitemputablespi2Type uint32

func (r *RegisterAhblitemputablespi2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablespi2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablespi2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablespi2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablespi2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablespi2FieldSpi2accessgrantconfigShift = 0
	RegisterAhblitemputablespi2FieldSpi2accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablespi2Type) GetSpi2accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablespi2FieldSpi2accessgrantconfigMask) >> RegisterAhblitemputablespi2FieldSpi2accessgrantconfigShift)
}

func (r *RegisterAhblitemputablespi2Type) SetSpi2accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablespi2FieldSpi2accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablespi2FieldSpi2accessgrantconfigShift))
}

type RegisterAhblitemputablespi3Type uint32

func (r *RegisterAhblitemputablespi3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablespi3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablespi3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablespi3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablespi3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablespi3FieldSpi3accessgrantconfigShift = 0
	RegisterAhblitemputablespi3FieldSpi3accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablespi3Type) GetSpi3accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablespi3FieldSpi3accessgrantconfigMask) >> RegisterAhblitemputablespi3FieldSpi3accessgrantconfigShift)
}

func (r *RegisterAhblitemputablespi3Type) SetSpi3accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablespi3FieldSpi3accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablespi3FieldSpi3accessgrantconfigShift))
}

type RegisterAhblitemputableapbctrlType uint32

func (r *RegisterAhblitemputableapbctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputableapbctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputableapbctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputableapbctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputableapbctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputableapbctrlFieldApbctrlaccessgrantconfigShift = 0
	RegisterAhblitemputableapbctrlFieldApbctrlaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputableapbctrlType) GetApbctrlaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputableapbctrlFieldApbctrlaccessgrantconfigMask) >> RegisterAhblitemputableapbctrlFieldApbctrlaccessgrantconfigShift)
}

func (r *RegisterAhblitemputableapbctrlType) SetApbctrlaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputableapbctrlFieldApbctrlaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputableapbctrlFieldApbctrlaccessgrantconfigShift))
}

type RegisterAhblitemputablei2cext1Type uint32

func (r *RegisterAhblitemputablei2cext1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablei2cext1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablei2cext1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablei2cext1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablei2cext1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablei2cext1FieldI2cext1accessgrantconfigShift = 0
	RegisterAhblitemputablei2cext1FieldI2cext1accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablei2cext1Type) GetI2cext1accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablei2cext1FieldI2cext1accessgrantconfigMask) >> RegisterAhblitemputablei2cext1FieldI2cext1accessgrantconfigShift)
}

func (r *RegisterAhblitemputablei2cext1Type) SetI2cext1accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablei2cext1FieldI2cext1accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablei2cext1FieldI2cext1accessgrantconfigShift))
}

type RegisterAhblitemputablesdiohostType uint32

func (r *RegisterAhblitemputablesdiohostType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablesdiohostType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablesdiohostType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablesdiohostType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablesdiohostType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablesdiohostFieldSdiohostaccessgrantconfigShift = 0
	RegisterAhblitemputablesdiohostFieldSdiohostaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablesdiohostType) GetSdiohostaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablesdiohostFieldSdiohostaccessgrantconfigMask) >> RegisterAhblitemputablesdiohostFieldSdiohostaccessgrantconfigShift)
}

func (r *RegisterAhblitemputablesdiohostType) SetSdiohostaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablesdiohostFieldSdiohostaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablesdiohostFieldSdiohostaccessgrantconfigShift))
}

type RegisterAhblitemputableemacType uint32

func (r *RegisterAhblitemputableemacType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputableemacType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputableemacType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputableemacType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputableemacType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputableemacFieldEmacaccessgrantconfigShift = 0
	RegisterAhblitemputableemacFieldEmacaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputableemacType) GetEmacaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputableemacFieldEmacaccessgrantconfigMask) >> RegisterAhblitemputableemacFieldEmacaccessgrantconfigShift)
}

func (r *RegisterAhblitemputableemacType) SetEmacaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputableemacFieldEmacaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputableemacFieldEmacaccessgrantconfigShift))
}

type RegisterAhblitemputablecanType uint32

func (r *RegisterAhblitemputablecanType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablecanType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablecanType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablecanType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablecanType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablecanFieldCanaccessgrantconfigShift = 0
	RegisterAhblitemputablecanFieldCanaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablecanType) GetCanaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablecanFieldCanaccessgrantconfigMask) >> RegisterAhblitemputablecanFieldCanaccessgrantconfigShift)
}

func (r *RegisterAhblitemputablecanType) SetCanaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablecanFieldCanaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablecanFieldCanaccessgrantconfigShift))
}

type RegisterAhblitemputablepwm1Type uint32

func (r *RegisterAhblitemputablepwm1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablepwm1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablepwm1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablepwm1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablepwm1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablepwm1FieldPwm1accessgrantconfigShift = 0
	RegisterAhblitemputablepwm1FieldPwm1accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablepwm1Type) GetPwm1accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablepwm1FieldPwm1accessgrantconfigMask) >> RegisterAhblitemputablepwm1FieldPwm1accessgrantconfigShift)
}

func (r *RegisterAhblitemputablepwm1Type) SetPwm1accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablepwm1FieldPwm1accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablepwm1FieldPwm1accessgrantconfigShift))
}

type RegisterAhblitemputablei2s1Type uint32

func (r *RegisterAhblitemputablei2s1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablei2s1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablei2s1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablei2s1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablei2s1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablei2s1FieldI2s1accessgrantconfigShift = 0
	RegisterAhblitemputablei2s1FieldI2s1accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablei2s1Type) GetI2s1accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablei2s1FieldI2s1accessgrantconfigMask) >> RegisterAhblitemputablei2s1FieldI2s1accessgrantconfigShift)
}

func (r *RegisterAhblitemputablei2s1Type) SetI2s1accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablei2s1FieldI2s1accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablei2s1FieldI2s1accessgrantconfigShift))
}

type RegisterAhblitemputableuart2Type uint32

func (r *RegisterAhblitemputableuart2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputableuart2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputableuart2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputableuart2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputableuart2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputableuart2FieldUart2accessgrantconfigShift = 0
	RegisterAhblitemputableuart2FieldUart2accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputableuart2Type) GetUart2accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputableuart2FieldUart2accessgrantconfigMask) >> RegisterAhblitemputableuart2FieldUart2accessgrantconfigShift)
}

func (r *RegisterAhblitemputableuart2Type) SetUart2accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputableuart2FieldUart2accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputableuart2FieldUart2accessgrantconfigShift))
}

type RegisterAhblitemputablepwm2Type uint32

func (r *RegisterAhblitemputablepwm2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablepwm2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablepwm2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablepwm2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablepwm2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablepwm2FieldPwm2accessgrantconfigShift = 0
	RegisterAhblitemputablepwm2FieldPwm2accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablepwm2Type) GetPwm2accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablepwm2FieldPwm2accessgrantconfigMask) >> RegisterAhblitemputablepwm2FieldPwm2accessgrantconfigShift)
}

func (r *RegisterAhblitemputablepwm2Type) SetPwm2accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablepwm2FieldPwm2accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablepwm2FieldPwm2accessgrantconfigShift))
}

type RegisterAhblitemputablepwm3Type uint32

func (r *RegisterAhblitemputablepwm3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablepwm3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablepwm3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablepwm3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablepwm3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablepwm3FieldPwm3accessgrantconfigShift = 0
	RegisterAhblitemputablepwm3FieldPwm3accessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablepwm3Type) GetPwm3accessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablepwm3FieldPwm3accessgrantconfigMask) >> RegisterAhblitemputablepwm3FieldPwm3accessgrantconfigShift)
}

func (r *RegisterAhblitemputablepwm3Type) SetPwm3accessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablepwm3FieldPwm3accessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablepwm3FieldPwm3accessgrantconfigShift))
}

type RegisterAhblitemputablerwbtType uint32

func (r *RegisterAhblitemputablerwbtType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablerwbtType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablerwbtType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablerwbtType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablerwbtType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablerwbtFieldRwbtaccessgrantconfigShift = 0
	RegisterAhblitemputablerwbtFieldRwbtaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablerwbtType) GetRwbtaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablerwbtFieldRwbtaccessgrantconfigMask) >> RegisterAhblitemputablerwbtFieldRwbtaccessgrantconfigShift)
}

func (r *RegisterAhblitemputablerwbtType) SetRwbtaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablerwbtFieldRwbtaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablerwbtFieldRwbtaccessgrantconfigShift))
}

type RegisterAhblitemputablebtmacType uint32

func (r *RegisterAhblitemputablebtmacType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablebtmacType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablebtmacType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablebtmacType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablebtmacType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablebtmacFieldBtmacaccessgrantconfigShift = 0
	RegisterAhblitemputablebtmacFieldBtmacaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablebtmacType) GetBtmacaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablebtmacFieldBtmacaccessgrantconfigMask) >> RegisterAhblitemputablebtmacFieldBtmacaccessgrantconfigShift)
}

func (r *RegisterAhblitemputablebtmacType) SetBtmacaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablebtmacFieldBtmacaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablebtmacFieldBtmacaccessgrantconfigShift))
}

type RegisterAhblitemputablewifimacType uint32

func (r *RegisterAhblitemputablewifimacType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablewifimacType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablewifimacType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablewifimacType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablewifimacType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablewifimacFieldWifimacaccessgrantconfigShift = 0
	RegisterAhblitemputablewifimacFieldWifimacaccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablewifimacType) GetWifimacaccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablewifimacFieldWifimacaccessgrantconfigMask) >> RegisterAhblitemputablewifimacFieldWifimacaccessgrantconfigShift)
}

func (r *RegisterAhblitemputablewifimacType) SetWifimacaccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablewifimacFieldWifimacaccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablewifimacFieldWifimacaccessgrantconfigShift))
}

type RegisterAhblitemputablepwrType uint32

func (r *RegisterAhblitemputablepwrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAhblitemputablepwrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAhblitemputablepwrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAhblitemputablepwrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAhblitemputablepwrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAhblitemputablepwrFieldPwraccessgrantconfigShift = 0
	RegisterAhblitemputablepwrFieldPwraccessgrantconfigMask  = 0x3f
)

func (r *RegisterAhblitemputablepwrType) GetPwraccessgrantconfig() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAhblitemputablepwrFieldPwraccessgrantconfigMask) >> RegisterAhblitemputablepwrFieldPwraccessgrantconfigShift)
}

func (r *RegisterAhblitemputablepwrType) SetPwraccessgrantconfig(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAhblitemputablepwrFieldPwraccessgrantconfigMask)|(uint32(value)<<RegisterAhblitemputablepwrFieldPwraccessgrantconfigShift))
}

type RegisterMemaccessdbug0Type uint32

func (r *RegisterMemaccessdbug0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMemaccessdbug0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMemaccessdbug0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMemaccessdbug0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMemaccessdbug0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMemaccessdbug0FieldProrommpuadShift = 0
	RegisterMemaccessdbug0FieldProrommpuadMask  = 0x1
)

func (r *RegisterMemaccessdbug0Type) GetProrommpuad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMemaccessdbug0FieldProrommpuadMask) != 0
}

const (
	RegisterMemaccessdbug0FieldProromiaShift = 1
	RegisterMemaccessdbug0FieldProromiaMask  = 0x2
)

func (r *RegisterMemaccessdbug0Type) GetProromia() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMemaccessdbug0FieldProromiaMask) != 0
}

const (
	RegisterMemaccessdbug0FieldApprommpuadShift = 2
	RegisterMemaccessdbug0FieldApprommpuadMask  = 0x4
)

func (r *RegisterMemaccessdbug0Type) GetApprommpuad() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMemaccessdbug0FieldApprommpuadMask) != 0
}

const (
	RegisterMemaccessdbug0FieldAppromiaShift = 3
	RegisterMemaccessdbug0FieldAppromiaMask  = 0x8
)

func (r *RegisterMemaccessdbug0Type) GetAppromia() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMemaccessdbug0FieldAppromiaMask) != 0
}

const (
	RegisterMemaccessdbug0FieldSharerommpuadShift = 4
	RegisterMemaccessdbug0FieldSharerommpuadMask  = 0x30
)

func (r *RegisterMemaccessdbug0Type) GetSharerommpuad() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMemaccessdbug0FieldSharerommpuadMask) >> RegisterMemaccessdbug0FieldSharerommpuadShift)
}

const (
	RegisterMemaccessdbug0FieldShareromiaShift = 6
	RegisterMemaccessdbug0FieldShareromiaMask  = 0x3c0
)

func (r *RegisterMemaccessdbug0Type) GetShareromia() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMemaccessdbug0FieldShareromiaMask) >> RegisterMemaccessdbug0FieldShareromiaShift)
}

const (
	RegisterMemaccessdbug0FieldInternalsrammmuadShift = 10
	RegisterMemaccessdbug0FieldInternalsrammmuadMask  = 0x3c00
)

func (r *RegisterMemaccessdbug0Type) GetInternalsrammmuad() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMemaccessdbug0FieldInternalsrammmuadMask) >> RegisterMemaccessdbug0FieldInternalsrammmuadShift)
}

const (
	RegisterMemaccessdbug0FieldInternalsramiaShift = 14
	RegisterMemaccessdbug0FieldInternalsramiaMask  = 0x3ffc000
)

func (r *RegisterMemaccessdbug0Type) GetInternalsramia() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterMemaccessdbug0FieldInternalsramiaMask) >> RegisterMemaccessdbug0FieldInternalsramiaShift)
}

const (
	RegisterMemaccessdbug0FieldInternalsrammmumultihitShift = 26
	RegisterMemaccessdbug0FieldInternalsrammmumultihitMask  = 0x3c000000
)

func (r *RegisterMemaccessdbug0Type) GetInternalsrammmumultihit() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMemaccessdbug0FieldInternalsrammmumultihitMask) >> RegisterMemaccessdbug0FieldInternalsrammmumultihitShift)
}

type RegisterMemaccessdbug1Type uint32

func (r *RegisterMemaccessdbug1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMemaccessdbug1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMemaccessdbug1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMemaccessdbug1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMemaccessdbug1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMemaccessdbug1FieldInternalsrammmumissShift = 0
	RegisterMemaccessdbug1FieldInternalsrammmumissMask  = 0xf
)

func (r *RegisterMemaccessdbug1Type) GetInternalsrammmumiss() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMemaccessdbug1FieldInternalsrammmumissMask) >> RegisterMemaccessdbug1FieldInternalsrammmumissShift)
}

const (
	RegisterMemaccessdbug1FieldArbiaShift = 4
	RegisterMemaccessdbug1FieldArbiaMask  = 0x30
)

func (r *RegisterMemaccessdbug1Type) GetArbia() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMemaccessdbug1FieldArbiaMask) >> RegisterMemaccessdbug1FieldArbiaShift)
}

const (
	RegisterMemaccessdbug1FieldPidgeniaShift = 6
	RegisterMemaccessdbug1FieldPidgeniaMask  = 0xc0
)

func (r *RegisterMemaccessdbug1Type) GetPidgenia() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMemaccessdbug1FieldPidgeniaMask) >> RegisterMemaccessdbug1FieldPidgeniaShift)
}

const (
	RegisterMemaccessdbug1FieldAhbaccessdenyShift = 8
	RegisterMemaccessdbug1FieldAhbaccessdenyMask  = 0x100
)

func (r *RegisterMemaccessdbug1Type) GetAhbaccessdeny() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMemaccessdbug1FieldAhbaccessdenyMask) != 0
}

const (
	RegisterMemaccessdbug1FieldAhbliteaccessdenyShift = 9
	RegisterMemaccessdbug1FieldAhbliteaccessdenyMask  = 0x200
)

func (r *RegisterMemaccessdbug1Type) GetAhbliteaccessdeny() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMemaccessdbug1FieldAhbliteaccessdenyMask) != 0
}

const (
	RegisterMemaccessdbug1FieldAhbliteiaShift = 10
	RegisterMemaccessdbug1FieldAhbliteiaMask  = 0x400
)

func (r *RegisterMemaccessdbug1Type) GetAhbliteia() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMemaccessdbug1FieldAhbliteiaMask) != 0
}

type RegisterProdcachedbug0Type uint32

func (r *RegisterProdcachedbug0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachedbug0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachedbug0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachedbug0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachedbug0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachedbug0FieldProslavewdataShift = 0
	RegisterProdcachedbug0FieldProslavewdataMask  = 0x1
)

func (r *RegisterProdcachedbug0Type) GetProslavewdata() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug0FieldProslavewdataMask) != 0
}

func (r *RegisterProdcachedbug0Type) SetProslavewdata(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachedbug0FieldProslavewdataMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachedbug0FieldProslavewdataMask)
	}
}

const (
	RegisterProdcachedbug0FieldProcachemmuiaShift = 0
	RegisterProdcachedbug0FieldProcachemmuiaMask  = 0x1
)

func (r *RegisterProdcachedbug0Type) GetProcachemmuia() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug0FieldProcachemmuiaMask) != 0
}

const (
	RegisterProdcachedbug0FieldProcacheiaShift = 1
	RegisterProdcachedbug0FieldProcacheiaMask  = 0x7e
)

func (r *RegisterProdcachedbug0Type) GetProcacheia() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug0FieldProcacheiaMask) >> RegisterProdcachedbug0FieldProcacheiaShift)
}

const (
	RegisterProdcachedbug0FieldProcachestateShift = 7
	RegisterProdcachedbug0FieldProcachestateMask  = 0x7ff80
)

func (r *RegisterProdcachedbug0Type) GetProcachestate() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug0FieldProcachestateMask) >> RegisterProdcachedbug0FieldProcachestateShift)
}

const (
	RegisterProdcachedbug0FieldProwrbaktoreadShift = 19
	RegisterProdcachedbug0FieldProwrbaktoreadMask  = 0x80000
)

func (r *RegisterProdcachedbug0Type) GetProwrbaktoread() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug0FieldProwrbaktoreadMask) != 0
}

const (
	RegisterProdcachedbug0FieldProtxendShift = 20
	RegisterProdcachedbug0FieldProtxendMask  = 0x100000
)

func (r *RegisterProdcachedbug0Type) GetProtxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug0FieldProtxendMask) != 0
}

const (
	RegisterProdcachedbug0FieldProslavewrShift = 21
	RegisterProdcachedbug0FieldProslavewrMask  = 0x200000
)

func (r *RegisterProdcachedbug0Type) GetProslavewr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug0FieldProslavewrMask) != 0
}

const (
	RegisterProdcachedbug0FieldProslavewdatavShift = 22
	RegisterProdcachedbug0FieldProslavewdatavMask  = 0x400000
)

func (r *RegisterProdcachedbug0Type) GetProslavewdatav() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug0FieldProslavewdatavMask) != 0
}

const (
	RegisterProdcachedbug0FieldProrxendShift = 23
	RegisterProdcachedbug0FieldProrxendMask  = 0x800000
)

func (r *RegisterProdcachedbug0Type) GetProrxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug0FieldProrxendMask) != 0
}

type RegisterProdcachedbug1Type uint32

func (r *RegisterProdcachedbug1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachedbug1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachedbug1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachedbug1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachedbug1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachedbug1FieldProctagramrdataShift = 0
	RegisterProdcachedbug1FieldProctagramrdataMask  = 0xffffffff
)

func (r *RegisterProdcachedbug1Type) GetProctagramrdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug1FieldProctagramrdataMask) >> RegisterProdcachedbug1FieldProctagramrdataShift)
}

type RegisterProdcachedbug2Type uint32

func (r *RegisterProdcachedbug2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachedbug2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachedbug2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachedbug2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachedbug2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachedbug2FieldProcachevaddrShift = 0
	RegisterProdcachedbug2FieldProcachevaddrMask  = 0x7ffffff
)

func (r *RegisterProdcachedbug2Type) GetProcachevaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug2FieldProcachevaddrMask) >> RegisterProdcachedbug2FieldProcachevaddrShift)
}

type RegisterProdcachedbug3Type uint32

func (r *RegisterProdcachedbug3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachedbug3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachedbug3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachedbug3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachedbug3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachedbug3FieldPrommurdataShift = 0
	RegisterProdcachedbug3FieldPrommurdataMask  = 0x1ff
)

func (r *RegisterProdcachedbug3Type) GetPrommurdata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug3FieldPrommurdataMask) >> RegisterProdcachedbug3FieldPrommurdataShift)
}

const (
	RegisterProdcachedbug3FieldProcpudisabledcacheiaShift = 9
	RegisterProdcachedbug3FieldProcpudisabledcacheiaMask  = 0x7e00
)

func (r *RegisterProdcachedbug3Type) GetProcpudisabledcacheia() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug3FieldProcpudisabledcacheiaMask) >> RegisterProdcachedbug3FieldProcpudisabledcacheiaShift)
}

const (
	RegisterProdcachedbug3FieldProcpudisabledcacheiaoppositeShift = 9
	RegisterProdcachedbug3FieldProcpudisabledcacheiaoppositeMask  = 0x200
)

func (r *RegisterProdcachedbug3Type) GetProcpudisabledcacheiaopposite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug3FieldProcpudisabledcacheiaoppositeMask) != 0
}

func (r *RegisterProdcachedbug3Type) SetProcpudisabledcacheiaopposite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachedbug3FieldProcpudisabledcacheiaoppositeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachedbug3FieldProcpudisabledcacheiaoppositeMask)
	}
}

const (
	RegisterProdcachedbug3FieldProcpudisabledcacheiadram1Shift = 10
	RegisterProdcachedbug3FieldProcpudisabledcacheiadram1Mask  = 0x400
)

func (r *RegisterProdcachedbug3Type) GetProcpudisabledcacheiadram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug3FieldProcpudisabledcacheiadram1Mask) != 0
}

func (r *RegisterProdcachedbug3Type) SetProcpudisabledcacheiadram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachedbug3FieldProcpudisabledcacheiadram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachedbug3FieldProcpudisabledcacheiadram1Mask)
	}
}

const (
	RegisterProdcachedbug3FieldProcpudisabledcacheiairom0Shift = 11
	RegisterProdcachedbug3FieldProcpudisabledcacheiairom0Mask  = 0x800
)

func (r *RegisterProdcachedbug3Type) GetProcpudisabledcacheiairom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug3FieldProcpudisabledcacheiairom0Mask) != 0
}

func (r *RegisterProdcachedbug3Type) SetProcpudisabledcacheiairom0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachedbug3FieldProcpudisabledcacheiairom0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachedbug3FieldProcpudisabledcacheiairom0Mask)
	}
}

const (
	RegisterProdcachedbug3FieldProcpudisabledcacheiairam1Shift = 12
	RegisterProdcachedbug3FieldProcpudisabledcacheiairam1Mask  = 0x1000
)

func (r *RegisterProdcachedbug3Type) GetProcpudisabledcacheiairam1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug3FieldProcpudisabledcacheiairam1Mask) != 0
}

func (r *RegisterProdcachedbug3Type) SetProcpudisabledcacheiairam1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachedbug3FieldProcpudisabledcacheiairam1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachedbug3FieldProcpudisabledcacheiairam1Mask)
	}
}

const (
	RegisterProdcachedbug3FieldProcpudisabledcacheiairam0Shift = 13
	RegisterProdcachedbug3FieldProcpudisabledcacheiairam0Mask  = 0x2000
)

func (r *RegisterProdcachedbug3Type) GetProcpudisabledcacheiairam0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug3FieldProcpudisabledcacheiairam0Mask) != 0
}

func (r *RegisterProdcachedbug3Type) SetProcpudisabledcacheiairam0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachedbug3FieldProcpudisabledcacheiairam0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachedbug3FieldProcpudisabledcacheiairam0Mask)
	}
}

const (
	RegisterProdcachedbug3FieldProcpudisabledcacheiadrom0Shift = 14
	RegisterProdcachedbug3FieldProcpudisabledcacheiadrom0Mask  = 0x4000
)

func (r *RegisterProdcachedbug3Type) GetProcpudisabledcacheiadrom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug3FieldProcpudisabledcacheiadrom0Mask) != 0
}

func (r *RegisterProdcachedbug3Type) SetProcpudisabledcacheiadrom0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProdcachedbug3FieldProcpudisabledcacheiadrom0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProdcachedbug3FieldProcpudisabledcacheiadrom0Mask)
	}
}

const (
	RegisterProdcachedbug3FieldProcacheiram0piderrorShift = 15
	RegisterProdcachedbug3FieldProcacheiram0piderrorMask  = 0x8000
)

func (r *RegisterProdcachedbug3Type) GetProcacheiram0piderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug3FieldProcacheiram0piderrorMask) != 0
}

type RegisterProdcachedbug4Type uint32

func (r *RegisterProdcachedbug4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachedbug4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachedbug4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachedbug4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachedbug4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachedbug4FieldProdram1addr0iaShift = 0
	RegisterProdcachedbug4FieldProdram1addr0iaMask  = 0xfffff
)

func (r *RegisterProdcachedbug4Type) GetProdram1addr0ia() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug4FieldProdram1addr0iaMask) >> RegisterProdcachedbug4FieldProdram1addr0iaShift)
}

type RegisterProdcachedbug5Type uint32

func (r *RegisterProdcachedbug5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachedbug5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachedbug5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachedbug5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachedbug5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachedbug5FieldProdrom0addr0iaShift = 0
	RegisterProdcachedbug5FieldProdrom0addr0iaMask  = 0xfffff
)

func (r *RegisterProdcachedbug5Type) GetProdrom0addr0ia() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug5FieldProdrom0addr0iaMask) >> RegisterProdcachedbug5FieldProdrom0addr0iaShift)
}

type RegisterProdcachedbug6Type uint32

func (r *RegisterProdcachedbug6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachedbug6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachedbug6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachedbug6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachedbug6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachedbug6FieldProiram0addriaShift = 0
	RegisterProdcachedbug6FieldProiram0addriaMask  = 0xfffff
)

func (r *RegisterProdcachedbug6Type) GetProiram0addria() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug6FieldProiram0addriaMask) >> RegisterProdcachedbug6FieldProiram0addriaShift)
}

type RegisterProdcachedbug7Type uint32

func (r *RegisterProdcachedbug7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachedbug7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachedbug7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachedbug7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachedbug7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachedbug7FieldProiram1addriaShift = 0
	RegisterProdcachedbug7FieldProiram1addriaMask  = 0xfffff
)

func (r *RegisterProdcachedbug7Type) GetProiram1addria() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug7FieldProiram1addriaMask) >> RegisterProdcachedbug7FieldProiram1addriaShift)
}

type RegisterProdcachedbug8Type uint32

func (r *RegisterProdcachedbug8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachedbug8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachedbug8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachedbug8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachedbug8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachedbug8FieldProirom0addriaShift = 0
	RegisterProdcachedbug8FieldProirom0addriaMask  = 0xfffff
)

func (r *RegisterProdcachedbug8Type) GetProirom0addria() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug8FieldProirom0addriaMask) >> RegisterProdcachedbug8FieldProirom0addriaShift)
}

type RegisterProdcachedbug9Type uint32

func (r *RegisterProdcachedbug9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProdcachedbug9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProdcachedbug9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProdcachedbug9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProdcachedbug9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProdcachedbug9FieldProopsdramaddriaShift = 0
	RegisterProdcachedbug9FieldProopsdramaddriaMask  = 0xfffff
)

func (r *RegisterProdcachedbug9Type) GetProopsdramaddria() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProdcachedbug9FieldProopsdramaddriaMask) >> RegisterProdcachedbug9FieldProopsdramaddriaShift)
}

type RegisterAppdcachedbug0Type uint32

func (r *RegisterAppdcachedbug0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppdcachedbug0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppdcachedbug0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppdcachedbug0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppdcachedbug0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppdcachedbug0FieldAppslavewdataShift = 0
	RegisterAppdcachedbug0FieldAppslavewdataMask  = 0x1
)

func (r *RegisterAppdcachedbug0Type) GetAppslavewdata() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug0FieldAppslavewdataMask) != 0
}

func (r *RegisterAppdcachedbug0Type) SetAppslavewdata(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppdcachedbug0FieldAppslavewdataMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppdcachedbug0FieldAppslavewdataMask)
	}
}

const (
	RegisterAppdcachedbug0FieldAppcachemmuiaShift = 0
	RegisterAppdcachedbug0FieldAppcachemmuiaMask  = 0x1
)

func (r *RegisterAppdcachedbug0Type) GetAppcachemmuia() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug0FieldAppcachemmuiaMask) != 0
}

const (
	RegisterAppdcachedbug0FieldAppcacheiaShift = 1
	RegisterAppdcachedbug0FieldAppcacheiaMask  = 0x7e
)

func (r *RegisterAppdcachedbug0Type) GetAppcacheia() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug0FieldAppcacheiaMask) >> RegisterAppdcachedbug0FieldAppcacheiaShift)
}

const (
	RegisterAppdcachedbug0FieldAppcachestateShift = 7
	RegisterAppdcachedbug0FieldAppcachestateMask  = 0x7ff80
)

func (r *RegisterAppdcachedbug0Type) GetAppcachestate() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug0FieldAppcachestateMask) >> RegisterAppdcachedbug0FieldAppcachestateShift)
}

const (
	RegisterAppdcachedbug0FieldAppwrbaktoreadShift = 19
	RegisterAppdcachedbug0FieldAppwrbaktoreadMask  = 0x80000
)

func (r *RegisterAppdcachedbug0Type) GetAppwrbaktoread() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug0FieldAppwrbaktoreadMask) != 0
}

const (
	RegisterAppdcachedbug0FieldApptxendShift = 20
	RegisterAppdcachedbug0FieldApptxendMask  = 0x100000
)

func (r *RegisterAppdcachedbug0Type) GetApptxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug0FieldApptxendMask) != 0
}

const (
	RegisterAppdcachedbug0FieldAppslavewrShift = 21
	RegisterAppdcachedbug0FieldAppslavewrMask  = 0x200000
)

func (r *RegisterAppdcachedbug0Type) GetAppslavewr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug0FieldAppslavewrMask) != 0
}

const (
	RegisterAppdcachedbug0FieldAppslavewdatavShift = 22
	RegisterAppdcachedbug0FieldAppslavewdatavMask  = 0x400000
)

func (r *RegisterAppdcachedbug0Type) GetAppslavewdatav() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug0FieldAppslavewdatavMask) != 0
}

const (
	RegisterAppdcachedbug0FieldApprxendShift = 23
	RegisterAppdcachedbug0FieldApprxendMask  = 0x800000
)

func (r *RegisterAppdcachedbug0Type) GetApprxend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug0FieldApprxendMask) != 0
}

type RegisterAppdcachedbug1Type uint32

func (r *RegisterAppdcachedbug1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppdcachedbug1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppdcachedbug1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppdcachedbug1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppdcachedbug1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppdcachedbug1FieldAppctagramrdataShift = 0
	RegisterAppdcachedbug1FieldAppctagramrdataMask  = 0xffffffff
)

func (r *RegisterAppdcachedbug1Type) GetAppctagramrdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug1FieldAppctagramrdataMask) >> RegisterAppdcachedbug1FieldAppctagramrdataShift)
}

type RegisterAppdcachedbug2Type uint32

func (r *RegisterAppdcachedbug2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppdcachedbug2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppdcachedbug2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppdcachedbug2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppdcachedbug2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppdcachedbug2FieldAppcachevaddrShift = 0
	RegisterAppdcachedbug2FieldAppcachevaddrMask  = 0x7ffffff
)

func (r *RegisterAppdcachedbug2Type) GetAppcachevaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug2FieldAppcachevaddrMask) >> RegisterAppdcachedbug2FieldAppcachevaddrShift)
}

type RegisterAppdcachedbug3Type uint32

func (r *RegisterAppdcachedbug3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppdcachedbug3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppdcachedbug3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppdcachedbug3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppdcachedbug3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppdcachedbug3FieldAppmmurdataShift = 0
	RegisterAppdcachedbug3FieldAppmmurdataMask  = 0x1ff
)

func (r *RegisterAppdcachedbug3Type) GetAppmmurdata() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug3FieldAppmmurdataMask) >> RegisterAppdcachedbug3FieldAppmmurdataShift)
}

const (
	RegisterAppdcachedbug3FieldAppcpudisabledcacheiaShift = 9
	RegisterAppdcachedbug3FieldAppcpudisabledcacheiaMask  = 0x7e00
)

func (r *RegisterAppdcachedbug3Type) GetAppcpudisabledcacheia() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug3FieldAppcpudisabledcacheiaMask) >> RegisterAppdcachedbug3FieldAppcpudisabledcacheiaShift)
}

const (
	RegisterAppdcachedbug3FieldAppcpudisabledcacheiaoppositeShift = 9
	RegisterAppdcachedbug3FieldAppcpudisabledcacheiaoppositeMask  = 0x200
)

func (r *RegisterAppdcachedbug3Type) GetAppcpudisabledcacheiaopposite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug3FieldAppcpudisabledcacheiaoppositeMask) != 0
}

func (r *RegisterAppdcachedbug3Type) SetAppcpudisabledcacheiaopposite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppdcachedbug3FieldAppcpudisabledcacheiaoppositeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppdcachedbug3FieldAppcpudisabledcacheiaoppositeMask)
	}
}

const (
	RegisterAppdcachedbug3FieldAppcpudisabledcacheiadram1Shift = 10
	RegisterAppdcachedbug3FieldAppcpudisabledcacheiadram1Mask  = 0x400
)

func (r *RegisterAppdcachedbug3Type) GetAppcpudisabledcacheiadram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug3FieldAppcpudisabledcacheiadram1Mask) != 0
}

func (r *RegisterAppdcachedbug3Type) SetAppcpudisabledcacheiadram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppdcachedbug3FieldAppcpudisabledcacheiadram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppdcachedbug3FieldAppcpudisabledcacheiadram1Mask)
	}
}

const (
	RegisterAppdcachedbug3FieldAppcpudisabledcacheiairom0Shift = 11
	RegisterAppdcachedbug3FieldAppcpudisabledcacheiairom0Mask  = 0x800
)

func (r *RegisterAppdcachedbug3Type) GetAppcpudisabledcacheiairom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug3FieldAppcpudisabledcacheiairom0Mask) != 0
}

func (r *RegisterAppdcachedbug3Type) SetAppcpudisabledcacheiairom0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppdcachedbug3FieldAppcpudisabledcacheiairom0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppdcachedbug3FieldAppcpudisabledcacheiairom0Mask)
	}
}

const (
	RegisterAppdcachedbug3FieldAppcpudisabledcacheiairam1Shift = 12
	RegisterAppdcachedbug3FieldAppcpudisabledcacheiairam1Mask  = 0x1000
)

func (r *RegisterAppdcachedbug3Type) GetAppcpudisabledcacheiairam1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug3FieldAppcpudisabledcacheiairam1Mask) != 0
}

func (r *RegisterAppdcachedbug3Type) SetAppcpudisabledcacheiairam1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppdcachedbug3FieldAppcpudisabledcacheiairam1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppdcachedbug3FieldAppcpudisabledcacheiairam1Mask)
	}
}

const (
	RegisterAppdcachedbug3FieldAppcpudisabledcacheiairam0Shift = 13
	RegisterAppdcachedbug3FieldAppcpudisabledcacheiairam0Mask  = 0x2000
)

func (r *RegisterAppdcachedbug3Type) GetAppcpudisabledcacheiairam0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug3FieldAppcpudisabledcacheiairam0Mask) != 0
}

func (r *RegisterAppdcachedbug3Type) SetAppcpudisabledcacheiairam0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppdcachedbug3FieldAppcpudisabledcacheiairam0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppdcachedbug3FieldAppcpudisabledcacheiairam0Mask)
	}
}

const (
	RegisterAppdcachedbug3FieldAppcpudisabledcacheiadrom0Shift = 14
	RegisterAppdcachedbug3FieldAppcpudisabledcacheiadrom0Mask  = 0x4000
)

func (r *RegisterAppdcachedbug3Type) GetAppcpudisabledcacheiadrom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug3FieldAppcpudisabledcacheiadrom0Mask) != 0
}

func (r *RegisterAppdcachedbug3Type) SetAppcpudisabledcacheiadrom0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppdcachedbug3FieldAppcpudisabledcacheiadrom0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppdcachedbug3FieldAppcpudisabledcacheiadrom0Mask)
	}
}

const (
	RegisterAppdcachedbug3FieldAppcacheiram0piderrorShift = 15
	RegisterAppdcachedbug3FieldAppcacheiram0piderrorMask  = 0x8000
)

func (r *RegisterAppdcachedbug3Type) GetAppcacheiram0piderror() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug3FieldAppcacheiram0piderrorMask) != 0
}

type RegisterAppdcachedbug4Type uint32

func (r *RegisterAppdcachedbug4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppdcachedbug4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppdcachedbug4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppdcachedbug4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppdcachedbug4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppdcachedbug4FieldAppdram1addr0iaShift = 0
	RegisterAppdcachedbug4FieldAppdram1addr0iaMask  = 0xfffff
)

func (r *RegisterAppdcachedbug4Type) GetAppdram1addr0ia() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug4FieldAppdram1addr0iaMask) >> RegisterAppdcachedbug4FieldAppdram1addr0iaShift)
}

type RegisterAppdcachedbug5Type uint32

func (r *RegisterAppdcachedbug5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppdcachedbug5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppdcachedbug5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppdcachedbug5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppdcachedbug5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppdcachedbug5FieldAppdrom0addr0iaShift = 0
	RegisterAppdcachedbug5FieldAppdrom0addr0iaMask  = 0xfffff
)

func (r *RegisterAppdcachedbug5Type) GetAppdrom0addr0ia() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug5FieldAppdrom0addr0iaMask) >> RegisterAppdcachedbug5FieldAppdrom0addr0iaShift)
}

type RegisterAppdcachedbug6Type uint32

func (r *RegisterAppdcachedbug6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppdcachedbug6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppdcachedbug6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppdcachedbug6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppdcachedbug6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppdcachedbug6FieldAppiram0addriaShift = 0
	RegisterAppdcachedbug6FieldAppiram0addriaMask  = 0xfffff
)

func (r *RegisterAppdcachedbug6Type) GetAppiram0addria() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug6FieldAppiram0addriaMask) >> RegisterAppdcachedbug6FieldAppiram0addriaShift)
}

type RegisterAppdcachedbug7Type uint32

func (r *RegisterAppdcachedbug7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppdcachedbug7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppdcachedbug7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppdcachedbug7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppdcachedbug7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppdcachedbug7FieldAppiram1addriaShift = 0
	RegisterAppdcachedbug7FieldAppiram1addriaMask  = 0xfffff
)

func (r *RegisterAppdcachedbug7Type) GetAppiram1addria() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug7FieldAppiram1addriaMask) >> RegisterAppdcachedbug7FieldAppiram1addriaShift)
}

type RegisterAppdcachedbug8Type uint32

func (r *RegisterAppdcachedbug8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppdcachedbug8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppdcachedbug8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppdcachedbug8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppdcachedbug8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppdcachedbug8FieldAppirom0addriaShift = 0
	RegisterAppdcachedbug8FieldAppirom0addriaMask  = 0xfffff
)

func (r *RegisterAppdcachedbug8Type) GetAppirom0addria() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug8FieldAppirom0addriaMask) >> RegisterAppdcachedbug8FieldAppirom0addriaShift)
}

type RegisterAppdcachedbug9Type uint32

func (r *RegisterAppdcachedbug9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppdcachedbug9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppdcachedbug9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppdcachedbug9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppdcachedbug9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppdcachedbug9FieldAppopsdramaddriaShift = 0
	RegisterAppdcachedbug9FieldAppopsdramaddriaMask  = 0xfffff
)

func (r *RegisterAppdcachedbug9Type) GetAppopsdramaddria() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppdcachedbug9FieldAppopsdramaddriaMask) >> RegisterAppdcachedbug9FieldAppopsdramaddriaShift)
}

type RegisterProcpurecordctrlType uint32

func (r *RegisterProcpurecordctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpurecordctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpurecordctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpurecordctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpurecordctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpurecordctrlFieldProcpurecordenableShift = 0
	RegisterProcpurecordctrlFieldProcpurecordenableMask  = 0x1
)

func (r *RegisterProcpurecordctrlType) GetProcpurecordenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordctrlFieldProcpurecordenableMask) != 0
}

func (r *RegisterProcpurecordctrlType) SetProcpurecordenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordctrlFieldProcpurecordenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordctrlFieldProcpurecordenableMask)
	}
}

const (
	RegisterProcpurecordctrlFieldProcpurecorddisableShift = 4
	RegisterProcpurecordctrlFieldProcpurecorddisableMask  = 0x10
)

func (r *RegisterProcpurecordctrlType) GetProcpurecorddisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordctrlFieldProcpurecorddisableMask) != 0
}

func (r *RegisterProcpurecordctrlType) SetProcpurecorddisable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordctrlFieldProcpurecorddisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordctrlFieldProcpurecorddisableMask)
	}
}

const (
	RegisterProcpurecordctrlFieldProcpupdebugenableShift = 8
	RegisterProcpurecordctrlFieldProcpupdebugenableMask  = 0x100
)

func (r *RegisterProcpurecordctrlType) GetProcpupdebugenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordctrlFieldProcpupdebugenableMask) != 0
}

func (r *RegisterProcpurecordctrlType) SetProcpupdebugenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordctrlFieldProcpupdebugenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordctrlFieldProcpupdebugenableMask)
	}
}

type RegisterProcpurecordstatusType uint32

func (r *RegisterProcpurecordstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpurecordstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpurecordstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpurecordstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpurecordstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpurecordstatusFieldProcpurecordingShift = 0
	RegisterProcpurecordstatusFieldProcpurecordingMask  = 0x1
)

func (r *RegisterProcpurecordstatusType) GetProcpurecording() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordstatusFieldProcpurecordingMask) != 0
}

type RegisterProcpurecordpidType uint32

func (r *RegisterProcpurecordpidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpurecordpidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpurecordpidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpurecordpidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpurecordpidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpurecordpidFieldRecordpropidShift = 0
	RegisterProcpurecordpidFieldRecordpropidMask  = 0x7
)

func (r *RegisterProcpurecordpidType) GetRecordpropid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpidFieldRecordpropidMask) >> RegisterProcpurecordpidFieldRecordpropidShift)
}

type RegisterProcpurecordpdebuginstType uint32

func (r *RegisterProcpurecordpdebuginstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpurecordpdebuginstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpurecordpdebuginstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpurecordpdebuginstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpurecordpdebuginstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpurecordpdebuginstFieldRecordpropdebuginstShift = 0
	RegisterProcpurecordpdebuginstFieldRecordpropdebuginstMask  = 0xffffffff
)

func (r *RegisterProcpurecordpdebuginstType) GetRecordpropdebuginst() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebuginstFieldRecordpropdebuginstMask) >> RegisterProcpurecordpdebuginstFieldRecordpropdebuginstShift)
}

const (
	RegisterProcpurecordpdebuginstFieldRecordpdebuginstszShift = 0
	RegisterProcpurecordpdebuginstFieldRecordpdebuginstszMask  = 0xff
)

func (r *RegisterProcpurecordpdebuginstType) GetRecordpdebuginstsz() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebuginstFieldRecordpdebuginstszMask) >> RegisterProcpurecordpdebuginstFieldRecordpdebuginstszShift)
}

func (r *RegisterProcpurecordpdebuginstType) SetRecordpdebuginstsz(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebuginstFieldRecordpdebuginstszMask)|(uint32(value)<<RegisterProcpurecordpdebuginstFieldRecordpdebuginstszShift))
}

const (
	RegisterProcpurecordpdebuginstFieldRecordpdebuginstisrcShift = 12
	RegisterProcpurecordpdebuginstFieldRecordpdebuginstisrcMask  = 0x7000
)

func (r *RegisterProcpurecordpdebuginstType) GetRecordpdebuginstisrc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebuginstFieldRecordpdebuginstisrcMask) >> RegisterProcpurecordpdebuginstFieldRecordpdebuginstisrcShift)
}

func (r *RegisterProcpurecordpdebuginstType) SetRecordpdebuginstisrc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebuginstFieldRecordpdebuginstisrcMask)|(uint32(value)<<RegisterProcpurecordpdebuginstFieldRecordpdebuginstisrcShift))
}

const (
	RegisterProcpurecordpdebuginstFieldRecordpdebuginstlooprepShift = 20
	RegisterProcpurecordpdebuginstFieldRecordpdebuginstlooprepMask  = 0x100000
)

func (r *RegisterProcpurecordpdebuginstType) GetRecordpdebuginstlooprep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebuginstFieldRecordpdebuginstlooprepMask) != 0
}

func (r *RegisterProcpurecordpdebuginstType) SetRecordpdebuginstlooprep(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebuginstFieldRecordpdebuginstlooprepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebuginstFieldRecordpdebuginstlooprepMask)
	}
}

const (
	RegisterProcpurecordpdebuginstFieldRecordpdebuginstloopShift = 21
	RegisterProcpurecordpdebuginstFieldRecordpdebuginstloopMask  = 0x200000
)

func (r *RegisterProcpurecordpdebuginstType) GetRecordpdebuginstloop() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebuginstFieldRecordpdebuginstloopMask) != 0
}

func (r *RegisterProcpurecordpdebuginstType) SetRecordpdebuginstloop(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebuginstFieldRecordpdebuginstloopMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebuginstFieldRecordpdebuginstloopMask)
	}
}

const (
	RegisterProcpurecordpdebuginstFieldRecordpdebuginstcintlShift = 24
	RegisterProcpurecordpdebuginstFieldRecordpdebuginstcintlMask  = 0xf000000
)

func (r *RegisterProcpurecordpdebuginstType) GetRecordpdebuginstcintl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebuginstFieldRecordpdebuginstcintlMask) >> RegisterProcpurecordpdebuginstFieldRecordpdebuginstcintlShift)
}

func (r *RegisterProcpurecordpdebuginstType) SetRecordpdebuginstcintl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebuginstFieldRecordpdebuginstcintlMask)|(uint32(value)<<RegisterProcpurecordpdebuginstFieldRecordpdebuginstcintlShift))
}

type RegisterProcpurecordpdebugstatusType uint32

func (r *RegisterProcpurecordpdebugstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpurecordpdebugstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpurecordpdebugstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpurecordpdebugstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpurecordpdebugstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpurecordpdebugstatusFieldRecordpropdebugstatusShift = 0
	RegisterProcpurecordpdebugstatusFieldRecordpropdebugstatusMask  = 0xff
)

func (r *RegisterProcpurecordpdebugstatusType) GetRecordpropdebugstatus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugstatusFieldRecordpropdebugstatusMask) >> RegisterProcpurecordpdebugstatusFieldRecordpropdebugstatusShift)
}

const (
	RegisterProcpurecordpdebugstatusFieldRecordpdebugstatusbbcauseShift = 0
	RegisterProcpurecordpdebugstatusFieldRecordpdebugstatusbbcauseMask  = 0x3f
)

func (r *RegisterProcpurecordpdebugstatusType) GetRecordpdebugstatusbbcause() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugstatusFieldRecordpdebugstatusbbcauseMask) >> RegisterProcpurecordpdebugstatusFieldRecordpdebugstatusbbcauseShift)
}

func (r *RegisterProcpurecordpdebugstatusType) SetRecordpdebugstatusbbcause(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugstatusFieldRecordpdebugstatusbbcauseMask)|(uint32(value)<<RegisterProcpurecordpdebugstatusFieldRecordpdebugstatusbbcauseShift))
}

const (
	RegisterProcpurecordpdebugstatusFieldRecordpdebugstatusinsntypeShift = 0
	RegisterProcpurecordpdebugstatusFieldRecordpdebugstatusinsntypeMask  = 0x3f
)

func (r *RegisterProcpurecordpdebugstatusType) GetRecordpdebugstatusinsntype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugstatusFieldRecordpdebugstatusinsntypeMask) >> RegisterProcpurecordpdebugstatusFieldRecordpdebugstatusinsntypeShift)
}

func (r *RegisterProcpurecordpdebugstatusType) SetRecordpdebugstatusinsntype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugstatusFieldRecordpdebugstatusinsntypeMask)|(uint32(value)<<RegisterProcpurecordpdebugstatusFieldRecordpdebugstatusinsntypeShift))
}

type RegisterProcpurecordpdebugdataType uint32

func (r *RegisterProcpurecordpdebugdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpurecordpdebugdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpurecordpdebugdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpurecordpdebugdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpurecordpdebugdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpropdebugdataShift = 0
	RegisterProcpurecordpdebugdataFieldRecordpropdebugdataMask  = 0xffffffff
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpropdebugdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpropdebugdataMask) >> RegisterProcpurecordpdebugdataFieldRecordpropdebugdataShift)
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepotherShift = 0
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepotherMask  = 0x1
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatadepother() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepotherMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatadepother(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepotherMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepotherMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdataexcvecShift = 0
	RegisterProcpurecordpdebugdataFieldRecordpdebugdataexcvecMask  = 0x1f
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdataexcvec() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdataexcvecMask) >> RegisterProcpurecordpdebugdataFieldRecordpdebugdataexcvecShift)
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdataexcvec(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdataexcvecMask)|(uint32(value)<<RegisterProcpurecordpdebugdataFieldRecordpdebugdataexcvecShift))
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypesrShift = 0
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypesrMask  = 0xff
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatainsntypesr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypesrMask) >> RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypesrShift)
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatainsntypesr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypesrMask)|(uint32(value)<<RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypesrShift))
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypererShift = 0
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypererMask  = 0x1
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatainsntyperer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypererMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatainsntyperer(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypererMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypererMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbuffShift = 1
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbuffMask  = 0x2
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatastallbuff() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbuffMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatastallbuff(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbuffMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbuffMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypewerShift = 1
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypewerMask  = 0x2
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatainsntypewer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypewerMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatainsntypewer(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypewerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypewerMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbuffconflShift = 2
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbuffconflMask  = 0x4
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatastallbuffconfl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbuffconflMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatastallbuffconfl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbuffconflMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbuffconflMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypeerShift = 2
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypeerMask  = 0x3ffc
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatainsntypeer() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypeerMask) >> RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypeerShift)
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatainsntypeer(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypeerMask)|(uint32(value)<<RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypeerShift))
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalldcmShift = 3
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalldcmMask  = 0x8
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatastalldcm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalldcmMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatastalldcm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalldcmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalldcmMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalllsuShift = 4
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalllsuMask  = 0x10
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatastalllsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalllsuMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatastalllsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalllsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalllsuMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallicmShift = 6
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallicmMask  = 0x40
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatastallicm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallicmMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatastallicm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallicmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallicmMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallirambusyShift = 7
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallirambusyMask  = 0x80
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatastallirambusy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallirambusyMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatastallirambusy(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallirambusyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallirambusyMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatadeplsuShift = 8
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatadeplsuMask  = 0x100
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatadeplsu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatadeplsuMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatadeplsu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatadeplsuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatadeplsuMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallipifShift = 8
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallipifMask  = 0x100
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatastallipif() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallipifMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatastallipif(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallipifMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallipifMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypersrShift = 8
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypersrMask  = 0x100
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatainsntypersr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypersrMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatainsntypersr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypersrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypersrMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalltieShift = 9
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalltieMask  = 0x200
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatastalltie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalltieMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatastalltie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalltieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalltieMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypewsrShift = 9
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypewsrMask  = 0x200
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatainsntypewsr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypewsrMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatainsntypewsr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypewsrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypewsrMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallrunShift = 10
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallrunMask  = 0x400
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatastallrun() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallrunMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatastallrun(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallrunMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallrunMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypexsrShift = 10
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypexsrMask  = 0x400
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatainsntypexsr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypexsrMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatainsntypexsr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypexsrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatainsntypexsrMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepstrShift = 11
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepstrMask  = 0x800
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatadepstr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepstrMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatadepstr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepstrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepstrMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepShift = 12
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepMask  = 0x1000
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatadep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatadep(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbpifetchShift = 12
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbpifetchMask  = 0x1000
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatastallbpifetch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbpifetchMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatastallbpifetch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbpifetchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbpifetchMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalll32rShift = 13
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalll32rMask  = 0x2000
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatastalll32r() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalll32rMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatastalll32r(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalll32rMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalll32rMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalllsprocShift = 14
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalllsprocMask  = 0x4000
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatastalllsproc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalllsprocMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatastalllsproc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalllsprocMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalllsprocMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbploadShift = 15
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbploadMask  = 0x8000
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatastallbpload() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbploadMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatastallbpload(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbploadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbploadMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepmemwShift = 16
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepmemwMask  = 0x10000
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatadepmemw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepmemwMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatadepmemw(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepmemwMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatadepmemwMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdataexccauseShift = 16
	RegisterProcpurecordpdebugdataFieldRecordpdebugdataexccauseMask  = 0x3f0000
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdataexccause() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdataexccauseMask) >> RegisterProcpurecordpdebugdataFieldRecordpdebugdataexccauseShift)
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdataexccause(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdataexccauseMask)|(uint32(value)<<RegisterProcpurecordpdebugdataFieldRecordpdebugdataexccauseShift))
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbankconflShift = 16
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbankconflMask  = 0x10000
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatastallbankconfl() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbankconflMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatastallbankconfl(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbankconflMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallbankconflMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatadephaltShift = 17
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatadephaltMask  = 0x20000
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatadephalt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatadephaltMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatadephalt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatadephaltMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatadephaltMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallitermulShift = 18
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallitermulMask  = 0x40000
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatastallitermul() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallitermulMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatastallitermul(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallitermulMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatastallitermulMask)
	}
}

const (
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalliterdivShift = 19
	RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalliterdivMask  = 0x80000
)

func (r *RegisterProcpurecordpdebugdataType) GetRecordpdebugdatastalliterdiv() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalliterdivMask) != 0
}

func (r *RegisterProcpurecordpdebugdataType) SetRecordpdebugdatastalliterdiv(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalliterdivMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugdataFieldRecordpdebugdatastalliterdivMask)
	}
}

type RegisterProcpurecordpdebugpcType uint32

func (r *RegisterProcpurecordpdebugpcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpurecordpdebugpcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpurecordpdebugpcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpurecordpdebugpcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpurecordpdebugpcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpurecordpdebugpcFieldRecordpropdebugpcShift = 0
	RegisterProcpurecordpdebugpcFieldRecordpropdebugpcMask  = 0xffffffff
)

func (r *RegisterProcpurecordpdebugpcType) GetRecordpropdebugpc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugpcFieldRecordpropdebugpcMask) >> RegisterProcpurecordpdebugpcFieldRecordpropdebugpcShift)
}

type RegisterProcpurecordpdebugls0statType uint32

func (r *RegisterProcpurecordpdebugls0statType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpurecordpdebugls0statType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpurecordpdebugls0statType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpurecordpdebugls0statType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpurecordpdebugls0statType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpurecordpdebugls0statFieldRecordpropdebugls0statShift = 0
	RegisterProcpurecordpdebugls0statFieldRecordpropdebugls0statMask  = 0xffffffff
)

func (r *RegisterProcpurecordpdebugls0statType) GetRecordpropdebugls0stat() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugls0statFieldRecordpropdebugls0statMask) >> RegisterProcpurecordpdebugls0statFieldRecordpropdebugls0statShift)
}

const (
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0stattypeShift = 0
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0stattypeMask  = 0xf
)

func (r *RegisterProcpurecordpdebugls0statType) GetRecordpdebugls0stattype() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugls0statFieldRecordpdebugls0stattypeMask) >> RegisterProcpurecordpdebugls0statFieldRecordpdebugls0stattypeShift)
}

func (r *RegisterProcpurecordpdebugls0statType) SetRecordpdebugls0stattype(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugls0statFieldRecordpdebugls0stattypeMask)|(uint32(value)<<RegisterProcpurecordpdebugls0statFieldRecordpdebugls0stattypeShift))
}

const (
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statszShift = 4
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statszMask  = 0xf0
)

func (r *RegisterProcpurecordpdebugls0statType) GetRecordpdebugls0statsz() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statszMask) >> RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statszShift)
}

func (r *RegisterProcpurecordpdebugls0statType) SetRecordpdebugls0statsz(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statszMask)|(uint32(value)<<RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statszShift))
}

const (
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statdtlbmShift = 8
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statdtlbmMask  = 0x100
)

func (r *RegisterProcpurecordpdebugls0statType) GetRecordpdebugls0statdtlbm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statdtlbmMask) != 0
}

func (r *RegisterProcpurecordpdebugls0statType) SetRecordpdebugls0statdtlbm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statdtlbmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statdtlbmMask)
	}
}

const (
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statdcmShift = 9
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statdcmMask  = 0x200
)

func (r *RegisterProcpurecordpdebugls0statType) GetRecordpdebugls0statdcm() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statdcmMask) != 0
}

func (r *RegisterProcpurecordpdebugls0statType) SetRecordpdebugls0statdcm(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statdcmMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statdcmMask)
	}
}

const (
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statdchShift = 10
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statdchMask  = 0x400
)

func (r *RegisterProcpurecordpdebugls0statType) GetRecordpdebugls0statdch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statdchMask) != 0
}

func (r *RegisterProcpurecordpdebugls0statType) SetRecordpdebugls0statdch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statdchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statdchMask)
	}
}

const (
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statucShift = 12
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statucMask  = 0x1000
)

func (r *RegisterProcpurecordpdebugls0statType) GetRecordpdebugls0statuc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statucMask) != 0
}

func (r *RegisterProcpurecordpdebugls0statType) SetRecordpdebugls0statuc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statucMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statucMask)
	}
}

const (
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statwbShift = 13
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statwbMask  = 0x2000
)

func (r *RegisterProcpurecordpdebugls0statType) GetRecordpdebugls0statwb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statwbMask) != 0
}

func (r *RegisterProcpurecordpdebugls0statType) SetRecordpdebugls0statwb(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statwbMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statwbMask)
	}
}

const (
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statcohShift = 16
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statcohMask  = 0x10000
)

func (r *RegisterProcpurecordpdebugls0statType) GetRecordpdebugls0statcoh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statcohMask) != 0
}

func (r *RegisterProcpurecordpdebugls0statType) SetRecordpdebugls0statcoh(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statcohMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statcohMask)
	}
}

const (
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statstcohShift = 17
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statstcohMask  = 0x60000
)

func (r *RegisterProcpurecordpdebugls0statType) GetRecordpdebugls0statstcoh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statstcohMask) >> RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statstcohShift)
}

func (r *RegisterProcpurecordpdebugls0statType) SetRecordpdebugls0statstcoh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statstcohMask)|(uint32(value)<<RegisterProcpurecordpdebugls0statFieldRecordpdebugls0statstcohShift))
}

const (
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0stattgtShift = 20
	RegisterProcpurecordpdebugls0statFieldRecordpdebugls0stattgtMask  = 0xf00000
)

func (r *RegisterProcpurecordpdebugls0statType) GetRecordpdebugls0stattgt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugls0statFieldRecordpdebugls0stattgtMask) >> RegisterProcpurecordpdebugls0statFieldRecordpdebugls0stattgtShift)
}

func (r *RegisterProcpurecordpdebugls0statType) SetRecordpdebugls0stattgt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProcpurecordpdebugls0statFieldRecordpdebugls0stattgtMask)|(uint32(value)<<RegisterProcpurecordpdebugls0statFieldRecordpdebugls0stattgtShift))
}

type RegisterProcpurecordpdebugls0addrType uint32

func (r *RegisterProcpurecordpdebugls0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpurecordpdebugls0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpurecordpdebugls0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpurecordpdebugls0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpurecordpdebugls0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpurecordpdebugls0addrFieldRecordpropdebugls0addrShift = 0
	RegisterProcpurecordpdebugls0addrFieldRecordpropdebugls0addrMask  = 0xffffffff
)

func (r *RegisterProcpurecordpdebugls0addrType) GetRecordpropdebugls0addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugls0addrFieldRecordpropdebugls0addrMask) >> RegisterProcpurecordpdebugls0addrFieldRecordpropdebugls0addrShift)
}

type RegisterProcpurecordpdebugls0dataType uint32

func (r *RegisterProcpurecordpdebugls0dataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProcpurecordpdebugls0dataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProcpurecordpdebugls0dataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProcpurecordpdebugls0dataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProcpurecordpdebugls0dataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProcpurecordpdebugls0dataFieldRecordpropdebugls0dataShift = 0
	RegisterProcpurecordpdebugls0dataFieldRecordpropdebugls0dataMask  = 0xffffffff
)

func (r *RegisterProcpurecordpdebugls0dataType) GetRecordpropdebugls0data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProcpurecordpdebugls0dataFieldRecordpropdebugls0dataMask) >> RegisterProcpurecordpdebugls0dataFieldRecordpropdebugls0dataShift)
}

type RegisterAppcpurecordctrlType uint32

func (r *RegisterAppcpurecordctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpurecordctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpurecordctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpurecordctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpurecordctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpurecordctrlFieldAppcpurecordenableShift = 0
	RegisterAppcpurecordctrlFieldAppcpurecordenableMask  = 0x1
)

func (r *RegisterAppcpurecordctrlType) GetAppcpurecordenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcpurecordctrlFieldAppcpurecordenableMask) != 0
}

func (r *RegisterAppcpurecordctrlType) SetAppcpurecordenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcpurecordctrlFieldAppcpurecordenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcpurecordctrlFieldAppcpurecordenableMask)
	}
}

const (
	RegisterAppcpurecordctrlFieldAppcpurecorddisableShift = 4
	RegisterAppcpurecordctrlFieldAppcpurecorddisableMask  = 0x10
)

func (r *RegisterAppcpurecordctrlType) GetAppcpurecorddisable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcpurecordctrlFieldAppcpurecorddisableMask) != 0
}

func (r *RegisterAppcpurecordctrlType) SetAppcpurecorddisable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcpurecordctrlFieldAppcpurecorddisableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcpurecordctrlFieldAppcpurecorddisableMask)
	}
}

const (
	RegisterAppcpurecordctrlFieldAppcpupdebugenableShift = 8
	RegisterAppcpurecordctrlFieldAppcpupdebugenableMask  = 0x100
)

func (r *RegisterAppcpurecordctrlType) GetAppcpupdebugenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcpurecordctrlFieldAppcpupdebugenableMask) != 0
}

func (r *RegisterAppcpurecordctrlType) SetAppcpupdebugenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppcpurecordctrlFieldAppcpupdebugenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppcpurecordctrlFieldAppcpupdebugenableMask)
	}
}

type RegisterAppcpurecordstatusType uint32

func (r *RegisterAppcpurecordstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpurecordstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpurecordstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpurecordstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpurecordstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpurecordstatusFieldAppcpurecordingShift = 0
	RegisterAppcpurecordstatusFieldAppcpurecordingMask  = 0x1
)

func (r *RegisterAppcpurecordstatusType) GetAppcpurecording() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppcpurecordstatusFieldAppcpurecordingMask) != 0
}

type RegisterAppcpurecordpidType uint32

func (r *RegisterAppcpurecordpidType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpurecordpidType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpurecordpidType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpurecordpidType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpurecordpidType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpurecordpidFieldRecordapppidShift = 0
	RegisterAppcpurecordpidFieldRecordapppidMask  = 0x7
)

func (r *RegisterAppcpurecordpidType) GetRecordapppid() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcpurecordpidFieldRecordapppidMask) >> RegisterAppcpurecordpidFieldRecordapppidShift)
}

type RegisterAppcpurecordpdebuginstType uint32

func (r *RegisterAppcpurecordpdebuginstType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpurecordpdebuginstType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpurecordpdebuginstType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpurecordpdebuginstType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpurecordpdebuginstType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpurecordpdebuginstFieldRecordapppdebuginstShift = 0
	RegisterAppcpurecordpdebuginstFieldRecordapppdebuginstMask  = 0xffffffff
)

func (r *RegisterAppcpurecordpdebuginstType) GetRecordapppdebuginst() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppcpurecordpdebuginstFieldRecordapppdebuginstMask) >> RegisterAppcpurecordpdebuginstFieldRecordapppdebuginstShift)
}

type RegisterAppcpurecordpdebugstatusType uint32

func (r *RegisterAppcpurecordpdebugstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpurecordpdebugstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpurecordpdebugstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpurecordpdebugstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpurecordpdebugstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpurecordpdebugstatusFieldRecordapppdebugstatusShift = 0
	RegisterAppcpurecordpdebugstatusFieldRecordapppdebugstatusMask  = 0xff
)

func (r *RegisterAppcpurecordpdebugstatusType) GetRecordapppdebugstatus() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppcpurecordpdebugstatusFieldRecordapppdebugstatusMask) >> RegisterAppcpurecordpdebugstatusFieldRecordapppdebugstatusShift)
}

type RegisterAppcpurecordpdebugdataType uint32

func (r *RegisterAppcpurecordpdebugdataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpurecordpdebugdataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpurecordpdebugdataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpurecordpdebugdataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpurecordpdebugdataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpurecordpdebugdataFieldRecordapppdebugdataShift = 0
	RegisterAppcpurecordpdebugdataFieldRecordapppdebugdataMask  = 0xffffffff
)

func (r *RegisterAppcpurecordpdebugdataType) GetRecordapppdebugdata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppcpurecordpdebugdataFieldRecordapppdebugdataMask) >> RegisterAppcpurecordpdebugdataFieldRecordapppdebugdataShift)
}

type RegisterAppcpurecordpdebugpcType uint32

func (r *RegisterAppcpurecordpdebugpcType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpurecordpdebugpcType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpurecordpdebugpcType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpurecordpdebugpcType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpurecordpdebugpcType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpurecordpdebugpcFieldRecordapppdebugpcShift = 0
	RegisterAppcpurecordpdebugpcFieldRecordapppdebugpcMask  = 0xffffffff
)

func (r *RegisterAppcpurecordpdebugpcType) GetRecordapppdebugpc() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppcpurecordpdebugpcFieldRecordapppdebugpcMask) >> RegisterAppcpurecordpdebugpcFieldRecordapppdebugpcShift)
}

type RegisterAppcpurecordpdebugls0statType uint32

func (r *RegisterAppcpurecordpdebugls0statType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpurecordpdebugls0statType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpurecordpdebugls0statType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpurecordpdebugls0statType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpurecordpdebugls0statType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpurecordpdebugls0statFieldRecordapppdebugls0statShift = 0
	RegisterAppcpurecordpdebugls0statFieldRecordapppdebugls0statMask  = 0xffffffff
)

func (r *RegisterAppcpurecordpdebugls0statType) GetRecordapppdebugls0stat() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppcpurecordpdebugls0statFieldRecordapppdebugls0statMask) >> RegisterAppcpurecordpdebugls0statFieldRecordapppdebugls0statShift)
}

type RegisterAppcpurecordpdebugls0addrType uint32

func (r *RegisterAppcpurecordpdebugls0addrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpurecordpdebugls0addrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpurecordpdebugls0addrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpurecordpdebugls0addrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpurecordpdebugls0addrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpurecordpdebugls0addrFieldRecordapppdebugls0addrShift = 0
	RegisterAppcpurecordpdebugls0addrFieldRecordapppdebugls0addrMask  = 0xffffffff
)

func (r *RegisterAppcpurecordpdebugls0addrType) GetRecordapppdebugls0addr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppcpurecordpdebugls0addrFieldRecordapppdebugls0addrMask) >> RegisterAppcpurecordpdebugls0addrFieldRecordapppdebugls0addrShift)
}

type RegisterAppcpurecordpdebugls0dataType uint32

func (r *RegisterAppcpurecordpdebugls0dataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppcpurecordpdebugls0dataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppcpurecordpdebugls0dataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppcpurecordpdebugls0dataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppcpurecordpdebugls0dataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppcpurecordpdebugls0dataFieldRecordapppdebugls0dataShift = 0
	RegisterAppcpurecordpdebugls0dataFieldRecordapppdebugls0dataMask  = 0xffffffff
)

func (r *RegisterAppcpurecordpdebugls0dataType) GetRecordapppdebugls0data() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppcpurecordpdebugls0dataFieldRecordapppdebugls0dataMask) >> RegisterAppcpurecordpdebugls0dataFieldRecordapppdebugls0dataShift)
}

type RegisterRsapdctrlType uint32

func (r *RegisterRsapdctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRsapdctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRsapdctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRsapdctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRsapdctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRsapdctrlFieldRsapdShift = 0
	RegisterRsapdctrlFieldRsapdMask  = 0x1
)

func (r *RegisterRsapdctrlType) GetRsapd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRsapdctrlFieldRsapdMask) != 0
}

func (r *RegisterRsapdctrlType) SetRsapd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRsapdctrlFieldRsapdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRsapdctrlFieldRsapdMask)
	}
}

type RegisterRommputable0Type uint32

func (r *RegisterRommputable0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRommputable0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRommputable0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRommputable0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRommputable0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRommputable0FieldRommputable0Shift = 0
	RegisterRommputable0FieldRommputable0Mask  = 0x3
)

func (r *RegisterRommputable0Type) GetRommputable0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRommputable0FieldRommputable0Mask) >> RegisterRommputable0FieldRommputable0Shift)
}

func (r *RegisterRommputable0Type) SetRommputable0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRommputable0FieldRommputable0Mask)|(uint32(value)<<RegisterRommputable0FieldRommputable0Shift))
}

type RegisterRommputable1Type uint32

func (r *RegisterRommputable1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRommputable1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRommputable1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRommputable1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRommputable1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRommputable1FieldRommputable1Shift = 0
	RegisterRommputable1FieldRommputable1Mask  = 0x3
)

func (r *RegisterRommputable1Type) GetRommputable1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRommputable1FieldRommputable1Mask) >> RegisterRommputable1FieldRommputable1Shift)
}

func (r *RegisterRommputable1Type) SetRommputable1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRommputable1FieldRommputable1Mask)|(uint32(value)<<RegisterRommputable1FieldRommputable1Shift))
}

type RegisterRommputable2Type uint32

func (r *RegisterRommputable2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRommputable2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRommputable2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRommputable2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRommputable2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRommputable2FieldRommputable2Shift = 0
	RegisterRommputable2FieldRommputable2Mask  = 0x3
)

func (r *RegisterRommputable2Type) GetRommputable2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRommputable2FieldRommputable2Mask) >> RegisterRommputable2FieldRommputable2Shift)
}

func (r *RegisterRommputable2Type) SetRommputable2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRommputable2FieldRommputable2Mask)|(uint32(value)<<RegisterRommputable2FieldRommputable2Shift))
}

type RegisterRommputable3Type uint32

func (r *RegisterRommputable3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRommputable3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRommputable3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRommputable3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRommputable3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRommputable3FieldRommputable3Shift = 0
	RegisterRommputable3FieldRommputable3Mask  = 0x3
)

func (r *RegisterRommputable3Type) GetRommputable3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRommputable3FieldRommputable3Mask) >> RegisterRommputable3FieldRommputable3Shift)
}

func (r *RegisterRommputable3Type) SetRommputable3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRommputable3FieldRommputable3Mask)|(uint32(value)<<RegisterRommputable3FieldRommputable3Shift))
}

type RegisterShrommputable0Type uint32

func (r *RegisterShrommputable0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable0FieldShrommputable0Shift = 0
	RegisterShrommputable0FieldShrommputable0Mask  = 0x3
)

func (r *RegisterShrommputable0Type) GetShrommputable0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable0FieldShrommputable0Mask) >> RegisterShrommputable0FieldShrommputable0Shift)
}

func (r *RegisterShrommputable0Type) SetShrommputable0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable0FieldShrommputable0Mask)|(uint32(value)<<RegisterShrommputable0FieldShrommputable0Shift))
}

type RegisterShrommputable1Type uint32

func (r *RegisterShrommputable1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable1FieldShrommputable1Shift = 0
	RegisterShrommputable1FieldShrommputable1Mask  = 0x3
)

func (r *RegisterShrommputable1Type) GetShrommputable1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable1FieldShrommputable1Mask) >> RegisterShrommputable1FieldShrommputable1Shift)
}

func (r *RegisterShrommputable1Type) SetShrommputable1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable1FieldShrommputable1Mask)|(uint32(value)<<RegisterShrommputable1FieldShrommputable1Shift))
}

type RegisterShrommputable2Type uint32

func (r *RegisterShrommputable2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable2FieldShrommputable2Shift = 0
	RegisterShrommputable2FieldShrommputable2Mask  = 0x3
)

func (r *RegisterShrommputable2Type) GetShrommputable2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable2FieldShrommputable2Mask) >> RegisterShrommputable2FieldShrommputable2Shift)
}

func (r *RegisterShrommputable2Type) SetShrommputable2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable2FieldShrommputable2Mask)|(uint32(value)<<RegisterShrommputable2FieldShrommputable2Shift))
}

type RegisterShrommputable3Type uint32

func (r *RegisterShrommputable3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable3FieldShrommputable3Shift = 0
	RegisterShrommputable3FieldShrommputable3Mask  = 0x3
)

func (r *RegisterShrommputable3Type) GetShrommputable3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable3FieldShrommputable3Mask) >> RegisterShrommputable3FieldShrommputable3Shift)
}

func (r *RegisterShrommputable3Type) SetShrommputable3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable3FieldShrommputable3Mask)|(uint32(value)<<RegisterShrommputable3FieldShrommputable3Shift))
}

type RegisterShrommputable4Type uint32

func (r *RegisterShrommputable4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable4FieldShrommputable4Shift = 0
	RegisterShrommputable4FieldShrommputable4Mask  = 0x3
)

func (r *RegisterShrommputable4Type) GetShrommputable4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable4FieldShrommputable4Mask) >> RegisterShrommputable4FieldShrommputable4Shift)
}

func (r *RegisterShrommputable4Type) SetShrommputable4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable4FieldShrommputable4Mask)|(uint32(value)<<RegisterShrommputable4FieldShrommputable4Shift))
}

type RegisterShrommputable5Type uint32

func (r *RegisterShrommputable5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable5FieldShrommputable5Shift = 0
	RegisterShrommputable5FieldShrommputable5Mask  = 0x3
)

func (r *RegisterShrommputable5Type) GetShrommputable5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable5FieldShrommputable5Mask) >> RegisterShrommputable5FieldShrommputable5Shift)
}

func (r *RegisterShrommputable5Type) SetShrommputable5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable5FieldShrommputable5Mask)|(uint32(value)<<RegisterShrommputable5FieldShrommputable5Shift))
}

type RegisterShrommputable6Type uint32

func (r *RegisterShrommputable6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable6FieldShrommputable6Shift = 0
	RegisterShrommputable6FieldShrommputable6Mask  = 0x3
)

func (r *RegisterShrommputable6Type) GetShrommputable6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable6FieldShrommputable6Mask) >> RegisterShrommputable6FieldShrommputable6Shift)
}

func (r *RegisterShrommputable6Type) SetShrommputable6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable6FieldShrommputable6Mask)|(uint32(value)<<RegisterShrommputable6FieldShrommputable6Shift))
}

type RegisterShrommputable7Type uint32

func (r *RegisterShrommputable7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable7FieldShrommputable7Shift = 0
	RegisterShrommputable7FieldShrommputable7Mask  = 0x3
)

func (r *RegisterShrommputable7Type) GetShrommputable7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable7FieldShrommputable7Mask) >> RegisterShrommputable7FieldShrommputable7Shift)
}

func (r *RegisterShrommputable7Type) SetShrommputable7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable7FieldShrommputable7Mask)|(uint32(value)<<RegisterShrommputable7FieldShrommputable7Shift))
}

type RegisterShrommputable8Type uint32

func (r *RegisterShrommputable8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable8FieldShrommputable8Shift = 0
	RegisterShrommputable8FieldShrommputable8Mask  = 0x3
)

func (r *RegisterShrommputable8Type) GetShrommputable8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable8FieldShrommputable8Mask) >> RegisterShrommputable8FieldShrommputable8Shift)
}

func (r *RegisterShrommputable8Type) SetShrommputable8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable8FieldShrommputable8Mask)|(uint32(value)<<RegisterShrommputable8FieldShrommputable8Shift))
}

type RegisterShrommputable9Type uint32

func (r *RegisterShrommputable9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable9FieldShrommputable9Shift = 0
	RegisterShrommputable9FieldShrommputable9Mask  = 0x3
)

func (r *RegisterShrommputable9Type) GetShrommputable9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable9FieldShrommputable9Mask) >> RegisterShrommputable9FieldShrommputable9Shift)
}

func (r *RegisterShrommputable9Type) SetShrommputable9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable9FieldShrommputable9Mask)|(uint32(value)<<RegisterShrommputable9FieldShrommputable9Shift))
}

type RegisterShrommputable10Type uint32

func (r *RegisterShrommputable10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable10FieldShrommputable10Shift = 0
	RegisterShrommputable10FieldShrommputable10Mask  = 0x3
)

func (r *RegisterShrommputable10Type) GetShrommputable10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable10FieldShrommputable10Mask) >> RegisterShrommputable10FieldShrommputable10Shift)
}

func (r *RegisterShrommputable10Type) SetShrommputable10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable10FieldShrommputable10Mask)|(uint32(value)<<RegisterShrommputable10FieldShrommputable10Shift))
}

type RegisterShrommputable11Type uint32

func (r *RegisterShrommputable11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable11FieldShrommputable11Shift = 0
	RegisterShrommputable11FieldShrommputable11Mask  = 0x3
)

func (r *RegisterShrommputable11Type) GetShrommputable11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable11FieldShrommputable11Mask) >> RegisterShrommputable11FieldShrommputable11Shift)
}

func (r *RegisterShrommputable11Type) SetShrommputable11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable11FieldShrommputable11Mask)|(uint32(value)<<RegisterShrommputable11FieldShrommputable11Shift))
}

type RegisterShrommputable12Type uint32

func (r *RegisterShrommputable12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable12FieldShrommputable12Shift = 0
	RegisterShrommputable12FieldShrommputable12Mask  = 0x3
)

func (r *RegisterShrommputable12Type) GetShrommputable12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable12FieldShrommputable12Mask) >> RegisterShrommputable12FieldShrommputable12Shift)
}

func (r *RegisterShrommputable12Type) SetShrommputable12(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable12FieldShrommputable12Mask)|(uint32(value)<<RegisterShrommputable12FieldShrommputable12Shift))
}

type RegisterShrommputable13Type uint32

func (r *RegisterShrommputable13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable13FieldShrommputable13Shift = 0
	RegisterShrommputable13FieldShrommputable13Mask  = 0x3
)

func (r *RegisterShrommputable13Type) GetShrommputable13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable13FieldShrommputable13Mask) >> RegisterShrommputable13FieldShrommputable13Shift)
}

func (r *RegisterShrommputable13Type) SetShrommputable13(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable13FieldShrommputable13Mask)|(uint32(value)<<RegisterShrommputable13FieldShrommputable13Shift))
}

type RegisterShrommputable14Type uint32

func (r *RegisterShrommputable14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable14FieldShrommputable14Shift = 0
	RegisterShrommputable14FieldShrommputable14Mask  = 0x3
)

func (r *RegisterShrommputable14Type) GetShrommputable14() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable14FieldShrommputable14Mask) >> RegisterShrommputable14FieldShrommputable14Shift)
}

func (r *RegisterShrommputable14Type) SetShrommputable14(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable14FieldShrommputable14Mask)|(uint32(value)<<RegisterShrommputable14FieldShrommputable14Shift))
}

type RegisterShrommputable15Type uint32

func (r *RegisterShrommputable15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable15FieldShrommputable15Shift = 0
	RegisterShrommputable15FieldShrommputable15Mask  = 0x3
)

func (r *RegisterShrommputable15Type) GetShrommputable15() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable15FieldShrommputable15Mask) >> RegisterShrommputable15FieldShrommputable15Shift)
}

func (r *RegisterShrommputable15Type) SetShrommputable15(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable15FieldShrommputable15Mask)|(uint32(value)<<RegisterShrommputable15FieldShrommputable15Shift))
}

type RegisterShrommputable16Type uint32

func (r *RegisterShrommputable16Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable16Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable16Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable16Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable16Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable16FieldShrommputable16Shift = 0
	RegisterShrommputable16FieldShrommputable16Mask  = 0x3
)

func (r *RegisterShrommputable16Type) GetShrommputable16() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable16FieldShrommputable16Mask) >> RegisterShrommputable16FieldShrommputable16Shift)
}

func (r *RegisterShrommputable16Type) SetShrommputable16(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable16FieldShrommputable16Mask)|(uint32(value)<<RegisterShrommputable16FieldShrommputable16Shift))
}

type RegisterShrommputable17Type uint32

func (r *RegisterShrommputable17Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable17Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable17Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable17Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable17Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable17FieldShrommputable17Shift = 0
	RegisterShrommputable17FieldShrommputable17Mask  = 0x3
)

func (r *RegisterShrommputable17Type) GetShrommputable17() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable17FieldShrommputable17Mask) >> RegisterShrommputable17FieldShrommputable17Shift)
}

func (r *RegisterShrommputable17Type) SetShrommputable17(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable17FieldShrommputable17Mask)|(uint32(value)<<RegisterShrommputable17FieldShrommputable17Shift))
}

type RegisterShrommputable18Type uint32

func (r *RegisterShrommputable18Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable18Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable18Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable18Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable18Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable18FieldShrommputable18Shift = 0
	RegisterShrommputable18FieldShrommputable18Mask  = 0x3
)

func (r *RegisterShrommputable18Type) GetShrommputable18() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable18FieldShrommputable18Mask) >> RegisterShrommputable18FieldShrommputable18Shift)
}

func (r *RegisterShrommputable18Type) SetShrommputable18(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable18FieldShrommputable18Mask)|(uint32(value)<<RegisterShrommputable18FieldShrommputable18Shift))
}

type RegisterShrommputable19Type uint32

func (r *RegisterShrommputable19Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable19Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable19Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable19Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable19Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable19FieldShrommputable19Shift = 0
	RegisterShrommputable19FieldShrommputable19Mask  = 0x3
)

func (r *RegisterShrommputable19Type) GetShrommputable19() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable19FieldShrommputable19Mask) >> RegisterShrommputable19FieldShrommputable19Shift)
}

func (r *RegisterShrommputable19Type) SetShrommputable19(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable19FieldShrommputable19Mask)|(uint32(value)<<RegisterShrommputable19FieldShrommputable19Shift))
}

type RegisterShrommputable20Type uint32

func (r *RegisterShrommputable20Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable20Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable20Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable20Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable20Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable20FieldShrommputable20Shift = 0
	RegisterShrommputable20FieldShrommputable20Mask  = 0x3
)

func (r *RegisterShrommputable20Type) GetShrommputable20() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable20FieldShrommputable20Mask) >> RegisterShrommputable20FieldShrommputable20Shift)
}

func (r *RegisterShrommputable20Type) SetShrommputable20(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable20FieldShrommputable20Mask)|(uint32(value)<<RegisterShrommputable20FieldShrommputable20Shift))
}

type RegisterShrommputable21Type uint32

func (r *RegisterShrommputable21Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable21Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable21Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable21Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable21Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable21FieldShrommputable21Shift = 0
	RegisterShrommputable21FieldShrommputable21Mask  = 0x3
)

func (r *RegisterShrommputable21Type) GetShrommputable21() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable21FieldShrommputable21Mask) >> RegisterShrommputable21FieldShrommputable21Shift)
}

func (r *RegisterShrommputable21Type) SetShrommputable21(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable21FieldShrommputable21Mask)|(uint32(value)<<RegisterShrommputable21FieldShrommputable21Shift))
}

type RegisterShrommputable22Type uint32

func (r *RegisterShrommputable22Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable22Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable22Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable22Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable22Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable22FieldShrommputable22Shift = 0
	RegisterShrommputable22FieldShrommputable22Mask  = 0x3
)

func (r *RegisterShrommputable22Type) GetShrommputable22() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable22FieldShrommputable22Mask) >> RegisterShrommputable22FieldShrommputable22Shift)
}

func (r *RegisterShrommputable22Type) SetShrommputable22(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable22FieldShrommputable22Mask)|(uint32(value)<<RegisterShrommputable22FieldShrommputable22Shift))
}

type RegisterShrommputable23Type uint32

func (r *RegisterShrommputable23Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterShrommputable23Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterShrommputable23Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterShrommputable23Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterShrommputable23Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterShrommputable23FieldShrommputable23Shift = 0
	RegisterShrommputable23FieldShrommputable23Mask  = 0x3
)

func (r *RegisterShrommputable23Type) GetShrommputable23() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterShrommputable23FieldShrommputable23Mask) >> RegisterShrommputable23FieldShrommputable23Shift)
}

func (r *RegisterShrommputable23Type) SetShrommputable23(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterShrommputable23FieldShrommputable23Mask)|(uint32(value)<<RegisterShrommputable23FieldShrommputable23Shift))
}

type RegisterImmutable0Type uint32

func (r *RegisterImmutable0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImmutable0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImmutable0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImmutable0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImmutable0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImmutable0FieldImmutable0Shift = 0
	RegisterImmutable0FieldImmutable0Mask  = 0x7f
)

func (r *RegisterImmutable0Type) GetImmutable0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImmutable0FieldImmutable0Mask) >> RegisterImmutable0FieldImmutable0Shift)
}

func (r *RegisterImmutable0Type) SetImmutable0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImmutable0FieldImmutable0Mask)|(uint32(value)<<RegisterImmutable0FieldImmutable0Shift))
}

type RegisterImmutable1Type uint32

func (r *RegisterImmutable1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImmutable1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImmutable1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImmutable1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImmutable1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImmutable1FieldImmutable1Shift = 0
	RegisterImmutable1FieldImmutable1Mask  = 0x7f
)

func (r *RegisterImmutable1Type) GetImmutable1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImmutable1FieldImmutable1Mask) >> RegisterImmutable1FieldImmutable1Shift)
}

func (r *RegisterImmutable1Type) SetImmutable1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImmutable1FieldImmutable1Mask)|(uint32(value)<<RegisterImmutable1FieldImmutable1Shift))
}

type RegisterImmutable2Type uint32

func (r *RegisterImmutable2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImmutable2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImmutable2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImmutable2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImmutable2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImmutable2FieldImmutable2Shift = 0
	RegisterImmutable2FieldImmutable2Mask  = 0x7f
)

func (r *RegisterImmutable2Type) GetImmutable2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImmutable2FieldImmutable2Mask) >> RegisterImmutable2FieldImmutable2Shift)
}

func (r *RegisterImmutable2Type) SetImmutable2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImmutable2FieldImmutable2Mask)|(uint32(value)<<RegisterImmutable2FieldImmutable2Shift))
}

type RegisterImmutable3Type uint32

func (r *RegisterImmutable3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImmutable3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImmutable3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImmutable3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImmutable3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImmutable3FieldImmutable3Shift = 0
	RegisterImmutable3FieldImmutable3Mask  = 0x7f
)

func (r *RegisterImmutable3Type) GetImmutable3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImmutable3FieldImmutable3Mask) >> RegisterImmutable3FieldImmutable3Shift)
}

func (r *RegisterImmutable3Type) SetImmutable3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImmutable3FieldImmutable3Mask)|(uint32(value)<<RegisterImmutable3FieldImmutable3Shift))
}

type RegisterImmutable4Type uint32

func (r *RegisterImmutable4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImmutable4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImmutable4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImmutable4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImmutable4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImmutable4FieldImmutable4Shift = 0
	RegisterImmutable4FieldImmutable4Mask  = 0x7f
)

func (r *RegisterImmutable4Type) GetImmutable4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImmutable4FieldImmutable4Mask) >> RegisterImmutable4FieldImmutable4Shift)
}

func (r *RegisterImmutable4Type) SetImmutable4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImmutable4FieldImmutable4Mask)|(uint32(value)<<RegisterImmutable4FieldImmutable4Shift))
}

type RegisterImmutable5Type uint32

func (r *RegisterImmutable5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImmutable5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImmutable5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImmutable5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImmutable5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImmutable5FieldImmutable5Shift = 0
	RegisterImmutable5FieldImmutable5Mask  = 0x7f
)

func (r *RegisterImmutable5Type) GetImmutable5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImmutable5FieldImmutable5Mask) >> RegisterImmutable5FieldImmutable5Shift)
}

func (r *RegisterImmutable5Type) SetImmutable5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImmutable5FieldImmutable5Mask)|(uint32(value)<<RegisterImmutable5FieldImmutable5Shift))
}

type RegisterImmutable6Type uint32

func (r *RegisterImmutable6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImmutable6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImmutable6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImmutable6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImmutable6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImmutable6FieldImmutable6Shift = 0
	RegisterImmutable6FieldImmutable6Mask  = 0x7f
)

func (r *RegisterImmutable6Type) GetImmutable6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImmutable6FieldImmutable6Mask) >> RegisterImmutable6FieldImmutable6Shift)
}

func (r *RegisterImmutable6Type) SetImmutable6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImmutable6FieldImmutable6Mask)|(uint32(value)<<RegisterImmutable6FieldImmutable6Shift))
}

type RegisterImmutable7Type uint32

func (r *RegisterImmutable7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImmutable7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImmutable7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImmutable7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImmutable7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImmutable7FieldImmutable7Shift = 0
	RegisterImmutable7FieldImmutable7Mask  = 0x7f
)

func (r *RegisterImmutable7Type) GetImmutable7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImmutable7FieldImmutable7Mask) >> RegisterImmutable7FieldImmutable7Shift)
}

func (r *RegisterImmutable7Type) SetImmutable7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImmutable7FieldImmutable7Mask)|(uint32(value)<<RegisterImmutable7FieldImmutable7Shift))
}

type RegisterImmutable8Type uint32

func (r *RegisterImmutable8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImmutable8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImmutable8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImmutable8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImmutable8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImmutable8FieldImmutable8Shift = 0
	RegisterImmutable8FieldImmutable8Mask  = 0x7f
)

func (r *RegisterImmutable8Type) GetImmutable8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImmutable8FieldImmutable8Mask) >> RegisterImmutable8FieldImmutable8Shift)
}

func (r *RegisterImmutable8Type) SetImmutable8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImmutable8FieldImmutable8Mask)|(uint32(value)<<RegisterImmutable8FieldImmutable8Shift))
}

type RegisterImmutable9Type uint32

func (r *RegisterImmutable9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImmutable9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImmutable9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImmutable9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImmutable9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImmutable9FieldImmutable9Shift = 0
	RegisterImmutable9FieldImmutable9Mask  = 0x7f
)

func (r *RegisterImmutable9Type) GetImmutable9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImmutable9FieldImmutable9Mask) >> RegisterImmutable9FieldImmutable9Shift)
}

func (r *RegisterImmutable9Type) SetImmutable9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImmutable9FieldImmutable9Mask)|(uint32(value)<<RegisterImmutable9FieldImmutable9Shift))
}

type RegisterImmutable10Type uint32

func (r *RegisterImmutable10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImmutable10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImmutable10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImmutable10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImmutable10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImmutable10FieldImmutable10Shift = 0
	RegisterImmutable10FieldImmutable10Mask  = 0x7f
)

func (r *RegisterImmutable10Type) GetImmutable10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImmutable10FieldImmutable10Mask) >> RegisterImmutable10FieldImmutable10Shift)
}

func (r *RegisterImmutable10Type) SetImmutable10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImmutable10FieldImmutable10Mask)|(uint32(value)<<RegisterImmutable10FieldImmutable10Shift))
}

type RegisterImmutable11Type uint32

func (r *RegisterImmutable11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImmutable11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImmutable11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImmutable11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImmutable11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImmutable11FieldImmutable11Shift = 0
	RegisterImmutable11FieldImmutable11Mask  = 0x7f
)

func (r *RegisterImmutable11Type) GetImmutable11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImmutable11FieldImmutable11Mask) >> RegisterImmutable11FieldImmutable11Shift)
}

func (r *RegisterImmutable11Type) SetImmutable11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImmutable11FieldImmutable11Mask)|(uint32(value)<<RegisterImmutable11FieldImmutable11Shift))
}

type RegisterImmutable12Type uint32

func (r *RegisterImmutable12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImmutable12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImmutable12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImmutable12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImmutable12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImmutable12FieldImmutable12Shift = 0
	RegisterImmutable12FieldImmutable12Mask  = 0x7f
)

func (r *RegisterImmutable12Type) GetImmutable12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImmutable12FieldImmutable12Mask) >> RegisterImmutable12FieldImmutable12Shift)
}

func (r *RegisterImmutable12Type) SetImmutable12(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImmutable12FieldImmutable12Mask)|(uint32(value)<<RegisterImmutable12FieldImmutable12Shift))
}

type RegisterImmutable13Type uint32

func (r *RegisterImmutable13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImmutable13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImmutable13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImmutable13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImmutable13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImmutable13FieldImmutable13Shift = 0
	RegisterImmutable13FieldImmutable13Mask  = 0x7f
)

func (r *RegisterImmutable13Type) GetImmutable13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImmutable13FieldImmutable13Mask) >> RegisterImmutable13FieldImmutable13Shift)
}

func (r *RegisterImmutable13Type) SetImmutable13(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImmutable13FieldImmutable13Mask)|(uint32(value)<<RegisterImmutable13FieldImmutable13Shift))
}

type RegisterImmutable14Type uint32

func (r *RegisterImmutable14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImmutable14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImmutable14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImmutable14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImmutable14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImmutable14FieldImmutable14Shift = 0
	RegisterImmutable14FieldImmutable14Mask  = 0x7f
)

func (r *RegisterImmutable14Type) GetImmutable14() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImmutable14FieldImmutable14Mask) >> RegisterImmutable14FieldImmutable14Shift)
}

func (r *RegisterImmutable14Type) SetImmutable14(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImmutable14FieldImmutable14Mask)|(uint32(value)<<RegisterImmutable14FieldImmutable14Shift))
}

type RegisterImmutable15Type uint32

func (r *RegisterImmutable15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterImmutable15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterImmutable15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterImmutable15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterImmutable15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterImmutable15FieldImmutable15Shift = 0
	RegisterImmutable15FieldImmutable15Mask  = 0x7f
)

func (r *RegisterImmutable15Type) GetImmutable15() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterImmutable15FieldImmutable15Mask) >> RegisterImmutable15FieldImmutable15Shift)
}

func (r *RegisterImmutable15Type) SetImmutable15(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterImmutable15FieldImmutable15Mask)|(uint32(value)<<RegisterImmutable15FieldImmutable15Shift))
}

type RegisterDmmutable0Type uint32

func (r *RegisterDmmutable0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmmutable0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmmutable0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmmutable0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmmutable0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmmutable0FieldDmmutable0Shift = 0
	RegisterDmmutable0FieldDmmutable0Mask  = 0x7f
)

func (r *RegisterDmmutable0Type) GetDmmutable0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmmutable0FieldDmmutable0Mask) >> RegisterDmmutable0FieldDmmutable0Shift)
}

func (r *RegisterDmmutable0Type) SetDmmutable0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmmutable0FieldDmmutable0Mask)|(uint32(value)<<RegisterDmmutable0FieldDmmutable0Shift))
}

type RegisterDmmutable1Type uint32

func (r *RegisterDmmutable1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmmutable1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmmutable1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmmutable1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmmutable1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmmutable1FieldDmmutable1Shift = 0
	RegisterDmmutable1FieldDmmutable1Mask  = 0x7f
)

func (r *RegisterDmmutable1Type) GetDmmutable1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmmutable1FieldDmmutable1Mask) >> RegisterDmmutable1FieldDmmutable1Shift)
}

func (r *RegisterDmmutable1Type) SetDmmutable1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmmutable1FieldDmmutable1Mask)|(uint32(value)<<RegisterDmmutable1FieldDmmutable1Shift))
}

type RegisterDmmutable2Type uint32

func (r *RegisterDmmutable2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmmutable2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmmutable2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmmutable2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmmutable2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmmutable2FieldDmmutable2Shift = 0
	RegisterDmmutable2FieldDmmutable2Mask  = 0x7f
)

func (r *RegisterDmmutable2Type) GetDmmutable2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmmutable2FieldDmmutable2Mask) >> RegisterDmmutable2FieldDmmutable2Shift)
}

func (r *RegisterDmmutable2Type) SetDmmutable2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmmutable2FieldDmmutable2Mask)|(uint32(value)<<RegisterDmmutable2FieldDmmutable2Shift))
}

type RegisterDmmutable3Type uint32

func (r *RegisterDmmutable3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmmutable3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmmutable3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmmutable3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmmutable3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmmutable3FieldDmmutable3Shift = 0
	RegisterDmmutable3FieldDmmutable3Mask  = 0x7f
)

func (r *RegisterDmmutable3Type) GetDmmutable3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmmutable3FieldDmmutable3Mask) >> RegisterDmmutable3FieldDmmutable3Shift)
}

func (r *RegisterDmmutable3Type) SetDmmutable3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmmutable3FieldDmmutable3Mask)|(uint32(value)<<RegisterDmmutable3FieldDmmutable3Shift))
}

type RegisterDmmutable4Type uint32

func (r *RegisterDmmutable4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmmutable4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmmutable4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmmutable4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmmutable4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmmutable4FieldDmmutable4Shift = 0
	RegisterDmmutable4FieldDmmutable4Mask  = 0x7f
)

func (r *RegisterDmmutable4Type) GetDmmutable4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmmutable4FieldDmmutable4Mask) >> RegisterDmmutable4FieldDmmutable4Shift)
}

func (r *RegisterDmmutable4Type) SetDmmutable4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmmutable4FieldDmmutable4Mask)|(uint32(value)<<RegisterDmmutable4FieldDmmutable4Shift))
}

type RegisterDmmutable5Type uint32

func (r *RegisterDmmutable5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmmutable5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmmutable5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmmutable5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmmutable5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmmutable5FieldDmmutable5Shift = 0
	RegisterDmmutable5FieldDmmutable5Mask  = 0x7f
)

func (r *RegisterDmmutable5Type) GetDmmutable5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmmutable5FieldDmmutable5Mask) >> RegisterDmmutable5FieldDmmutable5Shift)
}

func (r *RegisterDmmutable5Type) SetDmmutable5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmmutable5FieldDmmutable5Mask)|(uint32(value)<<RegisterDmmutable5FieldDmmutable5Shift))
}

type RegisterDmmutable6Type uint32

func (r *RegisterDmmutable6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmmutable6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmmutable6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmmutable6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmmutable6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmmutable6FieldDmmutable6Shift = 0
	RegisterDmmutable6FieldDmmutable6Mask  = 0x7f
)

func (r *RegisterDmmutable6Type) GetDmmutable6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmmutable6FieldDmmutable6Mask) >> RegisterDmmutable6FieldDmmutable6Shift)
}

func (r *RegisterDmmutable6Type) SetDmmutable6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmmutable6FieldDmmutable6Mask)|(uint32(value)<<RegisterDmmutable6FieldDmmutable6Shift))
}

type RegisterDmmutable7Type uint32

func (r *RegisterDmmutable7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmmutable7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmmutable7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmmutable7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmmutable7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmmutable7FieldDmmutable7Shift = 0
	RegisterDmmutable7FieldDmmutable7Mask  = 0x7f
)

func (r *RegisterDmmutable7Type) GetDmmutable7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmmutable7FieldDmmutable7Mask) >> RegisterDmmutable7FieldDmmutable7Shift)
}

func (r *RegisterDmmutable7Type) SetDmmutable7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmmutable7FieldDmmutable7Mask)|(uint32(value)<<RegisterDmmutable7FieldDmmutable7Shift))
}

type RegisterDmmutable8Type uint32

func (r *RegisterDmmutable8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmmutable8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmmutable8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmmutable8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmmutable8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmmutable8FieldDmmutable8Shift = 0
	RegisterDmmutable8FieldDmmutable8Mask  = 0x7f
)

func (r *RegisterDmmutable8Type) GetDmmutable8() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmmutable8FieldDmmutable8Mask) >> RegisterDmmutable8FieldDmmutable8Shift)
}

func (r *RegisterDmmutable8Type) SetDmmutable8(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmmutable8FieldDmmutable8Mask)|(uint32(value)<<RegisterDmmutable8FieldDmmutable8Shift))
}

type RegisterDmmutable9Type uint32

func (r *RegisterDmmutable9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmmutable9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmmutable9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmmutable9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmmutable9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmmutable9FieldDmmutable9Shift = 0
	RegisterDmmutable9FieldDmmutable9Mask  = 0x7f
)

func (r *RegisterDmmutable9Type) GetDmmutable9() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmmutable9FieldDmmutable9Mask) >> RegisterDmmutable9FieldDmmutable9Shift)
}

func (r *RegisterDmmutable9Type) SetDmmutable9(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmmutable9FieldDmmutable9Mask)|(uint32(value)<<RegisterDmmutable9FieldDmmutable9Shift))
}

type RegisterDmmutable10Type uint32

func (r *RegisterDmmutable10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmmutable10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmmutable10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmmutable10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmmutable10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmmutable10FieldDmmutable10Shift = 0
	RegisterDmmutable10FieldDmmutable10Mask  = 0x7f
)

func (r *RegisterDmmutable10Type) GetDmmutable10() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmmutable10FieldDmmutable10Mask) >> RegisterDmmutable10FieldDmmutable10Shift)
}

func (r *RegisterDmmutable10Type) SetDmmutable10(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmmutable10FieldDmmutable10Mask)|(uint32(value)<<RegisterDmmutable10FieldDmmutable10Shift))
}

type RegisterDmmutable11Type uint32

func (r *RegisterDmmutable11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmmutable11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmmutable11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmmutable11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmmutable11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmmutable11FieldDmmutable11Shift = 0
	RegisterDmmutable11FieldDmmutable11Mask  = 0x7f
)

func (r *RegisterDmmutable11Type) GetDmmutable11() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmmutable11FieldDmmutable11Mask) >> RegisterDmmutable11FieldDmmutable11Shift)
}

func (r *RegisterDmmutable11Type) SetDmmutable11(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmmutable11FieldDmmutable11Mask)|(uint32(value)<<RegisterDmmutable11FieldDmmutable11Shift))
}

type RegisterDmmutable12Type uint32

func (r *RegisterDmmutable12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmmutable12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmmutable12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmmutable12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmmutable12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmmutable12FieldDmmutable12Shift = 0
	RegisterDmmutable12FieldDmmutable12Mask  = 0x7f
)

func (r *RegisterDmmutable12Type) GetDmmutable12() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmmutable12FieldDmmutable12Mask) >> RegisterDmmutable12FieldDmmutable12Shift)
}

func (r *RegisterDmmutable12Type) SetDmmutable12(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmmutable12FieldDmmutable12Mask)|(uint32(value)<<RegisterDmmutable12FieldDmmutable12Shift))
}

type RegisterDmmutable13Type uint32

func (r *RegisterDmmutable13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmmutable13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmmutable13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmmutable13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmmutable13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmmutable13FieldDmmutable13Shift = 0
	RegisterDmmutable13FieldDmmutable13Mask  = 0x7f
)

func (r *RegisterDmmutable13Type) GetDmmutable13() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmmutable13FieldDmmutable13Mask) >> RegisterDmmutable13FieldDmmutable13Shift)
}

func (r *RegisterDmmutable13Type) SetDmmutable13(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmmutable13FieldDmmutable13Mask)|(uint32(value)<<RegisterDmmutable13FieldDmmutable13Shift))
}

type RegisterDmmutable14Type uint32

func (r *RegisterDmmutable14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmmutable14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmmutable14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmmutable14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmmutable14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmmutable14FieldDmmutable14Shift = 0
	RegisterDmmutable14FieldDmmutable14Mask  = 0x7f
)

func (r *RegisterDmmutable14Type) GetDmmutable14() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmmutable14FieldDmmutable14Mask) >> RegisterDmmutable14FieldDmmutable14Shift)
}

func (r *RegisterDmmutable14Type) SetDmmutable14(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmmutable14FieldDmmutable14Mask)|(uint32(value)<<RegisterDmmutable14FieldDmmutable14Shift))
}

type RegisterDmmutable15Type uint32

func (r *RegisterDmmutable15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmmutable15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmmutable15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmmutable15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmmutable15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmmutable15FieldDmmutable15Shift = 0
	RegisterDmmutable15FieldDmmutable15Mask  = 0x7f
)

func (r *RegisterDmmutable15Type) GetDmmutable15() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDmmutable15FieldDmmutable15Mask) >> RegisterDmmutable15FieldDmmutable15Shift)
}

func (r *RegisterDmmutable15Type) SetDmmutable15(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDmmutable15FieldDmmutable15Mask)|(uint32(value)<<RegisterDmmutable15FieldDmmutable15Shift))
}

type RegisterProintrusionctrlType uint32

func (r *RegisterProintrusionctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProintrusionctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProintrusionctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProintrusionctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProintrusionctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProintrusionctrlFieldProintrusionrecordresetnShift = 0
	RegisterProintrusionctrlFieldProintrusionrecordresetnMask  = 0x1
)

func (r *RegisterProintrusionctrlType) GetProintrusionrecordresetn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterProintrusionctrlFieldProintrusionrecordresetnMask) != 0
}

func (r *RegisterProintrusionctrlType) SetProintrusionrecordresetn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterProintrusionctrlFieldProintrusionrecordresetnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterProintrusionctrlFieldProintrusionrecordresetnMask)
	}
}

type RegisterProintrusionstatusType uint32

func (r *RegisterProintrusionstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProintrusionstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProintrusionstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProintrusionstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProintrusionstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProintrusionstatusFieldProintrusionrecordShift = 0
	RegisterProintrusionstatusFieldProintrusionrecordMask  = 0xf
)

func (r *RegisterProintrusionstatusType) GetProintrusionrecord() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProintrusionstatusFieldProintrusionrecordMask) >> RegisterProintrusionstatusFieldProintrusionrecordShift)
}

type RegisterAppintrusionctrlType uint32

func (r *RegisterAppintrusionctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppintrusionctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppintrusionctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppintrusionctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppintrusionctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppintrusionctrlFieldAppintrusionrecordresetnShift = 0
	RegisterAppintrusionctrlFieldAppintrusionrecordresetnMask  = 0x1
)

func (r *RegisterAppintrusionctrlType) GetAppintrusionrecordresetn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterAppintrusionctrlFieldAppintrusionrecordresetnMask) != 0
}

func (r *RegisterAppintrusionctrlType) SetAppintrusionrecordresetn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterAppintrusionctrlFieldAppintrusionrecordresetnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterAppintrusionctrlFieldAppintrusionrecordresetnMask)
	}
}

type RegisterAppintrusionstatusType uint32

func (r *RegisterAppintrusionstatusType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppintrusionstatusType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppintrusionstatusType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppintrusionstatusType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppintrusionstatusType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppintrusionstatusFieldAppintrusionrecordShift = 0
	RegisterAppintrusionstatusFieldAppintrusionrecordMask  = 0xf
)

func (r *RegisterAppintrusionstatusType) GetAppintrusionrecord() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppintrusionstatusFieldAppintrusionrecordMask) >> RegisterAppintrusionstatusFieldAppintrusionrecordShift)
}

type RegisterFrontendmempdType uint32

func (r *RegisterFrontendmempdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFrontendmempdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFrontendmempdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFrontendmempdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFrontendmempdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFrontendmempdFieldAgcmemforcepuShift = 0
	RegisterFrontendmempdFieldAgcmemforcepuMask  = 0x1
)

func (r *RegisterFrontendmempdType) GetAgcmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldAgcmemforcepuMask) != 0
}

func (r *RegisterFrontendmempdType) SetAgcmemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrontendmempdFieldAgcmemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrontendmempdFieldAgcmemforcepuMask)
	}
}

const (
	RegisterFrontendmempdFieldAgcmemforcepdShift = 1
	RegisterFrontendmempdFieldAgcmemforcepdMask  = 0x2
)

func (r *RegisterFrontendmempdType) GetAgcmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldAgcmemforcepdMask) != 0
}

func (r *RegisterFrontendmempdType) SetAgcmemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrontendmempdFieldAgcmemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrontendmempdFieldAgcmemforcepdMask)
	}
}

const (
	RegisterFrontendmempdFieldPbusmemforcepuShift = 2
	RegisterFrontendmempdFieldPbusmemforcepuMask  = 0x4
)

func (r *RegisterFrontendmempdType) GetPbusmemforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldPbusmemforcepuMask) != 0
}

func (r *RegisterFrontendmempdType) SetPbusmemforcepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrontendmempdFieldPbusmemforcepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrontendmempdFieldPbusmemforcepuMask)
	}
}

const (
	RegisterFrontendmempdFieldPbusmemforcepdShift = 3
	RegisterFrontendmempdFieldPbusmemforcepdMask  = 0x8
)

func (r *RegisterFrontendmempdType) GetPbusmemforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFrontendmempdFieldPbusmemforcepdMask) != 0
}

func (r *RegisterFrontendmempdType) SetPbusmemforcepd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFrontendmempdFieldPbusmemforcepdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFrontendmempdFieldPbusmemforcepdMask)
	}
}

type RegisterMmuiaintenType uint32

func (r *RegisterMmuiaintenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMmuiaintenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMmuiaintenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMmuiaintenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMmuiaintenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMmuiaintenFieldMmuiaintenShift = 0
	RegisterMmuiaintenFieldMmuiaintenMask  = 0xffffff
)

func (r *RegisterMmuiaintenType) GetMmuiainten() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMmuiaintenFieldMmuiaintenMask) >> RegisterMmuiaintenFieldMmuiaintenShift)
}

func (r *RegisterMmuiaintenType) SetMmuiainten(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMmuiaintenFieldMmuiaintenMask)|(uint32(value)<<RegisterMmuiaintenFieldMmuiaintenShift))
}

type RegisterMpuiaintenType uint32

func (r *RegisterMpuiaintenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMpuiaintenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMpuiaintenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMpuiaintenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMpuiaintenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMpuiaintenFieldMpuiaintenShift = 0
	RegisterMpuiaintenFieldMpuiaintenMask  = 0x1ffff
)

func (r *RegisterMpuiaintenType) GetMpuiainten() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterMpuiaintenFieldMpuiaintenMask) >> RegisterMpuiaintenFieldMpuiaintenShift)
}

func (r *RegisterMpuiaintenType) SetMpuiainten(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMpuiaintenFieldMpuiaintenMask)|(uint32(value)<<RegisterMpuiaintenFieldMpuiaintenShift))
}

type RegisterCacheiaintenType uint32

func (r *RegisterCacheiaintenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCacheiaintenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCacheiaintenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCacheiaintenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCacheiaintenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCacheiaintenFieldCacheiaintenShift = 0
	RegisterCacheiaintenFieldCacheiaintenMask  = 0xfffffff
)

// GetCacheiainten Interrupt enable bits for various invalid cache access reasons
func (r *RegisterCacheiaintenType) GetCacheiainten() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterCacheiaintenFieldCacheiaintenMask) >> RegisterCacheiaintenFieldCacheiaintenShift)
}

// SetCacheiainten Interrupt enable bits for various invalid cache access reasons
func (r *RegisterCacheiaintenType) SetCacheiainten(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCacheiaintenFieldCacheiaintenMask)|(uint32(value)<<RegisterCacheiaintenFieldCacheiaintenShift))
}

const (
	RegisterCacheiaintenFieldCacheiaintappdrom0Shift = 0
	RegisterCacheiaintenFieldCacheiaintappdrom0Mask  = 0x1
)

// GetCacheiaintappdrom0 APP CPU invalid access to DROM0 when cache is disabled
func (r *RegisterCacheiaintenType) GetCacheiaintappdrom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheiaintenFieldCacheiaintappdrom0Mask) != 0
}

// SetCacheiaintappdrom0 APP CPU invalid access to DROM0 when cache is disabled
func (r *RegisterCacheiaintenType) SetCacheiaintappdrom0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheiaintenFieldCacheiaintappdrom0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheiaintenFieldCacheiaintappdrom0Mask)
	}
}

const (
	RegisterCacheiaintenFieldCacheiaintappiram0Shift = 1
	RegisterCacheiaintenFieldCacheiaintappiram0Mask  = 0x2
)

// GetCacheiaintappiram0 APP CPU invalid access to IRAM0 when cache is disabled
func (r *RegisterCacheiaintenType) GetCacheiaintappiram0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheiaintenFieldCacheiaintappiram0Mask) != 0
}

// SetCacheiaintappiram0 APP CPU invalid access to IRAM0 when cache is disabled
func (r *RegisterCacheiaintenType) SetCacheiaintappiram0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheiaintenFieldCacheiaintappiram0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheiaintenFieldCacheiaintappiram0Mask)
	}
}

const (
	RegisterCacheiaintenFieldCacheiaintappiram1Shift = 2
	RegisterCacheiaintenFieldCacheiaintappiram1Mask  = 0x4
)

// GetCacheiaintappiram1 APP CPU invalid access to IRAM1 when cache is disabled
func (r *RegisterCacheiaintenType) GetCacheiaintappiram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheiaintenFieldCacheiaintappiram1Mask) != 0
}

// SetCacheiaintappiram1 APP CPU invalid access to IRAM1 when cache is disabled
func (r *RegisterCacheiaintenType) SetCacheiaintappiram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheiaintenFieldCacheiaintappiram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheiaintenFieldCacheiaintappiram1Mask)
	}
}

const (
	RegisterCacheiaintenFieldCacheiaintappirom0Shift = 3
	RegisterCacheiaintenFieldCacheiaintappirom0Mask  = 0x8
)

// GetCacheiaintappirom0 APP CPU invalid access to IROM0 when cache is disabled
func (r *RegisterCacheiaintenType) GetCacheiaintappirom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheiaintenFieldCacheiaintappirom0Mask) != 0
}

// SetCacheiaintappirom0 APP CPU invalid access to IROM0 when cache is disabled
func (r *RegisterCacheiaintenType) SetCacheiaintappirom0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheiaintenFieldCacheiaintappirom0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheiaintenFieldCacheiaintappirom0Mask)
	}
}

const (
	RegisterCacheiaintenFieldCacheiaintappdram1Shift = 4
	RegisterCacheiaintenFieldCacheiaintappdram1Mask  = 0x10
)

// GetCacheiaintappdram1 APP CPU invalid access to DRAM1 when cache is disabled
func (r *RegisterCacheiaintenType) GetCacheiaintappdram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheiaintenFieldCacheiaintappdram1Mask) != 0
}

// SetCacheiaintappdram1 APP CPU invalid access to DRAM1 when cache is disabled
func (r *RegisterCacheiaintenType) SetCacheiaintappdram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheiaintenFieldCacheiaintappdram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheiaintenFieldCacheiaintappdram1Mask)
	}
}

const (
	RegisterCacheiaintenFieldCacheiaintappoppositeShift = 5
	RegisterCacheiaintenFieldCacheiaintappoppositeMask  = 0x20
)

// GetCacheiaintappopposite APP CPU invalid access to APP CPU cache when cache disabled
func (r *RegisterCacheiaintenType) GetCacheiaintappopposite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheiaintenFieldCacheiaintappoppositeMask) != 0
}

// SetCacheiaintappopposite APP CPU invalid access to APP CPU cache when cache disabled
func (r *RegisterCacheiaintenType) SetCacheiaintappopposite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheiaintenFieldCacheiaintappoppositeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheiaintenFieldCacheiaintappoppositeMask)
	}
}

const (
	RegisterCacheiaintenFieldCacheiaintprodrom0Shift = 14
	RegisterCacheiaintenFieldCacheiaintprodrom0Mask  = 0x4000
)

// GetCacheiaintprodrom0 PRO CPU invalid access to DROM0 when cache is disabled
func (r *RegisterCacheiaintenType) GetCacheiaintprodrom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheiaintenFieldCacheiaintprodrom0Mask) != 0
}

// SetCacheiaintprodrom0 PRO CPU invalid access to DROM0 when cache is disabled
func (r *RegisterCacheiaintenType) SetCacheiaintprodrom0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheiaintenFieldCacheiaintprodrom0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheiaintenFieldCacheiaintprodrom0Mask)
	}
}

const (
	RegisterCacheiaintenFieldCacheiaintproiram0Shift = 15
	RegisterCacheiaintenFieldCacheiaintproiram0Mask  = 0x8000
)

// GetCacheiaintproiram0 PRO CPU invalid access to IRAM0 when cache is disabled
func (r *RegisterCacheiaintenType) GetCacheiaintproiram0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheiaintenFieldCacheiaintproiram0Mask) != 0
}

// SetCacheiaintproiram0 PRO CPU invalid access to IRAM0 when cache is disabled
func (r *RegisterCacheiaintenType) SetCacheiaintproiram0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheiaintenFieldCacheiaintproiram0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheiaintenFieldCacheiaintproiram0Mask)
	}
}

const (
	RegisterCacheiaintenFieldCacheiaintproiram1Shift = 16
	RegisterCacheiaintenFieldCacheiaintproiram1Mask  = 0x10000
)

// GetCacheiaintproiram1 PRO CPU invalid access to IRAM1 when cache is disabled
func (r *RegisterCacheiaintenType) GetCacheiaintproiram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheiaintenFieldCacheiaintproiram1Mask) != 0
}

// SetCacheiaintproiram1 PRO CPU invalid access to IRAM1 when cache is disabled
func (r *RegisterCacheiaintenType) SetCacheiaintproiram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheiaintenFieldCacheiaintproiram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheiaintenFieldCacheiaintproiram1Mask)
	}
}

const (
	RegisterCacheiaintenFieldCacheiaintproirom0Shift = 17
	RegisterCacheiaintenFieldCacheiaintproirom0Mask  = 0x20000
)

// GetCacheiaintproirom0 PRO CPU invalid access to IROM0 when cache is disabled
func (r *RegisterCacheiaintenType) GetCacheiaintproirom0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheiaintenFieldCacheiaintproirom0Mask) != 0
}

// SetCacheiaintproirom0 PRO CPU invalid access to IROM0 when cache is disabled
func (r *RegisterCacheiaintenType) SetCacheiaintproirom0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheiaintenFieldCacheiaintproirom0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheiaintenFieldCacheiaintproirom0Mask)
	}
}

const (
	RegisterCacheiaintenFieldCacheiaintprodram1Shift = 18
	RegisterCacheiaintenFieldCacheiaintprodram1Mask  = 0x40000
)

// GetCacheiaintprodram1 PRO CPU invalid access to DRAM1 when cache is disabled
func (r *RegisterCacheiaintenType) GetCacheiaintprodram1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheiaintenFieldCacheiaintprodram1Mask) != 0
}

// SetCacheiaintprodram1 PRO CPU invalid access to DRAM1 when cache is disabled
func (r *RegisterCacheiaintenType) SetCacheiaintprodram1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheiaintenFieldCacheiaintprodram1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheiaintenFieldCacheiaintprodram1Mask)
	}
}

const (
	RegisterCacheiaintenFieldCacheiaintprooppositeShift = 19
	RegisterCacheiaintenFieldCacheiaintprooppositeMask  = 0x80000
)

// GetCacheiaintproopposite PRO CPU invalid access to APP CPU cache when cache disabled
func (r *RegisterCacheiaintenType) GetCacheiaintproopposite() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCacheiaintenFieldCacheiaintprooppositeMask) != 0
}

// SetCacheiaintproopposite PRO CPU invalid access to APP CPU cache when cache disabled
func (r *RegisterCacheiaintenType) SetCacheiaintproopposite(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCacheiaintenFieldCacheiaintprooppositeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCacheiaintenFieldCacheiaintprooppositeMask)
	}
}

type RegisterSecurebootctrlType uint32

func (r *RegisterSecurebootctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSecurebootctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSecurebootctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSecurebootctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSecurebootctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSecurebootctrlFieldSwbootloaderselShift = 0
	RegisterSecurebootctrlFieldSwbootloaderselMask  = 0x1
)

func (r *RegisterSecurebootctrlType) GetSwbootloadersel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSecurebootctrlFieldSwbootloaderselMask) != 0
}

func (r *RegisterSecurebootctrlType) SetSwbootloadersel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSecurebootctrlFieldSwbootloaderselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSecurebootctrlFieldSwbootloaderselMask)
	}
}

type RegisterSpidmachanselType uint32

func (r *RegisterSpidmachanselType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSpidmachanselType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSpidmachanselType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSpidmachanselType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSpidmachanselType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSpidmachanselFieldSpi1dmachanselShift = 0
	RegisterSpidmachanselFieldSpi1dmachanselMask  = 0x3
)

func (r *RegisterSpidmachanselType) GetSpi1dmachansel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpidmachanselFieldSpi1dmachanselMask) >> RegisterSpidmachanselFieldSpi1dmachanselShift)
}

func (r *RegisterSpidmachanselType) SetSpi1dmachansel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpidmachanselFieldSpi1dmachanselMask)|(uint32(value)<<RegisterSpidmachanselFieldSpi1dmachanselShift))
}

const (
	RegisterSpidmachanselFieldSpi2dmachanselShift = 2
	RegisterSpidmachanselFieldSpi2dmachanselMask  = 0xc
)

func (r *RegisterSpidmachanselType) GetSpi2dmachansel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpidmachanselFieldSpi2dmachanselMask) >> RegisterSpidmachanselFieldSpi2dmachanselShift)
}

func (r *RegisterSpidmachanselType) SetSpi2dmachansel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpidmachanselFieldSpi2dmachanselMask)|(uint32(value)<<RegisterSpidmachanselFieldSpi2dmachanselShift))
}

const (
	RegisterSpidmachanselFieldSpi3dmachanselShift = 4
	RegisterSpidmachanselFieldSpi3dmachanselMask  = 0x30
)

func (r *RegisterSpidmachanselType) GetSpi3dmachansel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSpidmachanselFieldSpi3dmachanselMask) >> RegisterSpidmachanselFieldSpi3dmachanselShift)
}

func (r *RegisterSpidmachanselType) SetSpi3dmachansel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSpidmachanselFieldSpi3dmachanselMask)|(uint32(value)<<RegisterSpidmachanselFieldSpi3dmachanselShift))
}

type RegisterProvecbasectrlType uint32

func (r *RegisterProvecbasectrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProvecbasectrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProvecbasectrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProvecbasectrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProvecbasectrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProvecbasectrlFieldProoutvecbaseselShift = 0
	RegisterProvecbasectrlFieldProoutvecbaseselMask  = 0x3
)

func (r *RegisterProvecbasectrlType) GetProoutvecbasesel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterProvecbasectrlFieldProoutvecbaseselMask) >> RegisterProvecbasectrlFieldProoutvecbaseselShift)
}

func (r *RegisterProvecbasectrlType) SetProoutvecbasesel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProvecbasectrlFieldProoutvecbaseselMask)|(uint32(value)<<RegisterProvecbasectrlFieldProoutvecbaseselShift))
}

type RegisterProvecbasesetType uint32

func (r *RegisterProvecbasesetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterProvecbasesetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterProvecbasesetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterProvecbasesetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterProvecbasesetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterProvecbasesetFieldProoutvecbaseShift = 0
	RegisterProvecbasesetFieldProoutvecbaseMask  = 0x3fffff
)

func (r *RegisterProvecbasesetType) GetProoutvecbase() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterProvecbasesetFieldProoutvecbaseMask) >> RegisterProvecbasesetFieldProoutvecbaseShift)
}

func (r *RegisterProvecbasesetType) SetProoutvecbase(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterProvecbasesetFieldProoutvecbaseMask)|(uint32(value)<<RegisterProvecbasesetFieldProoutvecbaseShift))
}

type RegisterAppvecbasectrlType uint32

func (r *RegisterAppvecbasectrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppvecbasectrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppvecbasectrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppvecbasectrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppvecbasectrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppvecbasectrlFieldAppoutvecbaseselShift = 0
	RegisterAppvecbasectrlFieldAppoutvecbaseselMask  = 0x3
)

func (r *RegisterAppvecbasectrlType) GetAppoutvecbasesel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterAppvecbasectrlFieldAppoutvecbaseselMask) >> RegisterAppvecbasectrlFieldAppoutvecbaseselShift)
}

func (r *RegisterAppvecbasectrlType) SetAppoutvecbasesel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppvecbasectrlFieldAppoutvecbaseselMask)|(uint32(value)<<RegisterAppvecbasectrlFieldAppoutvecbaseselShift))
}

type RegisterAppvecbasesetType uint32

func (r *RegisterAppvecbasesetType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterAppvecbasesetType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterAppvecbasesetType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterAppvecbasesetType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterAppvecbasesetType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterAppvecbasesetFieldAppoutvecbaseShift = 0
	RegisterAppvecbasesetFieldAppoutvecbaseMask  = 0x3fffff
)

func (r *RegisterAppvecbasesetType) GetAppoutvecbase() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterAppvecbasesetFieldAppoutvecbaseMask) >> RegisterAppvecbasesetFieldAppoutvecbaseShift)
}

func (r *RegisterAppvecbasesetType) SetAppoutvecbase(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterAppvecbasesetFieldAppoutvecbaseMask)|(uint32(value)<<RegisterAppvecbasesetFieldAppoutvecbaseShift))
}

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
	RegisterDateFieldDateMask  = 0xfffffff
)

func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
