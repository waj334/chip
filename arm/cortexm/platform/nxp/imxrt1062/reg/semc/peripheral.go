//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package semc

import (
	"unsafe"
	"volatile"
)

var (
	Semc = (*_semc)(unsafe.Pointer(uintptr(0x402f0000)))
)

type _semc struct {
	Mcr      RegisterMcrType
	Iocr     RegisterIocrType
	Bmcr0    RegisterBmcr0Type
	Bmcr1    RegisterBmcr1Type
	Br0      RegisterBr0Type
	Br1      RegisterBr1Type
	Br2      RegisterBr2Type
	Br3      RegisterBr3Type
	Br4      RegisterBr4Type
	Br5      RegisterBr5Type
	Br6      RegisterBr6Type
	Br7      RegisterBr7Type
	Br8      RegisterBr8Type
	Dllcr    RegisterDllcrType
	Inten    RegisterIntenType
	Intr     RegisterIntrType
	Sdramcr0 RegisterSdramcr0Type
	Sdramcr1 RegisterSdramcr1Type
	Sdramcr2 RegisterSdramcr2Type
	Sdramcr3 RegisterSdramcr3Type
	Nandcr0  RegisterNandcr0Type
	Nandcr1  RegisterNandcr1Type
	Nandcr2  RegisterNandcr2Type
	Nandcr3  RegisterNandcr3Type
	Norcr0   RegisterNorcr0Type
	Norcr1   RegisterNorcr1Type
	Norcr2   RegisterNorcr2Type
	Norcr3   RegisterNorcr3Type
	Sramcr0  RegisterSramcr0Type
	Sramcr1  RegisterSramcr1Type
	Sramcr2  RegisterSramcr2Type
	Sramcr3  RegisterSramcr3Type
	Dbicr0   RegisterDbicr0Type
	Dbicr1   RegisterDbicr1Type
	_        [8]byte
	Ipcr0    RegisterIpcr0Type
	Ipcr1    RegisterIpcr1Type
	Ipcr2    RegisterIpcr2Type
	Ipcmd    RegisterIpcmdType
	Iptxdat  RegisterIptxdatType
	_        [12]byte
	Iprxdat  RegisterIprxdatType
	_        [12]byte
	Sts0     RegisterSts0Type
	Sts1     RegisterSts1Type
	Sts2     RegisterSts2Type
	Sts3     RegisterSts3Type
	Sts4     RegisterSts4Type
	Sts5     RegisterSts5Type
	Sts6     RegisterSts6Type
	Sts7     RegisterSts7Type
	Sts8     RegisterSts8Type
	Sts9     RegisterSts9Type
	Sts10    RegisterSts10Type
	Sts11    RegisterSts11Type
	Sts12    RegisterSts12Type
	Sts13    RegisterSts13Type
	Sts14    RegisterSts14Type
	Sts15    RegisterSts15Type
}

// RegisterMcrType Module Control Register
type RegisterMcrType uint32

func (r *RegisterMcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterMcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterMcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterMcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterMcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterMcrFieldSwrstShift = 0
	RegisterMcrFieldSwrstMask  = 0x1
)

// GetSwrst Software Reset
func (r *RegisterMcrType) GetSwrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldSwrstMask) != 0
}

// SetSwrst Software Reset
func (r *RegisterMcrType) SetSwrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldSwrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldSwrstMask)
	}
}

type RegisterMcrFieldMdisEnumType bool

const (
	// RegisterMcrFieldMdisEnumMdis_0 Module enabled
	RegisterMcrFieldMdisEnumMdis_0 RegisterMcrFieldMdisEnumType = false

	// RegisterMcrFieldMdisEnumMdis_1 Module disabled.
	RegisterMcrFieldMdisEnumMdis_1 RegisterMcrFieldMdisEnumType = true

	RegisterMcrFieldMdisShift = 1
	RegisterMcrFieldMdisMask  = 0x2
)

// GetMdis Module Disable
func (r *RegisterMcrType) GetMdis() RegisterMcrFieldMdisEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldMdisMask) != 0
}

// SetMdis Module Disable
func (r *RegisterMcrType) SetMdis(value RegisterMcrFieldMdisEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldMdisMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldMdisMask)
	}
}

type RegisterMcrFieldDqsmdEnumType bool

const (
	// RegisterMcrFieldDqsmdEnumDqsmd_0 Dummy read strobe loopbacked internally
	RegisterMcrFieldDqsmdEnumDqsmd_0 RegisterMcrFieldDqsmdEnumType = false

	// RegisterMcrFieldDqsmdEnumDqsmd_1 Dummy read strobe loopbacked from DQS pad or DLL delay chain. Details information at descriptions of DQSSEL bit.
	RegisterMcrFieldDqsmdEnumDqsmd_1 RegisterMcrFieldDqsmdEnumType = true

	RegisterMcrFieldDqsmdShift = 2
	RegisterMcrFieldDqsmdMask  = 0x4
)

// GetDqsmd DQS (read strobe) mode
func (r *RegisterMcrType) GetDqsmd() RegisterMcrFieldDqsmdEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldDqsmdMask) != 0
}

// SetDqsmd DQS (read strobe) mode
func (r *RegisterMcrType) SetDqsmd(value RegisterMcrFieldDqsmdEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldDqsmdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldDqsmdMask)
	}
}

type RegisterMcrFieldWpol0EnumType bool

const (
	// RegisterMcrFieldWpol0EnumWpol0_0 Low active
	RegisterMcrFieldWpol0EnumWpol0_0 RegisterMcrFieldWpol0EnumType = false

	// RegisterMcrFieldWpol0EnumWpol0_1 High active
	RegisterMcrFieldWpol0EnumWpol0_1 RegisterMcrFieldWpol0EnumType = true

	RegisterMcrFieldWpol0Shift = 6
	RegisterMcrFieldWpol0Mask  = 0x40
)

// GetWpol0 WAIT/RDY# polarity for NOR/PSRAM
func (r *RegisterMcrType) GetWpol0() RegisterMcrFieldWpol0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldWpol0Mask) != 0
}

// SetWpol0 WAIT/RDY# polarity for NOR/PSRAM
func (r *RegisterMcrType) SetWpol0(value RegisterMcrFieldWpol0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldWpol0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldWpol0Mask)
	}
}

type RegisterMcrFieldWpol1EnumType bool

const (
	// RegisterMcrFieldWpol1EnumWpol1_0 Low active
	RegisterMcrFieldWpol1EnumWpol1_0 RegisterMcrFieldWpol1EnumType = false

	// RegisterMcrFieldWpol1EnumWpol1_1 High active
	RegisterMcrFieldWpol1EnumWpol1_1 RegisterMcrFieldWpol1EnumType = true

	RegisterMcrFieldWpol1Shift = 7
	RegisterMcrFieldWpol1Mask  = 0x80
)

// GetWpol1 WAIT/RDY# polarity for NAND
func (r *RegisterMcrType) GetWpol1() RegisterMcrFieldWpol1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldWpol1Mask) != 0
}

// SetWpol1 WAIT/RDY# polarity for NAND
func (r *RegisterMcrType) SetWpol1(value RegisterMcrFieldWpol1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldWpol1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldWpol1Mask)
	}
}

type RegisterMcrFieldDqsselEnumType bool

const (
	// RegisterMcrFieldDqsselEnumDqssel_0 SDRAM/NOR/SRAM read clock source is from DQS pad in synchronous mode.
	RegisterMcrFieldDqsselEnumDqssel_0 RegisterMcrFieldDqsselEnumType = false

	// RegisterMcrFieldDqsselEnumDqssel_1 SDRAM/NOR/SRAM read clock source is from DLL delay chain in synchronous mode.
	RegisterMcrFieldDqsselEnumDqssel_1 RegisterMcrFieldDqsselEnumType = true

	RegisterMcrFieldDqsselShift = 10
	RegisterMcrFieldDqsselMask  = 0x400
)

// GetDqssel Select DQS source when DQSMD and DLLSEL both set.
func (r *RegisterMcrType) GetDqssel() RegisterMcrFieldDqsselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldDqsselMask) != 0
}

// SetDqssel Select DQS source when DQSMD and DLLSEL both set.
func (r *RegisterMcrType) SetDqssel(value RegisterMcrFieldDqsselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldDqsselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldDqsselMask)
	}
}

type RegisterMcrFieldDllselEnumType bool

const (
	// RegisterMcrFieldDllselEnumDllsel_0 DLL delay chain clock input is from NAND device's DQS pad. For NAND synchronous mode only.
	RegisterMcrFieldDllselEnumDllsel_0 RegisterMcrFieldDllselEnumType = false

	// RegisterMcrFieldDllselEnumDllsel_1 DLL delay chain clock input is from internal clock. For SDRAM, NOR and SRAM synchronous mode only.
	RegisterMcrFieldDllselEnumDllsel_1 RegisterMcrFieldDllselEnumType = true

	RegisterMcrFieldDllselShift = 11
	RegisterMcrFieldDllselMask  = 0x800
)

// GetDllsel Select DLL delay chain clock input.
func (r *RegisterMcrType) GetDllsel() RegisterMcrFieldDllselEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldDllselMask) != 0
}

// SetDllsel Select DLL delay chain clock input.
func (r *RegisterMcrType) SetDllsel(value RegisterMcrFieldDllselEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterMcrFieldDllselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldDllselMask)
	}
}

const (
	RegisterMcrFieldCtoShift = 16
	RegisterMcrFieldCtoMask  = 0xff0000
)

// GetCto Command Execution timeout cycles
func (r *RegisterMcrType) GetCto() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldCtoMask) >> RegisterMcrFieldCtoShift)
}

// SetCto Command Execution timeout cycles
func (r *RegisterMcrType) SetCto(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldCtoMask)|(uint32(value)<<RegisterMcrFieldCtoShift))
}

type RegisterMcrFieldBtoEnumType uint8

const (
	// RegisterMcrFieldBtoEnumBto_0 255*1
	RegisterMcrFieldBtoEnumBto_0 RegisterMcrFieldBtoEnumType = 0x0

	// RegisterMcrFieldBtoEnumBto_1 255*2 - 255*2^30
	RegisterMcrFieldBtoEnumBto_1 RegisterMcrFieldBtoEnumType = 0x1

	// RegisterMcrFieldBtoEnumBto_2 255*2 - 255*2^30
	RegisterMcrFieldBtoEnumBto_2 RegisterMcrFieldBtoEnumType = 0x2

	// RegisterMcrFieldBtoEnumBto_3 255*2 - 255*2^30
	RegisterMcrFieldBtoEnumBto_3 RegisterMcrFieldBtoEnumType = 0x3

	// RegisterMcrFieldBtoEnumBto_4 255*2 - 255*2^30
	RegisterMcrFieldBtoEnumBto_4 RegisterMcrFieldBtoEnumType = 0x4

	// RegisterMcrFieldBtoEnumBto_5 255*2 - 255*2^30
	RegisterMcrFieldBtoEnumBto_5 RegisterMcrFieldBtoEnumType = 0x5

	// RegisterMcrFieldBtoEnumBto_6 255*2 - 255*2^30
	RegisterMcrFieldBtoEnumBto_6 RegisterMcrFieldBtoEnumType = 0x6

	// RegisterMcrFieldBtoEnumBto_7 255*2 - 255*2^30
	RegisterMcrFieldBtoEnumBto_7 RegisterMcrFieldBtoEnumType = 0x7

	// RegisterMcrFieldBtoEnumBto_8 255*2 - 255*2^30
	RegisterMcrFieldBtoEnumBto_8 RegisterMcrFieldBtoEnumType = 0x8

	// RegisterMcrFieldBtoEnumBto_9 255*2 - 255*2^30
	RegisterMcrFieldBtoEnumBto_9 RegisterMcrFieldBtoEnumType = 0x9

	// RegisterMcrFieldBtoEnumBto_31 255*2^31
	RegisterMcrFieldBtoEnumBto_31 RegisterMcrFieldBtoEnumType = 0x1f

	RegisterMcrFieldBtoShift = 24
	RegisterMcrFieldBtoMask  = 0x1f000000
)

// GetBto Bus timeout cycles
func (r *RegisterMcrType) GetBto() RegisterMcrFieldBtoEnumType {
	return RegisterMcrFieldBtoEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterMcrFieldBtoMask) >> RegisterMcrFieldBtoShift)
}

// SetBto Bus timeout cycles
func (r *RegisterMcrType) SetBto(value RegisterMcrFieldBtoEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterMcrFieldBtoMask)|(uint32(value)<<RegisterMcrFieldBtoShift))
}

// RegisterIocrType IO Mux Control Register
type RegisterIocrType uint32

func (r *RegisterIocrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIocrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIocrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIocrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIocrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIocrFieldMux_a8EnumType uint8

const (
	// RegisterIocrFieldMuxa8EnumMux_a8_0 SDRAM Address bit (A8)
	RegisterIocrFieldMuxa8EnumMux_a8_0 RegisterIocrFieldMux_a8EnumType = 0x0

	// RegisterIocrFieldMuxa8EnumMux_a8_1 NAND CE#
	RegisterIocrFieldMuxa8EnumMux_a8_1 RegisterIocrFieldMux_a8EnumType = 0x1

	// RegisterIocrFieldMuxa8EnumMux_a8_2 NOR CE#
	RegisterIocrFieldMuxa8EnumMux_a8_2 RegisterIocrFieldMux_a8EnumType = 0x2

	// RegisterIocrFieldMuxa8EnumMux_a8_3 PSRAM CE#
	RegisterIocrFieldMuxa8EnumMux_a8_3 RegisterIocrFieldMux_a8EnumType = 0x3

	// RegisterIocrFieldMuxa8EnumMux_a8_4 DBI CSX
	RegisterIocrFieldMuxa8EnumMux_a8_4 RegisterIocrFieldMux_a8EnumType = 0x4

	// RegisterIocrFieldMuxa8EnumMux_a8_5 SDRAM Address bit (A8)
	RegisterIocrFieldMuxa8EnumMux_a8_5 RegisterIocrFieldMux_a8EnumType = 0x5

	// RegisterIocrFieldMuxa8EnumMux_a8_6 SDRAM Address bit (A8)
	RegisterIocrFieldMuxa8EnumMux_a8_6 RegisterIocrFieldMux_a8EnumType = 0x6

	// RegisterIocrFieldMuxa8EnumMux_a8_7 SDRAM Address bit (A8)
	RegisterIocrFieldMuxa8EnumMux_a8_7 RegisterIocrFieldMux_a8EnumType = 0x7

	RegisterIocrFieldMuxa8Shift = 0
	RegisterIocrFieldMuxa8Mask  = 0x7
)

// GetMuxa8 SEMC_A8 output selection
func (r *RegisterIocrType) GetMuxa8() RegisterIocrFieldMux_a8EnumType {
	return RegisterIocrFieldMux_a8EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIocrFieldMuxa8Mask) >> RegisterIocrFieldMuxa8Shift)
}

// SetMuxa8 SEMC_A8 output selection
func (r *RegisterIocrType) SetMuxa8(value RegisterIocrFieldMux_a8EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIocrFieldMuxa8Mask)|(uint32(value)<<RegisterIocrFieldMuxa8Shift))
}

type RegisterIocrFieldMux_csx0EnumType uint8

const (
	// RegisterIocrFieldMuxcsx0EnumMux_csx0_0 NOR/PSRAM Address bit 24 (A24)
	RegisterIocrFieldMuxcsx0EnumMux_csx0_0 RegisterIocrFieldMux_csx0EnumType = 0x0

	// RegisterIocrFieldMuxcsx0EnumMux_csx0_1 SDRAM CS1
	RegisterIocrFieldMuxcsx0EnumMux_csx0_1 RegisterIocrFieldMux_csx0EnumType = 0x1

	// RegisterIocrFieldMuxcsx0EnumMux_csx0_2 SDRAM CS2
	RegisterIocrFieldMuxcsx0EnumMux_csx0_2 RegisterIocrFieldMux_csx0EnumType = 0x2

	// RegisterIocrFieldMuxcsx0EnumMux_csx0_3 SDRAM CS3
	RegisterIocrFieldMuxcsx0EnumMux_csx0_3 RegisterIocrFieldMux_csx0EnumType = 0x3

	// RegisterIocrFieldMuxcsx0EnumMux_csx0_4 NAND CE#
	RegisterIocrFieldMuxcsx0EnumMux_csx0_4 RegisterIocrFieldMux_csx0EnumType = 0x4

	// RegisterIocrFieldMuxcsx0EnumMux_csx0_5 NOR CE#
	RegisterIocrFieldMuxcsx0EnumMux_csx0_5 RegisterIocrFieldMux_csx0EnumType = 0x5

	// RegisterIocrFieldMuxcsx0EnumMux_csx0_6 PSRAM CE#
	RegisterIocrFieldMuxcsx0EnumMux_csx0_6 RegisterIocrFieldMux_csx0EnumType = 0x6

	// RegisterIocrFieldMuxcsx0EnumMux_csx0_7 DBI CSX
	RegisterIocrFieldMuxcsx0EnumMux_csx0_7 RegisterIocrFieldMux_csx0EnumType = 0x7

	RegisterIocrFieldMuxcsx0Shift = 3
	RegisterIocrFieldMuxcsx0Mask  = 0x38
)

// GetMuxcsx0 SEMC_CSX0 output selection
func (r *RegisterIocrType) GetMuxcsx0() RegisterIocrFieldMux_csx0EnumType {
	return RegisterIocrFieldMux_csx0EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIocrFieldMuxcsx0Mask) >> RegisterIocrFieldMuxcsx0Shift)
}

// SetMuxcsx0 SEMC_CSX0 output selection
func (r *RegisterIocrType) SetMuxcsx0(value RegisterIocrFieldMux_csx0EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIocrFieldMuxcsx0Mask)|(uint32(value)<<RegisterIocrFieldMuxcsx0Shift))
}

type RegisterIocrFieldMux_csx1EnumType uint8

const (
	// RegisterIocrFieldMuxcsx1EnumMux_csx1_0 NOR/PSRAM Address bit 25 (A25)
	RegisterIocrFieldMuxcsx1EnumMux_csx1_0 RegisterIocrFieldMux_csx1EnumType = 0x0

	// RegisterIocrFieldMuxcsx1EnumMux_csx1_1 SDRAM CS1
	RegisterIocrFieldMuxcsx1EnumMux_csx1_1 RegisterIocrFieldMux_csx1EnumType = 0x1

	// RegisterIocrFieldMuxcsx1EnumMux_csx1_2 SDRAM CS2
	RegisterIocrFieldMuxcsx1EnumMux_csx1_2 RegisterIocrFieldMux_csx1EnumType = 0x2

	// RegisterIocrFieldMuxcsx1EnumMux_csx1_3 SDRAM CS3
	RegisterIocrFieldMuxcsx1EnumMux_csx1_3 RegisterIocrFieldMux_csx1EnumType = 0x3

	// RegisterIocrFieldMuxcsx1EnumMux_csx1_4 NAND CE#
	RegisterIocrFieldMuxcsx1EnumMux_csx1_4 RegisterIocrFieldMux_csx1EnumType = 0x4

	// RegisterIocrFieldMuxcsx1EnumMux_csx1_5 NOR CE#
	RegisterIocrFieldMuxcsx1EnumMux_csx1_5 RegisterIocrFieldMux_csx1EnumType = 0x5

	// RegisterIocrFieldMuxcsx1EnumMux_csx1_6 PSRAM CE#
	RegisterIocrFieldMuxcsx1EnumMux_csx1_6 RegisterIocrFieldMux_csx1EnumType = 0x6

	// RegisterIocrFieldMuxcsx1EnumMux_csx1_7 DBI CSX
	RegisterIocrFieldMuxcsx1EnumMux_csx1_7 RegisterIocrFieldMux_csx1EnumType = 0x7

	RegisterIocrFieldMuxcsx1Shift = 6
	RegisterIocrFieldMuxcsx1Mask  = 0x1c0
)

// GetMuxcsx1 SEMC_CSX1 output selection
func (r *RegisterIocrType) GetMuxcsx1() RegisterIocrFieldMux_csx1EnumType {
	return RegisterIocrFieldMux_csx1EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIocrFieldMuxcsx1Mask) >> RegisterIocrFieldMuxcsx1Shift)
}

// SetMuxcsx1 SEMC_CSX1 output selection
func (r *RegisterIocrType) SetMuxcsx1(value RegisterIocrFieldMux_csx1EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIocrFieldMuxcsx1Mask)|(uint32(value)<<RegisterIocrFieldMuxcsx1Shift))
}

type RegisterIocrFieldMux_csx2EnumType uint8

const (
	// RegisterIocrFieldMuxcsx2EnumMux_csx2_0 NOR/PSRAM Address bit 26 (A26)
	RegisterIocrFieldMuxcsx2EnumMux_csx2_0 RegisterIocrFieldMux_csx2EnumType = 0x0

	// RegisterIocrFieldMuxcsx2EnumMux_csx2_1 SDRAM CS1
	RegisterIocrFieldMuxcsx2EnumMux_csx2_1 RegisterIocrFieldMux_csx2EnumType = 0x1

	// RegisterIocrFieldMuxcsx2EnumMux_csx2_2 SDRAM CS2
	RegisterIocrFieldMuxcsx2EnumMux_csx2_2 RegisterIocrFieldMux_csx2EnumType = 0x2

	// RegisterIocrFieldMuxcsx2EnumMux_csx2_3 SDRAM CS3
	RegisterIocrFieldMuxcsx2EnumMux_csx2_3 RegisterIocrFieldMux_csx2EnumType = 0x3

	// RegisterIocrFieldMuxcsx2EnumMux_csx2_4 NAND CE#
	RegisterIocrFieldMuxcsx2EnumMux_csx2_4 RegisterIocrFieldMux_csx2EnumType = 0x4

	// RegisterIocrFieldMuxcsx2EnumMux_csx2_5 NOR CE#
	RegisterIocrFieldMuxcsx2EnumMux_csx2_5 RegisterIocrFieldMux_csx2EnumType = 0x5

	// RegisterIocrFieldMuxcsx2EnumMux_csx2_6 PSRAM CE#
	RegisterIocrFieldMuxcsx2EnumMux_csx2_6 RegisterIocrFieldMux_csx2EnumType = 0x6

	// RegisterIocrFieldMuxcsx2EnumMux_csx2_7 DBI CSX
	RegisterIocrFieldMuxcsx2EnumMux_csx2_7 RegisterIocrFieldMux_csx2EnumType = 0x7

	RegisterIocrFieldMuxcsx2Shift = 9
	RegisterIocrFieldMuxcsx2Mask  = 0xe00
)

// GetMuxcsx2 SEMC_CSX2 output selection
func (r *RegisterIocrType) GetMuxcsx2() RegisterIocrFieldMux_csx2EnumType {
	return RegisterIocrFieldMux_csx2EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIocrFieldMuxcsx2Mask) >> RegisterIocrFieldMuxcsx2Shift)
}

// SetMuxcsx2 SEMC_CSX2 output selection
func (r *RegisterIocrType) SetMuxcsx2(value RegisterIocrFieldMux_csx2EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIocrFieldMuxcsx2Mask)|(uint32(value)<<RegisterIocrFieldMuxcsx2Shift))
}

type RegisterIocrFieldMux_csx3EnumType uint8

const (
	// RegisterIocrFieldMuxcsx3EnumMux_csx3_0 NOR/PSRAM Address bit 27 (A27)
	RegisterIocrFieldMuxcsx3EnumMux_csx3_0 RegisterIocrFieldMux_csx3EnumType = 0x0

	// RegisterIocrFieldMuxcsx3EnumMux_csx3_1 SDRAM CS1
	RegisterIocrFieldMuxcsx3EnumMux_csx3_1 RegisterIocrFieldMux_csx3EnumType = 0x1

	// RegisterIocrFieldMuxcsx3EnumMux_csx3_2 SDRAM CS2
	RegisterIocrFieldMuxcsx3EnumMux_csx3_2 RegisterIocrFieldMux_csx3EnumType = 0x2

	// RegisterIocrFieldMuxcsx3EnumMux_csx3_3 SDRAM CS3
	RegisterIocrFieldMuxcsx3EnumMux_csx3_3 RegisterIocrFieldMux_csx3EnumType = 0x3

	// RegisterIocrFieldMuxcsx3EnumMux_csx3_4 NAND CE#
	RegisterIocrFieldMuxcsx3EnumMux_csx3_4 RegisterIocrFieldMux_csx3EnumType = 0x4

	// RegisterIocrFieldMuxcsx3EnumMux_csx3_5 NOR CE#
	RegisterIocrFieldMuxcsx3EnumMux_csx3_5 RegisterIocrFieldMux_csx3EnumType = 0x5

	// RegisterIocrFieldMuxcsx3EnumMux_csx3_6 PSRAM CE#
	RegisterIocrFieldMuxcsx3EnumMux_csx3_6 RegisterIocrFieldMux_csx3EnumType = 0x6

	// RegisterIocrFieldMuxcsx3EnumMux_csx3_7 DBI CSX
	RegisterIocrFieldMuxcsx3EnumMux_csx3_7 RegisterIocrFieldMux_csx3EnumType = 0x7

	RegisterIocrFieldMuxcsx3Shift = 12
	RegisterIocrFieldMuxcsx3Mask  = 0x7000
)

// GetMuxcsx3 SEMC_CSX3 output selection
func (r *RegisterIocrType) GetMuxcsx3() RegisterIocrFieldMux_csx3EnumType {
	return RegisterIocrFieldMux_csx3EnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIocrFieldMuxcsx3Mask) >> RegisterIocrFieldMuxcsx3Shift)
}

// SetMuxcsx3 SEMC_CSX3 output selection
func (r *RegisterIocrType) SetMuxcsx3(value RegisterIocrFieldMux_csx3EnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIocrFieldMuxcsx3Mask)|(uint32(value)<<RegisterIocrFieldMuxcsx3Shift))
}

type RegisterIocrFieldMux_rdyEnumType uint8

const (
	// RegisterIocrFieldMuxrdyEnumMux_rdy_0 NAND Ready/Wait# input
	RegisterIocrFieldMuxrdyEnumMux_rdy_0 RegisterIocrFieldMux_rdyEnumType = 0x0

	// RegisterIocrFieldMuxrdyEnumMux_rdy_1 SDRAM CS1
	RegisterIocrFieldMuxrdyEnumMux_rdy_1 RegisterIocrFieldMux_rdyEnumType = 0x1

	// RegisterIocrFieldMuxrdyEnumMux_rdy_2 SDRAM CS2
	RegisterIocrFieldMuxrdyEnumMux_rdy_2 RegisterIocrFieldMux_rdyEnumType = 0x2

	// RegisterIocrFieldMuxrdyEnumMux_rdy_3 SDRAM CS3
	RegisterIocrFieldMuxrdyEnumMux_rdy_3 RegisterIocrFieldMux_rdyEnumType = 0x3

	// RegisterIocrFieldMuxrdyEnumMux_rdy_4 NOR CE#
	RegisterIocrFieldMuxrdyEnumMux_rdy_4 RegisterIocrFieldMux_rdyEnumType = 0x4

	// RegisterIocrFieldMuxrdyEnumMux_rdy_5 PSRAM CE#
	RegisterIocrFieldMuxrdyEnumMux_rdy_5 RegisterIocrFieldMux_rdyEnumType = 0x5

	// RegisterIocrFieldMuxrdyEnumMux_rdy_6 DBI CSX
	RegisterIocrFieldMuxrdyEnumMux_rdy_6 RegisterIocrFieldMux_rdyEnumType = 0x6

	// RegisterIocrFieldMuxrdyEnumMux_rdy_7 NOR/PSRAM Address bit 27
	RegisterIocrFieldMuxrdyEnumMux_rdy_7 RegisterIocrFieldMux_rdyEnumType = 0x7

	RegisterIocrFieldMuxrdyShift = 15
	RegisterIocrFieldMuxrdyMask  = 0x38000
)

// GetMuxrdy SEMC_RDY function selection
func (r *RegisterIocrType) GetMuxrdy() RegisterIocrFieldMux_rdyEnumType {
	return RegisterIocrFieldMux_rdyEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIocrFieldMuxrdyMask) >> RegisterIocrFieldMuxrdyShift)
}

// SetMuxrdy SEMC_RDY function selection
func (r *RegisterIocrType) SetMuxrdy(value RegisterIocrFieldMux_rdyEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIocrFieldMuxrdyMask)|(uint32(value)<<RegisterIocrFieldMuxrdyShift))
}

type RegisterIocrFieldMux_clkx0EnumType bool

const (
	// RegisterIocrFieldMuxclkx0EnumMux_clkx0_0 NOR clock
	RegisterIocrFieldMuxclkx0EnumMux_clkx0_0 RegisterIocrFieldMux_clkx0EnumType = false

	// RegisterIocrFieldMuxclkx0EnumMux_clkx0_1 SRAM clock
	RegisterIocrFieldMuxclkx0EnumMux_clkx0_1 RegisterIocrFieldMux_clkx0EnumType = true

	RegisterIocrFieldMuxclkx0Shift = 24
	RegisterIocrFieldMuxclkx0Mask  = 0x1000000
)

// GetMuxclkx0 SEMC_CLKX0 function selection
func (r *RegisterIocrType) GetMuxclkx0() RegisterIocrFieldMux_clkx0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIocrFieldMuxclkx0Mask) != 0
}

// SetMuxclkx0 SEMC_CLKX0 function selection
func (r *RegisterIocrType) SetMuxclkx0(value RegisterIocrFieldMux_clkx0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIocrFieldMuxclkx0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIocrFieldMuxclkx0Mask)
	}
}

type RegisterIocrFieldMux_clkx1EnumType bool

const (
	// RegisterIocrFieldMuxclkx1EnumMux_clkx1_0 NOR clock
	RegisterIocrFieldMuxclkx1EnumMux_clkx1_0 RegisterIocrFieldMux_clkx1EnumType = false

	// RegisterIocrFieldMuxclkx1EnumMux_clkx1_1 SRAM clock
	RegisterIocrFieldMuxclkx1EnumMux_clkx1_1 RegisterIocrFieldMux_clkx1EnumType = true

	RegisterIocrFieldMuxclkx1Shift = 25
	RegisterIocrFieldMuxclkx1Mask  = 0x2000000
)

// GetMuxclkx1 SEMC_CLKX1 function selection
func (r *RegisterIocrType) GetMuxclkx1() RegisterIocrFieldMux_clkx1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIocrFieldMuxclkx1Mask) != 0
}

// SetMuxclkx1 SEMC_CLKX1 function selection
func (r *RegisterIocrType) SetMuxclkx1(value RegisterIocrFieldMux_clkx1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIocrFieldMuxclkx1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIocrFieldMuxclkx1Mask)
	}
}

// RegisterBmcr0Type Master Bus (AXI) Control Register 0
type RegisterBmcr0Type uint32

func (r *RegisterBmcr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBmcr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBmcr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBmcr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBmcr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBmcr0FieldWqosShift = 0
	RegisterBmcr0FieldWqosMask  = 0xf
)

// GetWqos Weight of QoS
func (r *RegisterBmcr0Type) GetWqos() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBmcr0FieldWqosMask) >> RegisterBmcr0FieldWqosShift)
}

// SetWqos Weight of QoS
func (r *RegisterBmcr0Type) SetWqos(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBmcr0FieldWqosMask)|(uint32(value)<<RegisterBmcr0FieldWqosShift))
}

const (
	RegisterBmcr0FieldWageShift = 4
	RegisterBmcr0FieldWageMask  = 0xf0
)

// GetWage Weight of Aging
func (r *RegisterBmcr0Type) GetWage() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBmcr0FieldWageMask) >> RegisterBmcr0FieldWageShift)
}

// SetWage Weight of Aging
func (r *RegisterBmcr0Type) SetWage(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBmcr0FieldWageMask)|(uint32(value)<<RegisterBmcr0FieldWageShift))
}

const (
	RegisterBmcr0FieldWshShift = 8
	RegisterBmcr0FieldWshMask  = 0xff00
)

// GetWsh Weight of Slave Hit (no read/write switch)
func (r *RegisterBmcr0Type) GetWsh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBmcr0FieldWshMask) >> RegisterBmcr0FieldWshShift)
}

// SetWsh Weight of Slave Hit (no read/write switch)
func (r *RegisterBmcr0Type) SetWsh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBmcr0FieldWshMask)|(uint32(value)<<RegisterBmcr0FieldWshShift))
}

const (
	RegisterBmcr0FieldWrwsShift = 16
	RegisterBmcr0FieldWrwsMask  = 0xff0000
)

// GetWrws Weight of Slave Hit (Read/Write switch)
func (r *RegisterBmcr0Type) GetWrws() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBmcr0FieldWrwsMask) >> RegisterBmcr0FieldWrwsShift)
}

// SetWrws Weight of Slave Hit (Read/Write switch)
func (r *RegisterBmcr0Type) SetWrws(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBmcr0FieldWrwsMask)|(uint32(value)<<RegisterBmcr0FieldWrwsShift))
}

// RegisterBmcr1Type Master Bus (AXI) Control Register 1
type RegisterBmcr1Type uint32

func (r *RegisterBmcr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBmcr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBmcr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBmcr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBmcr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBmcr1FieldWqosShift = 0
	RegisterBmcr1FieldWqosMask  = 0xf
)

// GetWqos Weight of QoS
func (r *RegisterBmcr1Type) GetWqos() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBmcr1FieldWqosMask) >> RegisterBmcr1FieldWqosShift)
}

// SetWqos Weight of QoS
func (r *RegisterBmcr1Type) SetWqos(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBmcr1FieldWqosMask)|(uint32(value)<<RegisterBmcr1FieldWqosShift))
}

const (
	RegisterBmcr1FieldWageShift = 4
	RegisterBmcr1FieldWageMask  = 0xf0
)

// GetWage Weight of Aging
func (r *RegisterBmcr1Type) GetWage() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBmcr1FieldWageMask) >> RegisterBmcr1FieldWageShift)
}

// SetWage Weight of Aging
func (r *RegisterBmcr1Type) SetWage(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBmcr1FieldWageMask)|(uint32(value)<<RegisterBmcr1FieldWageShift))
}

const (
	RegisterBmcr1FieldWphShift = 8
	RegisterBmcr1FieldWphMask  = 0xff00
)

// GetWph Weight of Page Hit
func (r *RegisterBmcr1Type) GetWph() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBmcr1FieldWphMask) >> RegisterBmcr1FieldWphShift)
}

// SetWph Weight of Page Hit
func (r *RegisterBmcr1Type) SetWph(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBmcr1FieldWphMask)|(uint32(value)<<RegisterBmcr1FieldWphShift))
}

const (
	RegisterBmcr1FieldWrwsShift = 16
	RegisterBmcr1FieldWrwsMask  = 0xff0000
)

// GetWrws Weight of Read/Write switch
func (r *RegisterBmcr1Type) GetWrws() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBmcr1FieldWrwsMask) >> RegisterBmcr1FieldWrwsShift)
}

// SetWrws Weight of Read/Write switch
func (r *RegisterBmcr1Type) SetWrws(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBmcr1FieldWrwsMask)|(uint32(value)<<RegisterBmcr1FieldWrwsShift))
}

const (
	RegisterBmcr1FieldWbrShift = 24
	RegisterBmcr1FieldWbrMask  = 0xff000000
)

// GetWbr Weight of Bank Rotation
func (r *RegisterBmcr1Type) GetWbr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBmcr1FieldWbrMask) >> RegisterBmcr1FieldWbrShift)
}

// SetWbr Weight of Bank Rotation
func (r *RegisterBmcr1Type) SetWbr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBmcr1FieldWbrMask)|(uint32(value)<<RegisterBmcr1FieldWbrShift))
}

// RegisterBr0Type Base Register 0 (For SDRAM CS0 device)
type RegisterBr0Type uint32

func (r *RegisterBr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBr0FieldVldShift = 0
	RegisterBr0FieldVldMask  = 0x1
)

// GetVld Valid
func (r *RegisterBr0Type) GetVld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBr0FieldVldMask) != 0
}

// SetVld Valid
func (r *RegisterBr0Type) SetVld(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBr0FieldVldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBr0FieldVldMask)
	}
}

type RegisterBr0FieldMsEnumType uint8

const (
	// RegisterBr0FieldMsEnumMs_0 4KB
	RegisterBr0FieldMsEnumMs_0 RegisterBr0FieldMsEnumType = 0x0

	// RegisterBr0FieldMsEnumMs_1 8KB
	RegisterBr0FieldMsEnumMs_1 RegisterBr0FieldMsEnumType = 0x1

	// RegisterBr0FieldMsEnumMs_2 16KB
	RegisterBr0FieldMsEnumMs_2 RegisterBr0FieldMsEnumType = 0x2

	// RegisterBr0FieldMsEnumMs_3 32KB
	RegisterBr0FieldMsEnumMs_3 RegisterBr0FieldMsEnumType = 0x3

	// RegisterBr0FieldMsEnumMs_4 64KB
	RegisterBr0FieldMsEnumMs_4 RegisterBr0FieldMsEnumType = 0x4

	// RegisterBr0FieldMsEnumMs_5 128KB
	RegisterBr0FieldMsEnumMs_5 RegisterBr0FieldMsEnumType = 0x5

	// RegisterBr0FieldMsEnumMs_6 256KB
	RegisterBr0FieldMsEnumMs_6 RegisterBr0FieldMsEnumType = 0x6

	// RegisterBr0FieldMsEnumMs_7 512KB
	RegisterBr0FieldMsEnumMs_7 RegisterBr0FieldMsEnumType = 0x7

	// RegisterBr0FieldMsEnumMs_8 1MB
	RegisterBr0FieldMsEnumMs_8 RegisterBr0FieldMsEnumType = 0x8

	// RegisterBr0FieldMsEnumMs_9 2MB
	RegisterBr0FieldMsEnumMs_9 RegisterBr0FieldMsEnumType = 0x9

	// RegisterBr0FieldMsEnumMs_10 4MB
	RegisterBr0FieldMsEnumMs_10 RegisterBr0FieldMsEnumType = 0xa

	// RegisterBr0FieldMsEnumMs_11 8MB
	RegisterBr0FieldMsEnumMs_11 RegisterBr0FieldMsEnumType = 0xb

	// RegisterBr0FieldMsEnumMs_12 16MB
	RegisterBr0FieldMsEnumMs_12 RegisterBr0FieldMsEnumType = 0xc

	// RegisterBr0FieldMsEnumMs_13 32MB
	RegisterBr0FieldMsEnumMs_13 RegisterBr0FieldMsEnumType = 0xd

	// RegisterBr0FieldMsEnumMs_14 64MB
	RegisterBr0FieldMsEnumMs_14 RegisterBr0FieldMsEnumType = 0xe

	// RegisterBr0FieldMsEnumMs_15 128MB
	RegisterBr0FieldMsEnumMs_15 RegisterBr0FieldMsEnumType = 0xf

	// RegisterBr0FieldMsEnumMs_16 256MB
	RegisterBr0FieldMsEnumMs_16 RegisterBr0FieldMsEnumType = 0x10

	// RegisterBr0FieldMsEnumMs_17 512MB
	RegisterBr0FieldMsEnumMs_17 RegisterBr0FieldMsEnumType = 0x11

	// RegisterBr0FieldMsEnumMs_18 1GB
	RegisterBr0FieldMsEnumMs_18 RegisterBr0FieldMsEnumType = 0x12

	// RegisterBr0FieldMsEnumMs_19 2GB
	RegisterBr0FieldMsEnumMs_19 RegisterBr0FieldMsEnumType = 0x13

	// RegisterBr0FieldMsEnumMs_20 4GB
	RegisterBr0FieldMsEnumMs_20 RegisterBr0FieldMsEnumType = 0x14

	// RegisterBr0FieldMsEnumMs_21 4GB
	RegisterBr0FieldMsEnumMs_21 RegisterBr0FieldMsEnumType = 0x15

	// RegisterBr0FieldMsEnumMs_22 4GB
	RegisterBr0FieldMsEnumMs_22 RegisterBr0FieldMsEnumType = 0x16

	// RegisterBr0FieldMsEnumMs_23 4GB
	RegisterBr0FieldMsEnumMs_23 RegisterBr0FieldMsEnumType = 0x17

	// RegisterBr0FieldMsEnumMs_24 4GB
	RegisterBr0FieldMsEnumMs_24 RegisterBr0FieldMsEnumType = 0x18

	// RegisterBr0FieldMsEnumMs_25 4GB
	RegisterBr0FieldMsEnumMs_25 RegisterBr0FieldMsEnumType = 0x19

	// RegisterBr0FieldMsEnumMs_26 4GB
	RegisterBr0FieldMsEnumMs_26 RegisterBr0FieldMsEnumType = 0x1a

	// RegisterBr0FieldMsEnumMs_27 4GB
	RegisterBr0FieldMsEnumMs_27 RegisterBr0FieldMsEnumType = 0x1b

	// RegisterBr0FieldMsEnumMs_28 4GB
	RegisterBr0FieldMsEnumMs_28 RegisterBr0FieldMsEnumType = 0x1c

	// RegisterBr0FieldMsEnumMs_29 4GB
	RegisterBr0FieldMsEnumMs_29 RegisterBr0FieldMsEnumType = 0x1d

	// RegisterBr0FieldMsEnumMs_30 4GB
	RegisterBr0FieldMsEnumMs_30 RegisterBr0FieldMsEnumType = 0x1e

	// RegisterBr0FieldMsEnumMs_31 4GB
	RegisterBr0FieldMsEnumMs_31 RegisterBr0FieldMsEnumType = 0x1f

	RegisterBr0FieldMsShift = 1
	RegisterBr0FieldMsMask  = 0x3e
)

// GetMs Memory size
func (r *RegisterBr0Type) GetMs() RegisterBr0FieldMsEnumType {
	return RegisterBr0FieldMsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBr0FieldMsMask) >> RegisterBr0FieldMsShift)
}

// SetMs Memory size
func (r *RegisterBr0Type) SetMs(value RegisterBr0FieldMsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr0FieldMsMask)|(uint32(value)<<RegisterBr0FieldMsShift))
}

const (
	RegisterBr0FieldBaShift = 12
	RegisterBr0FieldBaMask  = 0xfffff000
)

// GetBa Base Address
func (r *RegisterBr0Type) GetBa() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBr0FieldBaMask) >> RegisterBr0FieldBaShift)
}

// SetBa Base Address
func (r *RegisterBr0Type) SetBa(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr0FieldBaMask)|(uint32(value)<<RegisterBr0FieldBaShift))
}

// RegisterBr1Type Base Register 1 (For SDRAM CS1 device)
type RegisterBr1Type uint32

func (r *RegisterBr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBr1FieldVldShift = 0
	RegisterBr1FieldVldMask  = 0x1
)

// GetVld Valid
func (r *RegisterBr1Type) GetVld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBr1FieldVldMask) != 0
}

// SetVld Valid
func (r *RegisterBr1Type) SetVld(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBr1FieldVldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBr1FieldVldMask)
	}
}

type RegisterBr1FieldMsEnumType uint8

const (
	// RegisterBr1FieldMsEnumMs_0 4KB
	RegisterBr1FieldMsEnumMs_0 RegisterBr1FieldMsEnumType = 0x0

	// RegisterBr1FieldMsEnumMs_1 8KB
	RegisterBr1FieldMsEnumMs_1 RegisterBr1FieldMsEnumType = 0x1

	// RegisterBr1FieldMsEnumMs_2 16KB
	RegisterBr1FieldMsEnumMs_2 RegisterBr1FieldMsEnumType = 0x2

	// RegisterBr1FieldMsEnumMs_3 32KB
	RegisterBr1FieldMsEnumMs_3 RegisterBr1FieldMsEnumType = 0x3

	// RegisterBr1FieldMsEnumMs_4 64KB
	RegisterBr1FieldMsEnumMs_4 RegisterBr1FieldMsEnumType = 0x4

	// RegisterBr1FieldMsEnumMs_5 128KB
	RegisterBr1FieldMsEnumMs_5 RegisterBr1FieldMsEnumType = 0x5

	// RegisterBr1FieldMsEnumMs_6 256KB
	RegisterBr1FieldMsEnumMs_6 RegisterBr1FieldMsEnumType = 0x6

	// RegisterBr1FieldMsEnumMs_7 512KB
	RegisterBr1FieldMsEnumMs_7 RegisterBr1FieldMsEnumType = 0x7

	// RegisterBr1FieldMsEnumMs_8 1MB
	RegisterBr1FieldMsEnumMs_8 RegisterBr1FieldMsEnumType = 0x8

	// RegisterBr1FieldMsEnumMs_9 2MB
	RegisterBr1FieldMsEnumMs_9 RegisterBr1FieldMsEnumType = 0x9

	// RegisterBr1FieldMsEnumMs_10 4MB
	RegisterBr1FieldMsEnumMs_10 RegisterBr1FieldMsEnumType = 0xa

	// RegisterBr1FieldMsEnumMs_11 8MB
	RegisterBr1FieldMsEnumMs_11 RegisterBr1FieldMsEnumType = 0xb

	// RegisterBr1FieldMsEnumMs_12 16MB
	RegisterBr1FieldMsEnumMs_12 RegisterBr1FieldMsEnumType = 0xc

	// RegisterBr1FieldMsEnumMs_13 32MB
	RegisterBr1FieldMsEnumMs_13 RegisterBr1FieldMsEnumType = 0xd

	// RegisterBr1FieldMsEnumMs_14 64MB
	RegisterBr1FieldMsEnumMs_14 RegisterBr1FieldMsEnumType = 0xe

	// RegisterBr1FieldMsEnumMs_15 128MB
	RegisterBr1FieldMsEnumMs_15 RegisterBr1FieldMsEnumType = 0xf

	// RegisterBr1FieldMsEnumMs_16 256MB
	RegisterBr1FieldMsEnumMs_16 RegisterBr1FieldMsEnumType = 0x10

	// RegisterBr1FieldMsEnumMs_17 512MB
	RegisterBr1FieldMsEnumMs_17 RegisterBr1FieldMsEnumType = 0x11

	// RegisterBr1FieldMsEnumMs_18 1GB
	RegisterBr1FieldMsEnumMs_18 RegisterBr1FieldMsEnumType = 0x12

	// RegisterBr1FieldMsEnumMs_19 2GB
	RegisterBr1FieldMsEnumMs_19 RegisterBr1FieldMsEnumType = 0x13

	// RegisterBr1FieldMsEnumMs_20 4GB
	RegisterBr1FieldMsEnumMs_20 RegisterBr1FieldMsEnumType = 0x14

	// RegisterBr1FieldMsEnumMs_21 4GB
	RegisterBr1FieldMsEnumMs_21 RegisterBr1FieldMsEnumType = 0x15

	// RegisterBr1FieldMsEnumMs_22 4GB
	RegisterBr1FieldMsEnumMs_22 RegisterBr1FieldMsEnumType = 0x16

	// RegisterBr1FieldMsEnumMs_23 4GB
	RegisterBr1FieldMsEnumMs_23 RegisterBr1FieldMsEnumType = 0x17

	// RegisterBr1FieldMsEnumMs_24 4GB
	RegisterBr1FieldMsEnumMs_24 RegisterBr1FieldMsEnumType = 0x18

	// RegisterBr1FieldMsEnumMs_25 4GB
	RegisterBr1FieldMsEnumMs_25 RegisterBr1FieldMsEnumType = 0x19

	// RegisterBr1FieldMsEnumMs_26 4GB
	RegisterBr1FieldMsEnumMs_26 RegisterBr1FieldMsEnumType = 0x1a

	// RegisterBr1FieldMsEnumMs_27 4GB
	RegisterBr1FieldMsEnumMs_27 RegisterBr1FieldMsEnumType = 0x1b

	// RegisterBr1FieldMsEnumMs_28 4GB
	RegisterBr1FieldMsEnumMs_28 RegisterBr1FieldMsEnumType = 0x1c

	// RegisterBr1FieldMsEnumMs_29 4GB
	RegisterBr1FieldMsEnumMs_29 RegisterBr1FieldMsEnumType = 0x1d

	// RegisterBr1FieldMsEnumMs_30 4GB
	RegisterBr1FieldMsEnumMs_30 RegisterBr1FieldMsEnumType = 0x1e

	// RegisterBr1FieldMsEnumMs_31 4GB
	RegisterBr1FieldMsEnumMs_31 RegisterBr1FieldMsEnumType = 0x1f

	RegisterBr1FieldMsShift = 1
	RegisterBr1FieldMsMask  = 0x3e
)

// GetMs Memory size
func (r *RegisterBr1Type) GetMs() RegisterBr1FieldMsEnumType {
	return RegisterBr1FieldMsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBr1FieldMsMask) >> RegisterBr1FieldMsShift)
}

// SetMs Memory size
func (r *RegisterBr1Type) SetMs(value RegisterBr1FieldMsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr1FieldMsMask)|(uint32(value)<<RegisterBr1FieldMsShift))
}

const (
	RegisterBr1FieldBaShift = 12
	RegisterBr1FieldBaMask  = 0xfffff000
)

// GetBa Base Address
func (r *RegisterBr1Type) GetBa() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBr1FieldBaMask) >> RegisterBr1FieldBaShift)
}

// SetBa Base Address
func (r *RegisterBr1Type) SetBa(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr1FieldBaMask)|(uint32(value)<<RegisterBr1FieldBaShift))
}

// RegisterBr2Type Base Register 2 (For SDRAM CS2 device)
type RegisterBr2Type uint32

func (r *RegisterBr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBr2FieldVldShift = 0
	RegisterBr2FieldVldMask  = 0x1
)

// GetVld Valid
func (r *RegisterBr2Type) GetVld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBr2FieldVldMask) != 0
}

// SetVld Valid
func (r *RegisterBr2Type) SetVld(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBr2FieldVldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBr2FieldVldMask)
	}
}

type RegisterBr2FieldMsEnumType uint8

const (
	// RegisterBr2FieldMsEnumMs_0 4KB
	RegisterBr2FieldMsEnumMs_0 RegisterBr2FieldMsEnumType = 0x0

	// RegisterBr2FieldMsEnumMs_1 8KB
	RegisterBr2FieldMsEnumMs_1 RegisterBr2FieldMsEnumType = 0x1

	// RegisterBr2FieldMsEnumMs_2 16KB
	RegisterBr2FieldMsEnumMs_2 RegisterBr2FieldMsEnumType = 0x2

	// RegisterBr2FieldMsEnumMs_3 32KB
	RegisterBr2FieldMsEnumMs_3 RegisterBr2FieldMsEnumType = 0x3

	// RegisterBr2FieldMsEnumMs_4 64KB
	RegisterBr2FieldMsEnumMs_4 RegisterBr2FieldMsEnumType = 0x4

	// RegisterBr2FieldMsEnumMs_5 128KB
	RegisterBr2FieldMsEnumMs_5 RegisterBr2FieldMsEnumType = 0x5

	// RegisterBr2FieldMsEnumMs_6 256KB
	RegisterBr2FieldMsEnumMs_6 RegisterBr2FieldMsEnumType = 0x6

	// RegisterBr2FieldMsEnumMs_7 512KB
	RegisterBr2FieldMsEnumMs_7 RegisterBr2FieldMsEnumType = 0x7

	// RegisterBr2FieldMsEnumMs_8 1MB
	RegisterBr2FieldMsEnumMs_8 RegisterBr2FieldMsEnumType = 0x8

	// RegisterBr2FieldMsEnumMs_9 2MB
	RegisterBr2FieldMsEnumMs_9 RegisterBr2FieldMsEnumType = 0x9

	// RegisterBr2FieldMsEnumMs_10 4MB
	RegisterBr2FieldMsEnumMs_10 RegisterBr2FieldMsEnumType = 0xa

	// RegisterBr2FieldMsEnumMs_11 8MB
	RegisterBr2FieldMsEnumMs_11 RegisterBr2FieldMsEnumType = 0xb

	// RegisterBr2FieldMsEnumMs_12 16MB
	RegisterBr2FieldMsEnumMs_12 RegisterBr2FieldMsEnumType = 0xc

	// RegisterBr2FieldMsEnumMs_13 32MB
	RegisterBr2FieldMsEnumMs_13 RegisterBr2FieldMsEnumType = 0xd

	// RegisterBr2FieldMsEnumMs_14 64MB
	RegisterBr2FieldMsEnumMs_14 RegisterBr2FieldMsEnumType = 0xe

	// RegisterBr2FieldMsEnumMs_15 128MB
	RegisterBr2FieldMsEnumMs_15 RegisterBr2FieldMsEnumType = 0xf

	// RegisterBr2FieldMsEnumMs_16 256MB
	RegisterBr2FieldMsEnumMs_16 RegisterBr2FieldMsEnumType = 0x10

	// RegisterBr2FieldMsEnumMs_17 512MB
	RegisterBr2FieldMsEnumMs_17 RegisterBr2FieldMsEnumType = 0x11

	// RegisterBr2FieldMsEnumMs_18 1GB
	RegisterBr2FieldMsEnumMs_18 RegisterBr2FieldMsEnumType = 0x12

	// RegisterBr2FieldMsEnumMs_19 2GB
	RegisterBr2FieldMsEnumMs_19 RegisterBr2FieldMsEnumType = 0x13

	// RegisterBr2FieldMsEnumMs_20 4GB
	RegisterBr2FieldMsEnumMs_20 RegisterBr2FieldMsEnumType = 0x14

	// RegisterBr2FieldMsEnumMs_21 4GB
	RegisterBr2FieldMsEnumMs_21 RegisterBr2FieldMsEnumType = 0x15

	// RegisterBr2FieldMsEnumMs_22 4GB
	RegisterBr2FieldMsEnumMs_22 RegisterBr2FieldMsEnumType = 0x16

	// RegisterBr2FieldMsEnumMs_23 4GB
	RegisterBr2FieldMsEnumMs_23 RegisterBr2FieldMsEnumType = 0x17

	// RegisterBr2FieldMsEnumMs_24 4GB
	RegisterBr2FieldMsEnumMs_24 RegisterBr2FieldMsEnumType = 0x18

	// RegisterBr2FieldMsEnumMs_25 4GB
	RegisterBr2FieldMsEnumMs_25 RegisterBr2FieldMsEnumType = 0x19

	// RegisterBr2FieldMsEnumMs_26 4GB
	RegisterBr2FieldMsEnumMs_26 RegisterBr2FieldMsEnumType = 0x1a

	// RegisterBr2FieldMsEnumMs_27 4GB
	RegisterBr2FieldMsEnumMs_27 RegisterBr2FieldMsEnumType = 0x1b

	// RegisterBr2FieldMsEnumMs_28 4GB
	RegisterBr2FieldMsEnumMs_28 RegisterBr2FieldMsEnumType = 0x1c

	// RegisterBr2FieldMsEnumMs_29 4GB
	RegisterBr2FieldMsEnumMs_29 RegisterBr2FieldMsEnumType = 0x1d

	// RegisterBr2FieldMsEnumMs_30 4GB
	RegisterBr2FieldMsEnumMs_30 RegisterBr2FieldMsEnumType = 0x1e

	// RegisterBr2FieldMsEnumMs_31 4GB
	RegisterBr2FieldMsEnumMs_31 RegisterBr2FieldMsEnumType = 0x1f

	RegisterBr2FieldMsShift = 1
	RegisterBr2FieldMsMask  = 0x3e
)

// GetMs Memory size
func (r *RegisterBr2Type) GetMs() RegisterBr2FieldMsEnumType {
	return RegisterBr2FieldMsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBr2FieldMsMask) >> RegisterBr2FieldMsShift)
}

// SetMs Memory size
func (r *RegisterBr2Type) SetMs(value RegisterBr2FieldMsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr2FieldMsMask)|(uint32(value)<<RegisterBr2FieldMsShift))
}

const (
	RegisterBr2FieldBaShift = 12
	RegisterBr2FieldBaMask  = 0xfffff000
)

// GetBa Base Address
func (r *RegisterBr2Type) GetBa() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBr2FieldBaMask) >> RegisterBr2FieldBaShift)
}

// SetBa Base Address
func (r *RegisterBr2Type) SetBa(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr2FieldBaMask)|(uint32(value)<<RegisterBr2FieldBaShift))
}

// RegisterBr3Type Base Register 3 (For SDRAM CS3 device)
type RegisterBr3Type uint32

func (r *RegisterBr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBr3FieldVldShift = 0
	RegisterBr3FieldVldMask  = 0x1
)

// GetVld Valid
func (r *RegisterBr3Type) GetVld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBr3FieldVldMask) != 0
}

// SetVld Valid
func (r *RegisterBr3Type) SetVld(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBr3FieldVldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBr3FieldVldMask)
	}
}

type RegisterBr3FieldMsEnumType uint8

const (
	// RegisterBr3FieldMsEnumMs_0 4KB
	RegisterBr3FieldMsEnumMs_0 RegisterBr3FieldMsEnumType = 0x0

	// RegisterBr3FieldMsEnumMs_1 8KB
	RegisterBr3FieldMsEnumMs_1 RegisterBr3FieldMsEnumType = 0x1

	// RegisterBr3FieldMsEnumMs_2 16KB
	RegisterBr3FieldMsEnumMs_2 RegisterBr3FieldMsEnumType = 0x2

	// RegisterBr3FieldMsEnumMs_3 32KB
	RegisterBr3FieldMsEnumMs_3 RegisterBr3FieldMsEnumType = 0x3

	// RegisterBr3FieldMsEnumMs_4 64KB
	RegisterBr3FieldMsEnumMs_4 RegisterBr3FieldMsEnumType = 0x4

	// RegisterBr3FieldMsEnumMs_5 128KB
	RegisterBr3FieldMsEnumMs_5 RegisterBr3FieldMsEnumType = 0x5

	// RegisterBr3FieldMsEnumMs_6 256KB
	RegisterBr3FieldMsEnumMs_6 RegisterBr3FieldMsEnumType = 0x6

	// RegisterBr3FieldMsEnumMs_7 512KB
	RegisterBr3FieldMsEnumMs_7 RegisterBr3FieldMsEnumType = 0x7

	// RegisterBr3FieldMsEnumMs_8 1MB
	RegisterBr3FieldMsEnumMs_8 RegisterBr3FieldMsEnumType = 0x8

	// RegisterBr3FieldMsEnumMs_9 2MB
	RegisterBr3FieldMsEnumMs_9 RegisterBr3FieldMsEnumType = 0x9

	// RegisterBr3FieldMsEnumMs_10 4MB
	RegisterBr3FieldMsEnumMs_10 RegisterBr3FieldMsEnumType = 0xa

	// RegisterBr3FieldMsEnumMs_11 8MB
	RegisterBr3FieldMsEnumMs_11 RegisterBr3FieldMsEnumType = 0xb

	// RegisterBr3FieldMsEnumMs_12 16MB
	RegisterBr3FieldMsEnumMs_12 RegisterBr3FieldMsEnumType = 0xc

	// RegisterBr3FieldMsEnumMs_13 32MB
	RegisterBr3FieldMsEnumMs_13 RegisterBr3FieldMsEnumType = 0xd

	// RegisterBr3FieldMsEnumMs_14 64MB
	RegisterBr3FieldMsEnumMs_14 RegisterBr3FieldMsEnumType = 0xe

	// RegisterBr3FieldMsEnumMs_15 128MB
	RegisterBr3FieldMsEnumMs_15 RegisterBr3FieldMsEnumType = 0xf

	// RegisterBr3FieldMsEnumMs_16 256MB
	RegisterBr3FieldMsEnumMs_16 RegisterBr3FieldMsEnumType = 0x10

	// RegisterBr3FieldMsEnumMs_17 512MB
	RegisterBr3FieldMsEnumMs_17 RegisterBr3FieldMsEnumType = 0x11

	// RegisterBr3FieldMsEnumMs_18 1GB
	RegisterBr3FieldMsEnumMs_18 RegisterBr3FieldMsEnumType = 0x12

	// RegisterBr3FieldMsEnumMs_19 2GB
	RegisterBr3FieldMsEnumMs_19 RegisterBr3FieldMsEnumType = 0x13

	// RegisterBr3FieldMsEnumMs_20 4GB
	RegisterBr3FieldMsEnumMs_20 RegisterBr3FieldMsEnumType = 0x14

	// RegisterBr3FieldMsEnumMs_21 4GB
	RegisterBr3FieldMsEnumMs_21 RegisterBr3FieldMsEnumType = 0x15

	// RegisterBr3FieldMsEnumMs_22 4GB
	RegisterBr3FieldMsEnumMs_22 RegisterBr3FieldMsEnumType = 0x16

	// RegisterBr3FieldMsEnumMs_23 4GB
	RegisterBr3FieldMsEnumMs_23 RegisterBr3FieldMsEnumType = 0x17

	// RegisterBr3FieldMsEnumMs_24 4GB
	RegisterBr3FieldMsEnumMs_24 RegisterBr3FieldMsEnumType = 0x18

	// RegisterBr3FieldMsEnumMs_25 4GB
	RegisterBr3FieldMsEnumMs_25 RegisterBr3FieldMsEnumType = 0x19

	// RegisterBr3FieldMsEnumMs_26 4GB
	RegisterBr3FieldMsEnumMs_26 RegisterBr3FieldMsEnumType = 0x1a

	// RegisterBr3FieldMsEnumMs_27 4GB
	RegisterBr3FieldMsEnumMs_27 RegisterBr3FieldMsEnumType = 0x1b

	// RegisterBr3FieldMsEnumMs_28 4GB
	RegisterBr3FieldMsEnumMs_28 RegisterBr3FieldMsEnumType = 0x1c

	// RegisterBr3FieldMsEnumMs_29 4GB
	RegisterBr3FieldMsEnumMs_29 RegisterBr3FieldMsEnumType = 0x1d

	// RegisterBr3FieldMsEnumMs_30 4GB
	RegisterBr3FieldMsEnumMs_30 RegisterBr3FieldMsEnumType = 0x1e

	// RegisterBr3FieldMsEnumMs_31 4GB
	RegisterBr3FieldMsEnumMs_31 RegisterBr3FieldMsEnumType = 0x1f

	RegisterBr3FieldMsShift = 1
	RegisterBr3FieldMsMask  = 0x3e
)

// GetMs Memory size
func (r *RegisterBr3Type) GetMs() RegisterBr3FieldMsEnumType {
	return RegisterBr3FieldMsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBr3FieldMsMask) >> RegisterBr3FieldMsShift)
}

// SetMs Memory size
func (r *RegisterBr3Type) SetMs(value RegisterBr3FieldMsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr3FieldMsMask)|(uint32(value)<<RegisterBr3FieldMsShift))
}

const (
	RegisterBr3FieldBaShift = 12
	RegisterBr3FieldBaMask  = 0xfffff000
)

// GetBa Base Address
func (r *RegisterBr3Type) GetBa() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBr3FieldBaMask) >> RegisterBr3FieldBaShift)
}

// SetBa Base Address
func (r *RegisterBr3Type) SetBa(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr3FieldBaMask)|(uint32(value)<<RegisterBr3FieldBaShift))
}

// RegisterBr4Type Base Register 4 (For NAND device)
type RegisterBr4Type uint32

func (r *RegisterBr4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBr4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBr4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBr4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBr4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBr4FieldVldShift = 0
	RegisterBr4FieldVldMask  = 0x1
)

// GetVld Valid
func (r *RegisterBr4Type) GetVld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBr4FieldVldMask) != 0
}

// SetVld Valid
func (r *RegisterBr4Type) SetVld(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBr4FieldVldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBr4FieldVldMask)
	}
}

type RegisterBr4FieldMsEnumType uint8

const (
	// RegisterBr4FieldMsEnumMs_0 4KB
	RegisterBr4FieldMsEnumMs_0 RegisterBr4FieldMsEnumType = 0x0

	// RegisterBr4FieldMsEnumMs_1 8KB
	RegisterBr4FieldMsEnumMs_1 RegisterBr4FieldMsEnumType = 0x1

	// RegisterBr4FieldMsEnumMs_2 16KB
	RegisterBr4FieldMsEnumMs_2 RegisterBr4FieldMsEnumType = 0x2

	// RegisterBr4FieldMsEnumMs_3 32KB
	RegisterBr4FieldMsEnumMs_3 RegisterBr4FieldMsEnumType = 0x3

	// RegisterBr4FieldMsEnumMs_4 64KB
	RegisterBr4FieldMsEnumMs_4 RegisterBr4FieldMsEnumType = 0x4

	// RegisterBr4FieldMsEnumMs_5 128KB
	RegisterBr4FieldMsEnumMs_5 RegisterBr4FieldMsEnumType = 0x5

	// RegisterBr4FieldMsEnumMs_6 256KB
	RegisterBr4FieldMsEnumMs_6 RegisterBr4FieldMsEnumType = 0x6

	// RegisterBr4FieldMsEnumMs_7 512KB
	RegisterBr4FieldMsEnumMs_7 RegisterBr4FieldMsEnumType = 0x7

	// RegisterBr4FieldMsEnumMs_8 1MB
	RegisterBr4FieldMsEnumMs_8 RegisterBr4FieldMsEnumType = 0x8

	// RegisterBr4FieldMsEnumMs_9 2MB
	RegisterBr4FieldMsEnumMs_9 RegisterBr4FieldMsEnumType = 0x9

	// RegisterBr4FieldMsEnumMs_10 4MB
	RegisterBr4FieldMsEnumMs_10 RegisterBr4FieldMsEnumType = 0xa

	// RegisterBr4FieldMsEnumMs_11 8MB
	RegisterBr4FieldMsEnumMs_11 RegisterBr4FieldMsEnumType = 0xb

	// RegisterBr4FieldMsEnumMs_12 16MB
	RegisterBr4FieldMsEnumMs_12 RegisterBr4FieldMsEnumType = 0xc

	// RegisterBr4FieldMsEnumMs_13 32MB
	RegisterBr4FieldMsEnumMs_13 RegisterBr4FieldMsEnumType = 0xd

	// RegisterBr4FieldMsEnumMs_14 64MB
	RegisterBr4FieldMsEnumMs_14 RegisterBr4FieldMsEnumType = 0xe

	// RegisterBr4FieldMsEnumMs_15 128MB
	RegisterBr4FieldMsEnumMs_15 RegisterBr4FieldMsEnumType = 0xf

	// RegisterBr4FieldMsEnumMs_16 256MB
	RegisterBr4FieldMsEnumMs_16 RegisterBr4FieldMsEnumType = 0x10

	// RegisterBr4FieldMsEnumMs_17 512MB
	RegisterBr4FieldMsEnumMs_17 RegisterBr4FieldMsEnumType = 0x11

	// RegisterBr4FieldMsEnumMs_18 1GB
	RegisterBr4FieldMsEnumMs_18 RegisterBr4FieldMsEnumType = 0x12

	// RegisterBr4FieldMsEnumMs_19 2GB
	RegisterBr4FieldMsEnumMs_19 RegisterBr4FieldMsEnumType = 0x13

	// RegisterBr4FieldMsEnumMs_20 4GB
	RegisterBr4FieldMsEnumMs_20 RegisterBr4FieldMsEnumType = 0x14

	// RegisterBr4FieldMsEnumMs_21 4GB
	RegisterBr4FieldMsEnumMs_21 RegisterBr4FieldMsEnumType = 0x15

	// RegisterBr4FieldMsEnumMs_22 4GB
	RegisterBr4FieldMsEnumMs_22 RegisterBr4FieldMsEnumType = 0x16

	// RegisterBr4FieldMsEnumMs_23 4GB
	RegisterBr4FieldMsEnumMs_23 RegisterBr4FieldMsEnumType = 0x17

	// RegisterBr4FieldMsEnumMs_24 4GB
	RegisterBr4FieldMsEnumMs_24 RegisterBr4FieldMsEnumType = 0x18

	// RegisterBr4FieldMsEnumMs_25 4GB
	RegisterBr4FieldMsEnumMs_25 RegisterBr4FieldMsEnumType = 0x19

	// RegisterBr4FieldMsEnumMs_26 4GB
	RegisterBr4FieldMsEnumMs_26 RegisterBr4FieldMsEnumType = 0x1a

	// RegisterBr4FieldMsEnumMs_27 4GB
	RegisterBr4FieldMsEnumMs_27 RegisterBr4FieldMsEnumType = 0x1b

	// RegisterBr4FieldMsEnumMs_28 4GB
	RegisterBr4FieldMsEnumMs_28 RegisterBr4FieldMsEnumType = 0x1c

	// RegisterBr4FieldMsEnumMs_29 4GB
	RegisterBr4FieldMsEnumMs_29 RegisterBr4FieldMsEnumType = 0x1d

	// RegisterBr4FieldMsEnumMs_30 4GB
	RegisterBr4FieldMsEnumMs_30 RegisterBr4FieldMsEnumType = 0x1e

	// RegisterBr4FieldMsEnumMs_31 4GB
	RegisterBr4FieldMsEnumMs_31 RegisterBr4FieldMsEnumType = 0x1f

	RegisterBr4FieldMsShift = 1
	RegisterBr4FieldMsMask  = 0x3e
)

// GetMs Memory size
func (r *RegisterBr4Type) GetMs() RegisterBr4FieldMsEnumType {
	return RegisterBr4FieldMsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBr4FieldMsMask) >> RegisterBr4FieldMsShift)
}

// SetMs Memory size
func (r *RegisterBr4Type) SetMs(value RegisterBr4FieldMsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr4FieldMsMask)|(uint32(value)<<RegisterBr4FieldMsShift))
}

const (
	RegisterBr4FieldBaShift = 12
	RegisterBr4FieldBaMask  = 0xfffff000
)

// GetBa Base Address
func (r *RegisterBr4Type) GetBa() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBr4FieldBaMask) >> RegisterBr4FieldBaShift)
}

// SetBa Base Address
func (r *RegisterBr4Type) SetBa(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr4FieldBaMask)|(uint32(value)<<RegisterBr4FieldBaShift))
}

// RegisterBr5Type Base Register 5 (For NOR device)
type RegisterBr5Type uint32

func (r *RegisterBr5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBr5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBr5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBr5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBr5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBr5FieldVldShift = 0
	RegisterBr5FieldVldMask  = 0x1
)

// GetVld Valid
func (r *RegisterBr5Type) GetVld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBr5FieldVldMask) != 0
}

// SetVld Valid
func (r *RegisterBr5Type) SetVld(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBr5FieldVldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBr5FieldVldMask)
	}
}

type RegisterBr5FieldMsEnumType uint8

const (
	// RegisterBr5FieldMsEnumMs_0 4KB
	RegisterBr5FieldMsEnumMs_0 RegisterBr5FieldMsEnumType = 0x0

	// RegisterBr5FieldMsEnumMs_1 8KB
	RegisterBr5FieldMsEnumMs_1 RegisterBr5FieldMsEnumType = 0x1

	// RegisterBr5FieldMsEnumMs_2 16KB
	RegisterBr5FieldMsEnumMs_2 RegisterBr5FieldMsEnumType = 0x2

	// RegisterBr5FieldMsEnumMs_3 32KB
	RegisterBr5FieldMsEnumMs_3 RegisterBr5FieldMsEnumType = 0x3

	// RegisterBr5FieldMsEnumMs_4 64KB
	RegisterBr5FieldMsEnumMs_4 RegisterBr5FieldMsEnumType = 0x4

	// RegisterBr5FieldMsEnumMs_5 128KB
	RegisterBr5FieldMsEnumMs_5 RegisterBr5FieldMsEnumType = 0x5

	// RegisterBr5FieldMsEnumMs_6 256KB
	RegisterBr5FieldMsEnumMs_6 RegisterBr5FieldMsEnumType = 0x6

	// RegisterBr5FieldMsEnumMs_7 512KB
	RegisterBr5FieldMsEnumMs_7 RegisterBr5FieldMsEnumType = 0x7

	// RegisterBr5FieldMsEnumMs_8 1MB
	RegisterBr5FieldMsEnumMs_8 RegisterBr5FieldMsEnumType = 0x8

	// RegisterBr5FieldMsEnumMs_9 2MB
	RegisterBr5FieldMsEnumMs_9 RegisterBr5FieldMsEnumType = 0x9

	// RegisterBr5FieldMsEnumMs_10 4MB
	RegisterBr5FieldMsEnumMs_10 RegisterBr5FieldMsEnumType = 0xa

	// RegisterBr5FieldMsEnumMs_11 8MB
	RegisterBr5FieldMsEnumMs_11 RegisterBr5FieldMsEnumType = 0xb

	// RegisterBr5FieldMsEnumMs_12 16MB
	RegisterBr5FieldMsEnumMs_12 RegisterBr5FieldMsEnumType = 0xc

	// RegisterBr5FieldMsEnumMs_13 32MB
	RegisterBr5FieldMsEnumMs_13 RegisterBr5FieldMsEnumType = 0xd

	// RegisterBr5FieldMsEnumMs_14 64MB
	RegisterBr5FieldMsEnumMs_14 RegisterBr5FieldMsEnumType = 0xe

	// RegisterBr5FieldMsEnumMs_15 128MB
	RegisterBr5FieldMsEnumMs_15 RegisterBr5FieldMsEnumType = 0xf

	// RegisterBr5FieldMsEnumMs_16 256MB
	RegisterBr5FieldMsEnumMs_16 RegisterBr5FieldMsEnumType = 0x10

	// RegisterBr5FieldMsEnumMs_17 512MB
	RegisterBr5FieldMsEnumMs_17 RegisterBr5FieldMsEnumType = 0x11

	// RegisterBr5FieldMsEnumMs_18 1GB
	RegisterBr5FieldMsEnumMs_18 RegisterBr5FieldMsEnumType = 0x12

	// RegisterBr5FieldMsEnumMs_19 2GB
	RegisterBr5FieldMsEnumMs_19 RegisterBr5FieldMsEnumType = 0x13

	// RegisterBr5FieldMsEnumMs_20 4GB
	RegisterBr5FieldMsEnumMs_20 RegisterBr5FieldMsEnumType = 0x14

	// RegisterBr5FieldMsEnumMs_21 4GB
	RegisterBr5FieldMsEnumMs_21 RegisterBr5FieldMsEnumType = 0x15

	// RegisterBr5FieldMsEnumMs_22 4GB
	RegisterBr5FieldMsEnumMs_22 RegisterBr5FieldMsEnumType = 0x16

	// RegisterBr5FieldMsEnumMs_23 4GB
	RegisterBr5FieldMsEnumMs_23 RegisterBr5FieldMsEnumType = 0x17

	// RegisterBr5FieldMsEnumMs_24 4GB
	RegisterBr5FieldMsEnumMs_24 RegisterBr5FieldMsEnumType = 0x18

	// RegisterBr5FieldMsEnumMs_25 4GB
	RegisterBr5FieldMsEnumMs_25 RegisterBr5FieldMsEnumType = 0x19

	// RegisterBr5FieldMsEnumMs_26 4GB
	RegisterBr5FieldMsEnumMs_26 RegisterBr5FieldMsEnumType = 0x1a

	// RegisterBr5FieldMsEnumMs_27 4GB
	RegisterBr5FieldMsEnumMs_27 RegisterBr5FieldMsEnumType = 0x1b

	// RegisterBr5FieldMsEnumMs_28 4GB
	RegisterBr5FieldMsEnumMs_28 RegisterBr5FieldMsEnumType = 0x1c

	// RegisterBr5FieldMsEnumMs_29 4GB
	RegisterBr5FieldMsEnumMs_29 RegisterBr5FieldMsEnumType = 0x1d

	// RegisterBr5FieldMsEnumMs_30 4GB
	RegisterBr5FieldMsEnumMs_30 RegisterBr5FieldMsEnumType = 0x1e

	// RegisterBr5FieldMsEnumMs_31 4GB
	RegisterBr5FieldMsEnumMs_31 RegisterBr5FieldMsEnumType = 0x1f

	RegisterBr5FieldMsShift = 1
	RegisterBr5FieldMsMask  = 0x3e
)

// GetMs Memory size
func (r *RegisterBr5Type) GetMs() RegisterBr5FieldMsEnumType {
	return RegisterBr5FieldMsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBr5FieldMsMask) >> RegisterBr5FieldMsShift)
}

// SetMs Memory size
func (r *RegisterBr5Type) SetMs(value RegisterBr5FieldMsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr5FieldMsMask)|(uint32(value)<<RegisterBr5FieldMsShift))
}

const (
	RegisterBr5FieldBaShift = 12
	RegisterBr5FieldBaMask  = 0xfffff000
)

// GetBa Base Address
func (r *RegisterBr5Type) GetBa() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBr5FieldBaMask) >> RegisterBr5FieldBaShift)
}

// SetBa Base Address
func (r *RegisterBr5Type) SetBa(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr5FieldBaMask)|(uint32(value)<<RegisterBr5FieldBaShift))
}

// RegisterBr6Type Base Register 6 (For PSRAM device)
type RegisterBr6Type uint32

func (r *RegisterBr6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBr6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBr6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBr6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBr6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBr6FieldVldShift = 0
	RegisterBr6FieldVldMask  = 0x1
)

// GetVld Valid
func (r *RegisterBr6Type) GetVld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBr6FieldVldMask) != 0
}

// SetVld Valid
func (r *RegisterBr6Type) SetVld(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBr6FieldVldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBr6FieldVldMask)
	}
}

type RegisterBr6FieldMsEnumType uint8

const (
	// RegisterBr6FieldMsEnumMs_0 4KB
	RegisterBr6FieldMsEnumMs_0 RegisterBr6FieldMsEnumType = 0x0

	// RegisterBr6FieldMsEnumMs_1 8KB
	RegisterBr6FieldMsEnumMs_1 RegisterBr6FieldMsEnumType = 0x1

	// RegisterBr6FieldMsEnumMs_2 16KB
	RegisterBr6FieldMsEnumMs_2 RegisterBr6FieldMsEnumType = 0x2

	// RegisterBr6FieldMsEnumMs_3 32KB
	RegisterBr6FieldMsEnumMs_3 RegisterBr6FieldMsEnumType = 0x3

	// RegisterBr6FieldMsEnumMs_4 64KB
	RegisterBr6FieldMsEnumMs_4 RegisterBr6FieldMsEnumType = 0x4

	// RegisterBr6FieldMsEnumMs_5 128KB
	RegisterBr6FieldMsEnumMs_5 RegisterBr6FieldMsEnumType = 0x5

	// RegisterBr6FieldMsEnumMs_6 256KB
	RegisterBr6FieldMsEnumMs_6 RegisterBr6FieldMsEnumType = 0x6

	// RegisterBr6FieldMsEnumMs_7 512KB
	RegisterBr6FieldMsEnumMs_7 RegisterBr6FieldMsEnumType = 0x7

	// RegisterBr6FieldMsEnumMs_8 1MB
	RegisterBr6FieldMsEnumMs_8 RegisterBr6FieldMsEnumType = 0x8

	// RegisterBr6FieldMsEnumMs_9 2MB
	RegisterBr6FieldMsEnumMs_9 RegisterBr6FieldMsEnumType = 0x9

	// RegisterBr6FieldMsEnumMs_10 4MB
	RegisterBr6FieldMsEnumMs_10 RegisterBr6FieldMsEnumType = 0xa

	// RegisterBr6FieldMsEnumMs_11 8MB
	RegisterBr6FieldMsEnumMs_11 RegisterBr6FieldMsEnumType = 0xb

	// RegisterBr6FieldMsEnumMs_12 16MB
	RegisterBr6FieldMsEnumMs_12 RegisterBr6FieldMsEnumType = 0xc

	// RegisterBr6FieldMsEnumMs_13 32MB
	RegisterBr6FieldMsEnumMs_13 RegisterBr6FieldMsEnumType = 0xd

	// RegisterBr6FieldMsEnumMs_14 64MB
	RegisterBr6FieldMsEnumMs_14 RegisterBr6FieldMsEnumType = 0xe

	// RegisterBr6FieldMsEnumMs_15 128MB
	RegisterBr6FieldMsEnumMs_15 RegisterBr6FieldMsEnumType = 0xf

	// RegisterBr6FieldMsEnumMs_16 256MB
	RegisterBr6FieldMsEnumMs_16 RegisterBr6FieldMsEnumType = 0x10

	// RegisterBr6FieldMsEnumMs_17 512MB
	RegisterBr6FieldMsEnumMs_17 RegisterBr6FieldMsEnumType = 0x11

	// RegisterBr6FieldMsEnumMs_18 1GB
	RegisterBr6FieldMsEnumMs_18 RegisterBr6FieldMsEnumType = 0x12

	// RegisterBr6FieldMsEnumMs_19 2GB
	RegisterBr6FieldMsEnumMs_19 RegisterBr6FieldMsEnumType = 0x13

	// RegisterBr6FieldMsEnumMs_20 4GB
	RegisterBr6FieldMsEnumMs_20 RegisterBr6FieldMsEnumType = 0x14

	// RegisterBr6FieldMsEnumMs_21 4GB
	RegisterBr6FieldMsEnumMs_21 RegisterBr6FieldMsEnumType = 0x15

	// RegisterBr6FieldMsEnumMs_22 4GB
	RegisterBr6FieldMsEnumMs_22 RegisterBr6FieldMsEnumType = 0x16

	// RegisterBr6FieldMsEnumMs_23 4GB
	RegisterBr6FieldMsEnumMs_23 RegisterBr6FieldMsEnumType = 0x17

	// RegisterBr6FieldMsEnumMs_24 4GB
	RegisterBr6FieldMsEnumMs_24 RegisterBr6FieldMsEnumType = 0x18

	// RegisterBr6FieldMsEnumMs_25 4GB
	RegisterBr6FieldMsEnumMs_25 RegisterBr6FieldMsEnumType = 0x19

	// RegisterBr6FieldMsEnumMs_26 4GB
	RegisterBr6FieldMsEnumMs_26 RegisterBr6FieldMsEnumType = 0x1a

	// RegisterBr6FieldMsEnumMs_27 4GB
	RegisterBr6FieldMsEnumMs_27 RegisterBr6FieldMsEnumType = 0x1b

	// RegisterBr6FieldMsEnumMs_28 4GB
	RegisterBr6FieldMsEnumMs_28 RegisterBr6FieldMsEnumType = 0x1c

	// RegisterBr6FieldMsEnumMs_29 4GB
	RegisterBr6FieldMsEnumMs_29 RegisterBr6FieldMsEnumType = 0x1d

	// RegisterBr6FieldMsEnumMs_30 4GB
	RegisterBr6FieldMsEnumMs_30 RegisterBr6FieldMsEnumType = 0x1e

	// RegisterBr6FieldMsEnumMs_31 4GB
	RegisterBr6FieldMsEnumMs_31 RegisterBr6FieldMsEnumType = 0x1f

	RegisterBr6FieldMsShift = 1
	RegisterBr6FieldMsMask  = 0x3e
)

// GetMs Memory size
func (r *RegisterBr6Type) GetMs() RegisterBr6FieldMsEnumType {
	return RegisterBr6FieldMsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBr6FieldMsMask) >> RegisterBr6FieldMsShift)
}

// SetMs Memory size
func (r *RegisterBr6Type) SetMs(value RegisterBr6FieldMsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr6FieldMsMask)|(uint32(value)<<RegisterBr6FieldMsShift))
}

const (
	RegisterBr6FieldBaShift = 12
	RegisterBr6FieldBaMask  = 0xfffff000
)

// GetBa Base Address
func (r *RegisterBr6Type) GetBa() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBr6FieldBaMask) >> RegisterBr6FieldBaShift)
}

// SetBa Base Address
func (r *RegisterBr6Type) SetBa(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr6FieldBaMask)|(uint32(value)<<RegisterBr6FieldBaShift))
}

// RegisterBr7Type Base Register 7 (For DBI-B (MIPI Display Bus Interface Type B) device)
type RegisterBr7Type uint32

func (r *RegisterBr7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBr7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBr7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBr7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBr7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBr7FieldVldShift = 0
	RegisterBr7FieldVldMask  = 0x1
)

// GetVld Valid
func (r *RegisterBr7Type) GetVld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBr7FieldVldMask) != 0
}

// SetVld Valid
func (r *RegisterBr7Type) SetVld(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBr7FieldVldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBr7FieldVldMask)
	}
}

type RegisterBr7FieldMsEnumType uint8

const (
	// RegisterBr7FieldMsEnumMs_0 4KB
	RegisterBr7FieldMsEnumMs_0 RegisterBr7FieldMsEnumType = 0x0

	// RegisterBr7FieldMsEnumMs_1 8KB
	RegisterBr7FieldMsEnumMs_1 RegisterBr7FieldMsEnumType = 0x1

	// RegisterBr7FieldMsEnumMs_2 16KB
	RegisterBr7FieldMsEnumMs_2 RegisterBr7FieldMsEnumType = 0x2

	// RegisterBr7FieldMsEnumMs_3 32KB
	RegisterBr7FieldMsEnumMs_3 RegisterBr7FieldMsEnumType = 0x3

	// RegisterBr7FieldMsEnumMs_4 64KB
	RegisterBr7FieldMsEnumMs_4 RegisterBr7FieldMsEnumType = 0x4

	// RegisterBr7FieldMsEnumMs_5 128KB
	RegisterBr7FieldMsEnumMs_5 RegisterBr7FieldMsEnumType = 0x5

	// RegisterBr7FieldMsEnumMs_6 256KB
	RegisterBr7FieldMsEnumMs_6 RegisterBr7FieldMsEnumType = 0x6

	// RegisterBr7FieldMsEnumMs_7 512KB
	RegisterBr7FieldMsEnumMs_7 RegisterBr7FieldMsEnumType = 0x7

	// RegisterBr7FieldMsEnumMs_8 1MB
	RegisterBr7FieldMsEnumMs_8 RegisterBr7FieldMsEnumType = 0x8

	// RegisterBr7FieldMsEnumMs_9 2MB
	RegisterBr7FieldMsEnumMs_9 RegisterBr7FieldMsEnumType = 0x9

	// RegisterBr7FieldMsEnumMs_10 4MB
	RegisterBr7FieldMsEnumMs_10 RegisterBr7FieldMsEnumType = 0xa

	// RegisterBr7FieldMsEnumMs_11 8MB
	RegisterBr7FieldMsEnumMs_11 RegisterBr7FieldMsEnumType = 0xb

	// RegisterBr7FieldMsEnumMs_12 16MB
	RegisterBr7FieldMsEnumMs_12 RegisterBr7FieldMsEnumType = 0xc

	// RegisterBr7FieldMsEnumMs_13 32MB
	RegisterBr7FieldMsEnumMs_13 RegisterBr7FieldMsEnumType = 0xd

	// RegisterBr7FieldMsEnumMs_14 64MB
	RegisterBr7FieldMsEnumMs_14 RegisterBr7FieldMsEnumType = 0xe

	// RegisterBr7FieldMsEnumMs_15 128MB
	RegisterBr7FieldMsEnumMs_15 RegisterBr7FieldMsEnumType = 0xf

	// RegisterBr7FieldMsEnumMs_16 256MB
	RegisterBr7FieldMsEnumMs_16 RegisterBr7FieldMsEnumType = 0x10

	// RegisterBr7FieldMsEnumMs_17 512MB
	RegisterBr7FieldMsEnumMs_17 RegisterBr7FieldMsEnumType = 0x11

	// RegisterBr7FieldMsEnumMs_18 1GB
	RegisterBr7FieldMsEnumMs_18 RegisterBr7FieldMsEnumType = 0x12

	// RegisterBr7FieldMsEnumMs_19 2GB
	RegisterBr7FieldMsEnumMs_19 RegisterBr7FieldMsEnumType = 0x13

	// RegisterBr7FieldMsEnumMs_20 4GB
	RegisterBr7FieldMsEnumMs_20 RegisterBr7FieldMsEnumType = 0x14

	// RegisterBr7FieldMsEnumMs_21 4GB
	RegisterBr7FieldMsEnumMs_21 RegisterBr7FieldMsEnumType = 0x15

	// RegisterBr7FieldMsEnumMs_22 4GB
	RegisterBr7FieldMsEnumMs_22 RegisterBr7FieldMsEnumType = 0x16

	// RegisterBr7FieldMsEnumMs_23 4GB
	RegisterBr7FieldMsEnumMs_23 RegisterBr7FieldMsEnumType = 0x17

	// RegisterBr7FieldMsEnumMs_24 4GB
	RegisterBr7FieldMsEnumMs_24 RegisterBr7FieldMsEnumType = 0x18

	// RegisterBr7FieldMsEnumMs_25 4GB
	RegisterBr7FieldMsEnumMs_25 RegisterBr7FieldMsEnumType = 0x19

	// RegisterBr7FieldMsEnumMs_26 4GB
	RegisterBr7FieldMsEnumMs_26 RegisterBr7FieldMsEnumType = 0x1a

	// RegisterBr7FieldMsEnumMs_27 4GB
	RegisterBr7FieldMsEnumMs_27 RegisterBr7FieldMsEnumType = 0x1b

	// RegisterBr7FieldMsEnumMs_28 4GB
	RegisterBr7FieldMsEnumMs_28 RegisterBr7FieldMsEnumType = 0x1c

	// RegisterBr7FieldMsEnumMs_29 4GB
	RegisterBr7FieldMsEnumMs_29 RegisterBr7FieldMsEnumType = 0x1d

	// RegisterBr7FieldMsEnumMs_30 4GB
	RegisterBr7FieldMsEnumMs_30 RegisterBr7FieldMsEnumType = 0x1e

	// RegisterBr7FieldMsEnumMs_31 4GB
	RegisterBr7FieldMsEnumMs_31 RegisterBr7FieldMsEnumType = 0x1f

	RegisterBr7FieldMsShift = 1
	RegisterBr7FieldMsMask  = 0x3e
)

// GetMs Memory size
func (r *RegisterBr7Type) GetMs() RegisterBr7FieldMsEnumType {
	return RegisterBr7FieldMsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBr7FieldMsMask) >> RegisterBr7FieldMsShift)
}

// SetMs Memory size
func (r *RegisterBr7Type) SetMs(value RegisterBr7FieldMsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr7FieldMsMask)|(uint32(value)<<RegisterBr7FieldMsShift))
}

const (
	RegisterBr7FieldBaShift = 12
	RegisterBr7FieldBaMask  = 0xfffff000
)

// GetBa Base Address
func (r *RegisterBr7Type) GetBa() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBr7FieldBaMask) >> RegisterBr7FieldBaShift)
}

// SetBa Base Address
func (r *RegisterBr7Type) SetBa(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr7FieldBaMask)|(uint32(value)<<RegisterBr7FieldBaShift))
}

// RegisterBr8Type Base Register 8 (For NAND device)
type RegisterBr8Type uint32

func (r *RegisterBr8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBr8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBr8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBr8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBr8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBr8FieldVldShift = 0
	RegisterBr8FieldVldMask  = 0x1
)

// GetVld Valid
func (r *RegisterBr8Type) GetVld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterBr8FieldVldMask) != 0
}

// SetVld Valid
func (r *RegisterBr8Type) SetVld(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterBr8FieldVldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterBr8FieldVldMask)
	}
}

type RegisterBr8FieldMsEnumType uint8

const (
	// RegisterBr8FieldMsEnumMs_0 4KB
	RegisterBr8FieldMsEnumMs_0 RegisterBr8FieldMsEnumType = 0x0

	// RegisterBr8FieldMsEnumMs_1 8KB
	RegisterBr8FieldMsEnumMs_1 RegisterBr8FieldMsEnumType = 0x1

	// RegisterBr8FieldMsEnumMs_2 16KB
	RegisterBr8FieldMsEnumMs_2 RegisterBr8FieldMsEnumType = 0x2

	// RegisterBr8FieldMsEnumMs_3 32KB
	RegisterBr8FieldMsEnumMs_3 RegisterBr8FieldMsEnumType = 0x3

	// RegisterBr8FieldMsEnumMs_4 64KB
	RegisterBr8FieldMsEnumMs_4 RegisterBr8FieldMsEnumType = 0x4

	// RegisterBr8FieldMsEnumMs_5 128KB
	RegisterBr8FieldMsEnumMs_5 RegisterBr8FieldMsEnumType = 0x5

	// RegisterBr8FieldMsEnumMs_6 256KB
	RegisterBr8FieldMsEnumMs_6 RegisterBr8FieldMsEnumType = 0x6

	// RegisterBr8FieldMsEnumMs_7 512KB
	RegisterBr8FieldMsEnumMs_7 RegisterBr8FieldMsEnumType = 0x7

	// RegisterBr8FieldMsEnumMs_8 1MB
	RegisterBr8FieldMsEnumMs_8 RegisterBr8FieldMsEnumType = 0x8

	// RegisterBr8FieldMsEnumMs_9 2MB
	RegisterBr8FieldMsEnumMs_9 RegisterBr8FieldMsEnumType = 0x9

	// RegisterBr8FieldMsEnumMs_10 4MB
	RegisterBr8FieldMsEnumMs_10 RegisterBr8FieldMsEnumType = 0xa

	// RegisterBr8FieldMsEnumMs_11 8MB
	RegisterBr8FieldMsEnumMs_11 RegisterBr8FieldMsEnumType = 0xb

	// RegisterBr8FieldMsEnumMs_12 16MB
	RegisterBr8FieldMsEnumMs_12 RegisterBr8FieldMsEnumType = 0xc

	// RegisterBr8FieldMsEnumMs_13 32MB
	RegisterBr8FieldMsEnumMs_13 RegisterBr8FieldMsEnumType = 0xd

	// RegisterBr8FieldMsEnumMs_14 64MB
	RegisterBr8FieldMsEnumMs_14 RegisterBr8FieldMsEnumType = 0xe

	// RegisterBr8FieldMsEnumMs_15 128MB
	RegisterBr8FieldMsEnumMs_15 RegisterBr8FieldMsEnumType = 0xf

	// RegisterBr8FieldMsEnumMs_16 256MB
	RegisterBr8FieldMsEnumMs_16 RegisterBr8FieldMsEnumType = 0x10

	// RegisterBr8FieldMsEnumMs_17 512MB
	RegisterBr8FieldMsEnumMs_17 RegisterBr8FieldMsEnumType = 0x11

	// RegisterBr8FieldMsEnumMs_18 1GB
	RegisterBr8FieldMsEnumMs_18 RegisterBr8FieldMsEnumType = 0x12

	// RegisterBr8FieldMsEnumMs_19 2GB
	RegisterBr8FieldMsEnumMs_19 RegisterBr8FieldMsEnumType = 0x13

	// RegisterBr8FieldMsEnumMs_20 4GB
	RegisterBr8FieldMsEnumMs_20 RegisterBr8FieldMsEnumType = 0x14

	// RegisterBr8FieldMsEnumMs_21 4GB
	RegisterBr8FieldMsEnumMs_21 RegisterBr8FieldMsEnumType = 0x15

	// RegisterBr8FieldMsEnumMs_22 4GB
	RegisterBr8FieldMsEnumMs_22 RegisterBr8FieldMsEnumType = 0x16

	// RegisterBr8FieldMsEnumMs_23 4GB
	RegisterBr8FieldMsEnumMs_23 RegisterBr8FieldMsEnumType = 0x17

	// RegisterBr8FieldMsEnumMs_24 4GB
	RegisterBr8FieldMsEnumMs_24 RegisterBr8FieldMsEnumType = 0x18

	// RegisterBr8FieldMsEnumMs_25 4GB
	RegisterBr8FieldMsEnumMs_25 RegisterBr8FieldMsEnumType = 0x19

	// RegisterBr8FieldMsEnumMs_26 4GB
	RegisterBr8FieldMsEnumMs_26 RegisterBr8FieldMsEnumType = 0x1a

	// RegisterBr8FieldMsEnumMs_27 4GB
	RegisterBr8FieldMsEnumMs_27 RegisterBr8FieldMsEnumType = 0x1b

	// RegisterBr8FieldMsEnumMs_28 4GB
	RegisterBr8FieldMsEnumMs_28 RegisterBr8FieldMsEnumType = 0x1c

	// RegisterBr8FieldMsEnumMs_29 4GB
	RegisterBr8FieldMsEnumMs_29 RegisterBr8FieldMsEnumType = 0x1d

	// RegisterBr8FieldMsEnumMs_30 4GB
	RegisterBr8FieldMsEnumMs_30 RegisterBr8FieldMsEnumType = 0x1e

	// RegisterBr8FieldMsEnumMs_31 4GB
	RegisterBr8FieldMsEnumMs_31 RegisterBr8FieldMsEnumType = 0x1f

	RegisterBr8FieldMsShift = 1
	RegisterBr8FieldMsMask  = 0x3e
)

// GetMs Memory size
func (r *RegisterBr8Type) GetMs() RegisterBr8FieldMsEnumType {
	return RegisterBr8FieldMsEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterBr8FieldMsMask) >> RegisterBr8FieldMsShift)
}

// SetMs Memory size
func (r *RegisterBr8Type) SetMs(value RegisterBr8FieldMsEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr8FieldMsMask)|(uint32(value)<<RegisterBr8FieldMsShift))
}

const (
	RegisterBr8FieldBaShift = 12
	RegisterBr8FieldBaMask  = 0xfffff000
)

// GetBa Base Address
func (r *RegisterBr8Type) GetBa() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBr8FieldBaMask) >> RegisterBr8FieldBaShift)
}

// SetBa Base Address
func (r *RegisterBr8Type) SetBa(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBr8FieldBaMask)|(uint32(value)<<RegisterBr8FieldBaShift))
}

// RegisterDllcrType DLL Control Register
type RegisterDllcrType uint32

func (r *RegisterDllcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDllcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDllcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDllcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDllcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDllcrFieldDllenShift = 0
	RegisterDllcrFieldDllenMask  = 0x1
)

// GetDllen DLL calibration enable.
func (r *RegisterDllcrType) GetDllen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDllcrFieldDllenMask) != 0
}

// SetDllen DLL calibration enable.
func (r *RegisterDllcrType) SetDllen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDllcrFieldDllenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDllcrFieldDllenMask)
	}
}

const (
	RegisterDllcrFieldDllresetShift = 1
	RegisterDllcrFieldDllresetMask  = 0x2
)

// GetDllreset Software could force a reset on DLL by setting this field to 0x1. This will cause the DLL to lose lock and re-calibrate to detect an ref_clock half period phase shift. The reset action is edge triggered, so software need to clear this bit after set this bit (no delay limitation).
func (r *RegisterDllcrType) GetDllreset() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDllcrFieldDllresetMask) != 0
}

// SetDllreset Software could force a reset on DLL by setting this field to 0x1. This will cause the DLL to lose lock and re-calibrate to detect an ref_clock half period phase shift. The reset action is edge triggered, so software need to clear this bit after set this bit (no delay limitation).
func (r *RegisterDllcrType) SetDllreset(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDllcrFieldDllresetMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDllcrFieldDllresetMask)
	}
}

const (
	RegisterDllcrFieldSlvdlytargetShift = 3
	RegisterDllcrFieldSlvdlytargetMask  = 0x78
)

// GetSlvdlytarget The delay target for slave delay line is: ((SLVDLYTARGET+1) * 1/32 * clock cycle of reference clock (ipgclock).
func (r *RegisterDllcrType) GetSlvdlytarget() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDllcrFieldSlvdlytargetMask) >> RegisterDllcrFieldSlvdlytargetShift)
}

// SetSlvdlytarget The delay target for slave delay line is: ((SLVDLYTARGET+1) * 1/32 * clock cycle of reference clock (ipgclock).
func (r *RegisterDllcrType) SetSlvdlytarget(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDllcrFieldSlvdlytargetMask)|(uint32(value)<<RegisterDllcrFieldSlvdlytargetShift))
}

const (
	RegisterDllcrFieldOvrdenShift = 8
	RegisterDllcrFieldOvrdenMask  = 0x100
)

// GetOvrden Slave clock delay line delay cell number selection override enable.
func (r *RegisterDllcrType) GetOvrden() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDllcrFieldOvrdenMask) != 0
}

// SetOvrden Slave clock delay line delay cell number selection override enable.
func (r *RegisterDllcrType) SetOvrden(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDllcrFieldOvrdenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDllcrFieldOvrdenMask)
	}
}

const (
	RegisterDllcrFieldOvrdvalShift = 9
	RegisterDllcrFieldOvrdvalMask  = 0x7e00
)

// GetOvrdval Slave clock delay line delay cell number selection override value.
func (r *RegisterDllcrType) GetOvrdval() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDllcrFieldOvrdvalMask) >> RegisterDllcrFieldOvrdvalShift)
}

// SetOvrdval Slave clock delay line delay cell number selection override value.
func (r *RegisterDllcrType) SetOvrdval(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDllcrFieldOvrdvalMask)|(uint32(value)<<RegisterDllcrFieldOvrdvalShift))
}

// RegisterIntenType Interrupt Enable Register
type RegisterIntenType uint32

func (r *RegisterIntenType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntenType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIntenType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIntenType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIntenType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntenFieldIpcmddoneenShift = 0
	RegisterIntenFieldIpcmddoneenMask  = 0x1
)

// GetIpcmddoneen IP command done interrupt enable
func (r *RegisterIntenType) GetIpcmddoneen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldIpcmddoneenMask) != 0
}

// SetIpcmddoneen IP command done interrupt enable
func (r *RegisterIntenType) SetIpcmddoneen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldIpcmddoneenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldIpcmddoneenMask)
	}
}

const (
	RegisterIntenFieldIpcmderrenShift = 1
	RegisterIntenFieldIpcmderrenMask  = 0x2
)

// GetIpcmderren IP command error interrupt enable
func (r *RegisterIntenType) GetIpcmderren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldIpcmderrenMask) != 0
}

// SetIpcmderren IP command error interrupt enable
func (r *RegisterIntenType) SetIpcmderren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldIpcmderrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldIpcmderrenMask)
	}
}

const (
	RegisterIntenFieldAxicmderrenShift = 2
	RegisterIntenFieldAxicmderrenMask  = 0x4
)

// GetAxicmderren AXI command error interrupt enable
func (r *RegisterIntenType) GetAxicmderren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldAxicmderrenMask) != 0
}

// SetAxicmderren AXI command error interrupt enable
func (r *RegisterIntenType) SetAxicmderren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldAxicmderrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldAxicmderrenMask)
	}
}

const (
	RegisterIntenFieldAxibuserrenShift = 3
	RegisterIntenFieldAxibuserrenMask  = 0x8
)

// GetAxibuserren AXI bus error interrupt enable
func (r *RegisterIntenType) GetAxibuserren() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldAxibuserrenMask) != 0
}

// SetAxibuserren AXI bus error interrupt enable
func (r *RegisterIntenType) SetAxibuserren(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldAxibuserrenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldAxibuserrenMask)
	}
}

type RegisterIntenFieldNdpageendenEnumType bool

const (
	// RegisterIntenFieldNdpageendenEnumNdpageenden_0 Disable
	RegisterIntenFieldNdpageendenEnumNdpageenden_0 RegisterIntenFieldNdpageendenEnumType = false

	// RegisterIntenFieldNdpageendenEnumNdpageenden_1 Enable
	RegisterIntenFieldNdpageendenEnumNdpageenden_1 RegisterIntenFieldNdpageendenEnumType = true

	RegisterIntenFieldNdpageendenShift = 4
	RegisterIntenFieldNdpageendenMask  = 0x10
)

// GetNdpageenden This bit enable/disable the NDPAGEEND interrupt generation.
func (r *RegisterIntenType) GetNdpageenden() RegisterIntenFieldNdpageendenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldNdpageendenMask) != 0
}

// SetNdpageenden This bit enable/disable the NDPAGEEND interrupt generation.
func (r *RegisterIntenType) SetNdpageenden(value RegisterIntenFieldNdpageendenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldNdpageendenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldNdpageendenMask)
	}
}

type RegisterIntenFieldNdnopendenEnumType bool

const (
	// RegisterIntenFieldNdnopendenEnumNdnopenden_0 Disable
	RegisterIntenFieldNdnopendenEnumNdnopenden_0 RegisterIntenFieldNdnopendenEnumType = false

	// RegisterIntenFieldNdnopendenEnumNdnopenden_1 Enable
	RegisterIntenFieldNdnopendenEnumNdnopenden_1 RegisterIntenFieldNdnopendenEnumType = true

	RegisterIntenFieldNdnopendenShift = 5
	RegisterIntenFieldNdnopendenMask  = 0x20
)

// GetNdnopenden This bit enable/disable the NDNOPEND interrupt generation.
func (r *RegisterIntenType) GetNdnopenden() RegisterIntenFieldNdnopendenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenFieldNdnopendenMask) != 0
}

// SetNdnopenden This bit enable/disable the NDNOPEND interrupt generation.
func (r *RegisterIntenType) SetNdnopenden(value RegisterIntenFieldNdnopendenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenFieldNdnopendenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenFieldNdnopendenMask)
	}
}

// RegisterIntrType Interrupt Enable Register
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
	RegisterIntrFieldIpcmddoneShift = 0
	RegisterIntrFieldIpcmddoneMask  = 0x1
)

// GetIpcmddone IP command normal done interrupt
func (r *RegisterIntrType) GetIpcmddone() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldIpcmddoneMask) != 0
}

// ClearIpcmddone IP command normal done interrupt
//
// ClearIpcmddone clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearIpcmddone() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldIpcmddoneMask)
}

const (
	RegisterIntrFieldIpcmderrShift = 1
	RegisterIntrFieldIpcmderrMask  = 0x2
)

// GetIpcmderr IP command error done interrupt
func (r *RegisterIntrType) GetIpcmderr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldIpcmderrMask) != 0
}

// ClearIpcmderr IP command error done interrupt
//
// ClearIpcmderr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearIpcmderr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldIpcmderrMask)
}

const (
	RegisterIntrFieldAxicmderrShift = 2
	RegisterIntrFieldAxicmderrMask  = 0x4
)

// GetAxicmderr AXI command error interrupt
func (r *RegisterIntrType) GetAxicmderr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldAxicmderrMask) != 0
}

// ClearAxicmderr AXI command error interrupt
//
// ClearAxicmderr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearAxicmderr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldAxicmderrMask)
}

const (
	RegisterIntrFieldAxibuserrShift = 3
	RegisterIntrFieldAxibuserrMask  = 0x8
)

// GetAxibuserr AXI bus error interrupt
func (r *RegisterIntrType) GetAxibuserr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldAxibuserrMask) != 0
}

// ClearAxibuserr AXI bus error interrupt
//
// ClearAxibuserr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearAxibuserr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldAxibuserrMask)
}

const (
	RegisterIntrFieldNdpageendShift = 4
	RegisterIntrFieldNdpageendMask  = 0x10
)

// GetNdpageend This interrupt is generated when the last address of one page in NAND device is written by AXI command
func (r *RegisterIntrType) GetNdpageend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldNdpageendMask) != 0
}

// ClearNdpageend This interrupt is generated when the last address of one page in NAND device is written by AXI command
//
// ClearNdpageend clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearNdpageend() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldNdpageendMask)
}

const (
	RegisterIntrFieldNdnopendShift = 5
	RegisterIntrFieldNdnopendMask  = 0x20
)

// GetNdnopend This interrupt is generated when all pending AXI write command to NAND is finished on NAND interface.
func (r *RegisterIntrType) GetNdnopend() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrFieldNdnopendMask) != 0
}

// ClearNdnopend This interrupt is generated when all pending AXI write command to NAND is finished on NAND interface.
//
// ClearNdnopend clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrType) ClearNdnopend() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrFieldNdnopendMask)
}

// RegisterSdramcr0Type SDRAM control register 0
type RegisterSdramcr0Type uint32

func (r *RegisterSdramcr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdramcr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdramcr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdramcr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdramcr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSdramcr0FieldPsEnumType bool

const (
	// RegisterSdramcr0FieldPsEnumPs_0 8bit
	RegisterSdramcr0FieldPsEnumPs_0 RegisterSdramcr0FieldPsEnumType = false

	// RegisterSdramcr0FieldPsEnumPs_1 16bit
	RegisterSdramcr0FieldPsEnumPs_1 RegisterSdramcr0FieldPsEnumType = true

	RegisterSdramcr0FieldPsShift = 0
	RegisterSdramcr0FieldPsMask  = 0x1
)

// GetPs Port Size
func (r *RegisterSdramcr0Type) GetPs() RegisterSdramcr0FieldPsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr0FieldPsMask) != 0
}

// SetPs Port Size
func (r *RegisterSdramcr0Type) SetPs(value RegisterSdramcr0FieldPsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdramcr0FieldPsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr0FieldPsMask)
	}
}

type RegisterSdramcr0FieldBlEnumType uint8

const (
	// RegisterSdramcr0FieldBlEnumBl_0 1
	RegisterSdramcr0FieldBlEnumBl_0 RegisterSdramcr0FieldBlEnumType = 0x0

	// RegisterSdramcr0FieldBlEnumBl_1 2
	RegisterSdramcr0FieldBlEnumBl_1 RegisterSdramcr0FieldBlEnumType = 0x1

	// RegisterSdramcr0FieldBlEnumBl_2 4
	RegisterSdramcr0FieldBlEnumBl_2 RegisterSdramcr0FieldBlEnumType = 0x2

	// RegisterSdramcr0FieldBlEnumBl_3 8
	RegisterSdramcr0FieldBlEnumBl_3 RegisterSdramcr0FieldBlEnumType = 0x3

	// RegisterSdramcr0FieldBlEnumBl_4 8
	RegisterSdramcr0FieldBlEnumBl_4 RegisterSdramcr0FieldBlEnumType = 0x4

	// RegisterSdramcr0FieldBlEnumBl_5 8
	RegisterSdramcr0FieldBlEnumBl_5 RegisterSdramcr0FieldBlEnumType = 0x5

	// RegisterSdramcr0FieldBlEnumBl_6 8
	RegisterSdramcr0FieldBlEnumBl_6 RegisterSdramcr0FieldBlEnumType = 0x6

	// RegisterSdramcr0FieldBlEnumBl_7 8
	RegisterSdramcr0FieldBlEnumBl_7 RegisterSdramcr0FieldBlEnumType = 0x7

	RegisterSdramcr0FieldBlShift = 4
	RegisterSdramcr0FieldBlMask  = 0x70
)

// GetBl Burst Length
func (r *RegisterSdramcr0Type) GetBl() RegisterSdramcr0FieldBlEnumType {
	return RegisterSdramcr0FieldBlEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr0FieldBlMask) >> RegisterSdramcr0FieldBlShift)
}

// SetBl Burst Length
func (r *RegisterSdramcr0Type) SetBl(value RegisterSdramcr0FieldBlEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr0FieldBlMask)|(uint32(value)<<RegisterSdramcr0FieldBlShift))
}

type RegisterSdramcr0FieldCol8EnumType bool

const (
	// RegisterSdramcr0FieldCol8EnumCol8_0 Column address bit number is decided by COL field.
	RegisterSdramcr0FieldCol8EnumCol8_0 RegisterSdramcr0FieldCol8EnumType = false

	// RegisterSdramcr0FieldCol8EnumCol8_1 Column address bit number is 8. COL field is ignored.
	RegisterSdramcr0FieldCol8EnumCol8_1 RegisterSdramcr0FieldCol8EnumType = true

	RegisterSdramcr0FieldCol8Shift = 7
	RegisterSdramcr0FieldCol8Mask  = 0x80
)

// GetCol8 Column 8 selection bit
func (r *RegisterSdramcr0Type) GetCol8() RegisterSdramcr0FieldCol8EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr0FieldCol8Mask) != 0
}

// SetCol8 Column 8 selection bit
func (r *RegisterSdramcr0Type) SetCol8(value RegisterSdramcr0FieldCol8EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdramcr0FieldCol8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr0FieldCol8Mask)
	}
}

type RegisterSdramcr0FieldColEnumType uint8

const (
	// RegisterSdramcr0FieldColEnumCol_0 12 bit
	RegisterSdramcr0FieldColEnumCol_0 RegisterSdramcr0FieldColEnumType = 0x0

	// RegisterSdramcr0FieldColEnumCol_1 11 bit
	RegisterSdramcr0FieldColEnumCol_1 RegisterSdramcr0FieldColEnumType = 0x1

	// RegisterSdramcr0FieldColEnumCol_2 10 bit
	RegisterSdramcr0FieldColEnumCol_2 RegisterSdramcr0FieldColEnumType = 0x2

	// RegisterSdramcr0FieldColEnumCol_3 9 bit
	RegisterSdramcr0FieldColEnumCol_3 RegisterSdramcr0FieldColEnumType = 0x3

	RegisterSdramcr0FieldColShift = 8
	RegisterSdramcr0FieldColMask  = 0x300
)

// GetCol Column address bit number
func (r *RegisterSdramcr0Type) GetCol() RegisterSdramcr0FieldColEnumType {
	return RegisterSdramcr0FieldColEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr0FieldColMask) >> RegisterSdramcr0FieldColShift)
}

// SetCol Column address bit number
func (r *RegisterSdramcr0Type) SetCol(value RegisterSdramcr0FieldColEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr0FieldColMask)|(uint32(value)<<RegisterSdramcr0FieldColShift))
}

type RegisterSdramcr0FieldClEnumType uint8

const (
	// RegisterSdramcr0FieldClEnumCl_0 1
	RegisterSdramcr0FieldClEnumCl_0 RegisterSdramcr0FieldClEnumType = 0x0

	// RegisterSdramcr0FieldClEnumCl_1 1
	RegisterSdramcr0FieldClEnumCl_1 RegisterSdramcr0FieldClEnumType = 0x1

	// RegisterSdramcr0FieldClEnumCl_2 2
	RegisterSdramcr0FieldClEnumCl_2 RegisterSdramcr0FieldClEnumType = 0x2

	// RegisterSdramcr0FieldClEnumCl_3 3
	RegisterSdramcr0FieldClEnumCl_3 RegisterSdramcr0FieldClEnumType = 0x3

	RegisterSdramcr0FieldClShift = 10
	RegisterSdramcr0FieldClMask  = 0xc00
)

// GetCl CAS Latency
func (r *RegisterSdramcr0Type) GetCl() RegisterSdramcr0FieldClEnumType {
	return RegisterSdramcr0FieldClEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr0FieldClMask) >> RegisterSdramcr0FieldClShift)
}

// SetCl CAS Latency
func (r *RegisterSdramcr0Type) SetCl(value RegisterSdramcr0FieldClEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr0FieldClMask)|(uint32(value)<<RegisterSdramcr0FieldClShift))
}

type RegisterSdramcr0FieldBank2EnumType bool

const (
	// RegisterSdramcr0FieldBank2EnumBank2_0 SDRAM device has 4 banks.
	RegisterSdramcr0FieldBank2EnumBank2_0 RegisterSdramcr0FieldBank2EnumType = false

	// RegisterSdramcr0FieldBank2EnumBank2_1 SDRAM device has 2 banks.
	RegisterSdramcr0FieldBank2EnumBank2_1 RegisterSdramcr0FieldBank2EnumType = true

	RegisterSdramcr0FieldBank2Shift = 14
	RegisterSdramcr0FieldBank2Mask  = 0x4000
)

// GetBank2 2 Bank selection bit
func (r *RegisterSdramcr0Type) GetBank2() RegisterSdramcr0FieldBank2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr0FieldBank2Mask) != 0
}

// SetBank2 2 Bank selection bit
func (r *RegisterSdramcr0Type) SetBank2(value RegisterSdramcr0FieldBank2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdramcr0FieldBank2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr0FieldBank2Mask)
	}
}

// RegisterSdramcr1Type SDRAM control register 1
type RegisterSdramcr1Type uint32

func (r *RegisterSdramcr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdramcr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdramcr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdramcr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdramcr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdramcr1FieldPre2actShift = 0
	RegisterSdramcr1FieldPre2actMask  = 0xf
)

// GetPre2act PRECHARGE to ACT/Refresh wait time
func (r *RegisterSdramcr1Type) GetPre2act() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr1FieldPre2actMask) >> RegisterSdramcr1FieldPre2actShift)
}

// SetPre2act PRECHARGE to ACT/Refresh wait time
func (r *RegisterSdramcr1Type) SetPre2act(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr1FieldPre2actMask)|(uint32(value)<<RegisterSdramcr1FieldPre2actShift))
}

const (
	RegisterSdramcr1FieldAct2rwShift = 4
	RegisterSdramcr1FieldAct2rwMask  = 0xf0
)

// GetAct2rw ACT to Read/Write wait time
func (r *RegisterSdramcr1Type) GetAct2rw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr1FieldAct2rwMask) >> RegisterSdramcr1FieldAct2rwShift)
}

// SetAct2rw ACT to Read/Write wait time
func (r *RegisterSdramcr1Type) SetAct2rw(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr1FieldAct2rwMask)|(uint32(value)<<RegisterSdramcr1FieldAct2rwShift))
}

const (
	RegisterSdramcr1FieldRfrcShift = 8
	RegisterSdramcr1FieldRfrcMask  = 0x1f00
)

// GetRfrc Refresh recovery time
func (r *RegisterSdramcr1Type) GetRfrc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr1FieldRfrcMask) >> RegisterSdramcr1FieldRfrcShift)
}

// SetRfrc Refresh recovery time
func (r *RegisterSdramcr1Type) SetRfrc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr1FieldRfrcMask)|(uint32(value)<<RegisterSdramcr1FieldRfrcShift))
}

const (
	RegisterSdramcr1FieldWrcShift = 13
	RegisterSdramcr1FieldWrcMask  = 0xe000
)

// GetWrc Write recovery time
func (r *RegisterSdramcr1Type) GetWrc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr1FieldWrcMask) >> RegisterSdramcr1FieldWrcShift)
}

// SetWrc Write recovery time
func (r *RegisterSdramcr1Type) SetWrc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr1FieldWrcMask)|(uint32(value)<<RegisterSdramcr1FieldWrcShift))
}

const (
	RegisterSdramcr1FieldCkeoffShift = 16
	RegisterSdramcr1FieldCkeoffMask  = 0xf0000
)

// GetCkeoff CKE OFF minimum time
func (r *RegisterSdramcr1Type) GetCkeoff() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr1FieldCkeoffMask) >> RegisterSdramcr1FieldCkeoffShift)
}

// SetCkeoff CKE OFF minimum time
func (r *RegisterSdramcr1Type) SetCkeoff(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr1FieldCkeoffMask)|(uint32(value)<<RegisterSdramcr1FieldCkeoffShift))
}

const (
	RegisterSdramcr1FieldAct2preShift = 20
	RegisterSdramcr1FieldAct2preMask  = 0xf00000
)

// GetAct2pre ACT to Precharge minimum time
func (r *RegisterSdramcr1Type) GetAct2pre() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr1FieldAct2preMask) >> RegisterSdramcr1FieldAct2preShift)
}

// SetAct2pre ACT to Precharge minimum time
func (r *RegisterSdramcr1Type) SetAct2pre(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr1FieldAct2preMask)|(uint32(value)<<RegisterSdramcr1FieldAct2preShift))
}

// RegisterSdramcr2Type SDRAM control register 2
type RegisterSdramcr2Type uint32

func (r *RegisterSdramcr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdramcr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdramcr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdramcr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdramcr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdramcr2FieldSrrcShift = 0
	RegisterSdramcr2FieldSrrcMask  = 0xff
)

// GetSrrc Self Refresh Recovery time
func (r *RegisterSdramcr2Type) GetSrrc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr2FieldSrrcMask) >> RegisterSdramcr2FieldSrrcShift)
}

// SetSrrc Self Refresh Recovery time
func (r *RegisterSdramcr2Type) SetSrrc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr2FieldSrrcMask)|(uint32(value)<<RegisterSdramcr2FieldSrrcShift))
}

const (
	RegisterSdramcr2FieldRef2refShift = 8
	RegisterSdramcr2FieldRef2refMask  = 0xff00
)

// GetRef2ref Refresh to Refresh wait time
func (r *RegisterSdramcr2Type) GetRef2ref() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr2FieldRef2refMask) >> RegisterSdramcr2FieldRef2refShift)
}

// SetRef2ref Refresh to Refresh wait time
func (r *RegisterSdramcr2Type) SetRef2ref(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr2FieldRef2refMask)|(uint32(value)<<RegisterSdramcr2FieldRef2refShift))
}

const (
	RegisterSdramcr2FieldAct2actShift = 16
	RegisterSdramcr2FieldAct2actMask  = 0xff0000
)

// GetAct2act ACT to ACT wait time
func (r *RegisterSdramcr2Type) GetAct2act() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr2FieldAct2actMask) >> RegisterSdramcr2FieldAct2actShift)
}

// SetAct2act ACT to ACT wait time
func (r *RegisterSdramcr2Type) SetAct2act(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr2FieldAct2actMask)|(uint32(value)<<RegisterSdramcr2FieldAct2actShift))
}

type RegisterSdramcr2FieldItoEnumType uint8

const (
	// RegisterSdramcr2FieldItoEnumIto_0 IDLE timeout period is 256*Prescale period.
	RegisterSdramcr2FieldItoEnumIto_0 RegisterSdramcr2FieldItoEnumType = 0x0

	// RegisterSdramcr2FieldItoEnumIto_1 IDLE timeout period is ITO*Prescale period.
	RegisterSdramcr2FieldItoEnumIto_1 RegisterSdramcr2FieldItoEnumType = 0x1

	// RegisterSdramcr2FieldItoEnumIto_2 IDLE timeout period is ITO*Prescale period.
	RegisterSdramcr2FieldItoEnumIto_2 RegisterSdramcr2FieldItoEnumType = 0x2

	// RegisterSdramcr2FieldItoEnumIto_3 IDLE timeout period is ITO*Prescale period.
	RegisterSdramcr2FieldItoEnumIto_3 RegisterSdramcr2FieldItoEnumType = 0x3

	// RegisterSdramcr2FieldItoEnumIto_4 IDLE timeout period is ITO*Prescale period.
	RegisterSdramcr2FieldItoEnumIto_4 RegisterSdramcr2FieldItoEnumType = 0x4

	// RegisterSdramcr2FieldItoEnumIto_5 IDLE timeout period is ITO*Prescale period.
	RegisterSdramcr2FieldItoEnumIto_5 RegisterSdramcr2FieldItoEnumType = 0x5

	// RegisterSdramcr2FieldItoEnumIto_6 IDLE timeout period is ITO*Prescale period.
	RegisterSdramcr2FieldItoEnumIto_6 RegisterSdramcr2FieldItoEnumType = 0x6

	// RegisterSdramcr2FieldItoEnumIto_7 IDLE timeout period is ITO*Prescale period.
	RegisterSdramcr2FieldItoEnumIto_7 RegisterSdramcr2FieldItoEnumType = 0x7

	// RegisterSdramcr2FieldItoEnumIto_8 IDLE timeout period is ITO*Prescale period.
	RegisterSdramcr2FieldItoEnumIto_8 RegisterSdramcr2FieldItoEnumType = 0x8

	// RegisterSdramcr2FieldItoEnumIto_9 IDLE timeout period is ITO*Prescale period.
	RegisterSdramcr2FieldItoEnumIto_9 RegisterSdramcr2FieldItoEnumType = 0x9

	RegisterSdramcr2FieldItoShift = 24
	RegisterSdramcr2FieldItoMask  = 0xff000000
)

// GetIto SDRAM Idle timeout
func (r *RegisterSdramcr2Type) GetIto() RegisterSdramcr2FieldItoEnumType {
	return RegisterSdramcr2FieldItoEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr2FieldItoMask) >> RegisterSdramcr2FieldItoShift)
}

// SetIto SDRAM Idle timeout
func (r *RegisterSdramcr2Type) SetIto(value RegisterSdramcr2FieldItoEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr2FieldItoMask)|(uint32(value)<<RegisterSdramcr2FieldItoShift))
}

// RegisterSdramcr3Type SDRAM control register 3
type RegisterSdramcr3Type uint32

func (r *RegisterSdramcr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSdramcr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSdramcr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSdramcr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSdramcr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSdramcr3FieldRenShift = 0
	RegisterSdramcr3FieldRenMask  = 0x1
)

// GetRen Refresh enable
func (r *RegisterSdramcr3Type) GetRen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr3FieldRenMask) != 0
}

// SetRen Refresh enable
func (r *RegisterSdramcr3Type) SetRen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSdramcr3FieldRenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr3FieldRenMask)
	}
}

type RegisterSdramcr3FieldReblEnumType uint8

const (
	// RegisterSdramcr3FieldReblEnumRebl_0 1
	RegisterSdramcr3FieldReblEnumRebl_0 RegisterSdramcr3FieldReblEnumType = 0x0

	// RegisterSdramcr3FieldReblEnumRebl_1 2
	RegisterSdramcr3FieldReblEnumRebl_1 RegisterSdramcr3FieldReblEnumType = 0x1

	// RegisterSdramcr3FieldReblEnumRebl_2 3
	RegisterSdramcr3FieldReblEnumRebl_2 RegisterSdramcr3FieldReblEnumType = 0x2

	// RegisterSdramcr3FieldReblEnumRebl_3 4
	RegisterSdramcr3FieldReblEnumRebl_3 RegisterSdramcr3FieldReblEnumType = 0x3

	// RegisterSdramcr3FieldReblEnumRebl_4 5
	RegisterSdramcr3FieldReblEnumRebl_4 RegisterSdramcr3FieldReblEnumType = 0x4

	// RegisterSdramcr3FieldReblEnumRebl_5 6
	RegisterSdramcr3FieldReblEnumRebl_5 RegisterSdramcr3FieldReblEnumType = 0x5

	// RegisterSdramcr3FieldReblEnumRebl_6 7
	RegisterSdramcr3FieldReblEnumRebl_6 RegisterSdramcr3FieldReblEnumType = 0x6

	// RegisterSdramcr3FieldReblEnumRebl_7 8
	RegisterSdramcr3FieldReblEnumRebl_7 RegisterSdramcr3FieldReblEnumType = 0x7

	RegisterSdramcr3FieldReblShift = 1
	RegisterSdramcr3FieldReblMask  = 0xe
)

// GetRebl Refresh burst length
func (r *RegisterSdramcr3Type) GetRebl() RegisterSdramcr3FieldReblEnumType {
	return RegisterSdramcr3FieldReblEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr3FieldReblMask) >> RegisterSdramcr3FieldReblShift)
}

// SetRebl Refresh burst length
func (r *RegisterSdramcr3Type) SetRebl(value RegisterSdramcr3FieldReblEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr3FieldReblMask)|(uint32(value)<<RegisterSdramcr3FieldReblShift))
}

type RegisterSdramcr3FieldPrescaleEnumType uint8

const (
	// RegisterSdramcr3FieldPrescaleEnumPrescale_0 256*16 cycle
	RegisterSdramcr3FieldPrescaleEnumPrescale_0 RegisterSdramcr3FieldPrescaleEnumType = 0x0

	// RegisterSdramcr3FieldPrescaleEnumPrescale_1 PRESCALE*16 cycle
	RegisterSdramcr3FieldPrescaleEnumPrescale_1 RegisterSdramcr3FieldPrescaleEnumType = 0x1

	// RegisterSdramcr3FieldPrescaleEnumPrescale_2 PRESCALE*16 cycle
	RegisterSdramcr3FieldPrescaleEnumPrescale_2 RegisterSdramcr3FieldPrescaleEnumType = 0x2

	// RegisterSdramcr3FieldPrescaleEnumPrescale_3 PRESCALE*16 cycle
	RegisterSdramcr3FieldPrescaleEnumPrescale_3 RegisterSdramcr3FieldPrescaleEnumType = 0x3

	// RegisterSdramcr3FieldPrescaleEnumPrescale_4 PRESCALE*16 cycle
	RegisterSdramcr3FieldPrescaleEnumPrescale_4 RegisterSdramcr3FieldPrescaleEnumType = 0x4

	// RegisterSdramcr3FieldPrescaleEnumPrescale_5 PRESCALE*16 cycle
	RegisterSdramcr3FieldPrescaleEnumPrescale_5 RegisterSdramcr3FieldPrescaleEnumType = 0x5

	// RegisterSdramcr3FieldPrescaleEnumPrescale_6 PRESCALE*16 cycle
	RegisterSdramcr3FieldPrescaleEnumPrescale_6 RegisterSdramcr3FieldPrescaleEnumType = 0x6

	// RegisterSdramcr3FieldPrescaleEnumPrescale_7 PRESCALE*16 cycle
	RegisterSdramcr3FieldPrescaleEnumPrescale_7 RegisterSdramcr3FieldPrescaleEnumType = 0x7

	// RegisterSdramcr3FieldPrescaleEnumPrescale_8 PRESCALE*16 cycle
	RegisterSdramcr3FieldPrescaleEnumPrescale_8 RegisterSdramcr3FieldPrescaleEnumType = 0x8

	// RegisterSdramcr3FieldPrescaleEnumPrescale_9 PRESCALE*16 cycle
	RegisterSdramcr3FieldPrescaleEnumPrescale_9 RegisterSdramcr3FieldPrescaleEnumType = 0x9

	RegisterSdramcr3FieldPrescaleShift = 8
	RegisterSdramcr3FieldPrescaleMask  = 0xff00
)

// GetPrescale Prescaler timer period
func (r *RegisterSdramcr3Type) GetPrescale() RegisterSdramcr3FieldPrescaleEnumType {
	return RegisterSdramcr3FieldPrescaleEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr3FieldPrescaleMask) >> RegisterSdramcr3FieldPrescaleShift)
}

// SetPrescale Prescaler timer period
func (r *RegisterSdramcr3Type) SetPrescale(value RegisterSdramcr3FieldPrescaleEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr3FieldPrescaleMask)|(uint32(value)<<RegisterSdramcr3FieldPrescaleShift))
}

type RegisterSdramcr3FieldRtEnumType uint8

const (
	// RegisterSdramcr3FieldRtEnumRt_0 256*Prescaler period
	RegisterSdramcr3FieldRtEnumRt_0 RegisterSdramcr3FieldRtEnumType = 0x0

	// RegisterSdramcr3FieldRtEnumRt_1 RT*Prescaler period
	RegisterSdramcr3FieldRtEnumRt_1 RegisterSdramcr3FieldRtEnumType = 0x1

	// RegisterSdramcr3FieldRtEnumRt_2 RT*Prescaler period
	RegisterSdramcr3FieldRtEnumRt_2 RegisterSdramcr3FieldRtEnumType = 0x2

	// RegisterSdramcr3FieldRtEnumRt_3 RT*Prescaler period
	RegisterSdramcr3FieldRtEnumRt_3 RegisterSdramcr3FieldRtEnumType = 0x3

	// RegisterSdramcr3FieldRtEnumRt_4 RT*Prescaler period
	RegisterSdramcr3FieldRtEnumRt_4 RegisterSdramcr3FieldRtEnumType = 0x4

	// RegisterSdramcr3FieldRtEnumRt_5 RT*Prescaler period
	RegisterSdramcr3FieldRtEnumRt_5 RegisterSdramcr3FieldRtEnumType = 0x5

	// RegisterSdramcr3FieldRtEnumRt_6 RT*Prescaler period
	RegisterSdramcr3FieldRtEnumRt_6 RegisterSdramcr3FieldRtEnumType = 0x6

	// RegisterSdramcr3FieldRtEnumRt_7 RT*Prescaler period
	RegisterSdramcr3FieldRtEnumRt_7 RegisterSdramcr3FieldRtEnumType = 0x7

	// RegisterSdramcr3FieldRtEnumRt_8 RT*Prescaler period
	RegisterSdramcr3FieldRtEnumRt_8 RegisterSdramcr3FieldRtEnumType = 0x8

	// RegisterSdramcr3FieldRtEnumRt_9 RT*Prescaler period
	RegisterSdramcr3FieldRtEnumRt_9 RegisterSdramcr3FieldRtEnumType = 0x9

	RegisterSdramcr3FieldRtShift = 16
	RegisterSdramcr3FieldRtMask  = 0xff0000
)

// GetRt Refresh timer period
func (r *RegisterSdramcr3Type) GetRt() RegisterSdramcr3FieldRtEnumType {
	return RegisterSdramcr3FieldRtEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr3FieldRtMask) >> RegisterSdramcr3FieldRtShift)
}

// SetRt Refresh timer period
func (r *RegisterSdramcr3Type) SetRt(value RegisterSdramcr3FieldRtEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr3FieldRtMask)|(uint32(value)<<RegisterSdramcr3FieldRtShift))
}

type RegisterSdramcr3FieldUtEnumType uint8

const (
	// RegisterSdramcr3FieldUtEnumUt_0 256*Prescaler period
	RegisterSdramcr3FieldUtEnumUt_0 RegisterSdramcr3FieldUtEnumType = 0x0

	// RegisterSdramcr3FieldUtEnumUt_1 UT*Prescaler period
	RegisterSdramcr3FieldUtEnumUt_1 RegisterSdramcr3FieldUtEnumType = 0x1

	// RegisterSdramcr3FieldUtEnumUt_2 UT*Prescaler period
	RegisterSdramcr3FieldUtEnumUt_2 RegisterSdramcr3FieldUtEnumType = 0x2

	// RegisterSdramcr3FieldUtEnumUt_3 UT*Prescaler period
	RegisterSdramcr3FieldUtEnumUt_3 RegisterSdramcr3FieldUtEnumType = 0x3

	// RegisterSdramcr3FieldUtEnumUt_4 UT*Prescaler period
	RegisterSdramcr3FieldUtEnumUt_4 RegisterSdramcr3FieldUtEnumType = 0x4

	// RegisterSdramcr3FieldUtEnumUt_5 UT*Prescaler period
	RegisterSdramcr3FieldUtEnumUt_5 RegisterSdramcr3FieldUtEnumType = 0x5

	// RegisterSdramcr3FieldUtEnumUt_6 UT*Prescaler period
	RegisterSdramcr3FieldUtEnumUt_6 RegisterSdramcr3FieldUtEnumType = 0x6

	// RegisterSdramcr3FieldUtEnumUt_7 UT*Prescaler period
	RegisterSdramcr3FieldUtEnumUt_7 RegisterSdramcr3FieldUtEnumType = 0x7

	// RegisterSdramcr3FieldUtEnumUt_8 UT*Prescaler period
	RegisterSdramcr3FieldUtEnumUt_8 RegisterSdramcr3FieldUtEnumType = 0x8

	// RegisterSdramcr3FieldUtEnumUt_9 UT*Prescaler period
	RegisterSdramcr3FieldUtEnumUt_9 RegisterSdramcr3FieldUtEnumType = 0x9

	RegisterSdramcr3FieldUtShift = 24
	RegisterSdramcr3FieldUtMask  = 0xff000000
)

// GetUt Refresh urgent threshold
func (r *RegisterSdramcr3Type) GetUt() RegisterSdramcr3FieldUtEnumType {
	return RegisterSdramcr3FieldUtEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSdramcr3FieldUtMask) >> RegisterSdramcr3FieldUtShift)
}

// SetUt Refresh urgent threshold
func (r *RegisterSdramcr3Type) SetUt(value RegisterSdramcr3FieldUtEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSdramcr3FieldUtMask)|(uint32(value)<<RegisterSdramcr3FieldUtShift))
}

// RegisterNandcr0Type NAND control register 0
type RegisterNandcr0Type uint32

func (r *RegisterNandcr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNandcr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNandcr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNandcr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNandcr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterNandcr0FieldPsEnumType bool

const (
	// RegisterNandcr0FieldPsEnumPs_0 8bit
	RegisterNandcr0FieldPsEnumPs_0 RegisterNandcr0FieldPsEnumType = false

	// RegisterNandcr0FieldPsEnumPs_1 16bit
	RegisterNandcr0FieldPsEnumPs_1 RegisterNandcr0FieldPsEnumType = true

	RegisterNandcr0FieldPsShift = 0
	RegisterNandcr0FieldPsMask  = 0x1
)

// GetPs Port Size
func (r *RegisterNandcr0Type) GetPs() RegisterNandcr0FieldPsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNandcr0FieldPsMask) != 0
}

// SetPs Port Size
func (r *RegisterNandcr0Type) SetPs(value RegisterNandcr0FieldPsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNandcr0FieldPsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNandcr0FieldPsMask)
	}
}

type RegisterNandcr0FieldSyncenEnumType bool

const (
	// RegisterNandcr0FieldSyncenEnumSyncen_0 Asynchronous mode is enabled.
	RegisterNandcr0FieldSyncenEnumSyncen_0 RegisterNandcr0FieldSyncenEnumType = false

	// RegisterNandcr0FieldSyncenEnumSyncen_1 Synchronous mode is enabled.
	RegisterNandcr0FieldSyncenEnumSyncen_1 RegisterNandcr0FieldSyncenEnumType = true

	RegisterNandcr0FieldSyncenShift = 1
	RegisterNandcr0FieldSyncenMask  = 0x2
)

// GetSyncen Select NAND controller mode.
func (r *RegisterNandcr0Type) GetSyncen() RegisterNandcr0FieldSyncenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNandcr0FieldSyncenMask) != 0
}

// SetSyncen Select NAND controller mode.
func (r *RegisterNandcr0Type) SetSyncen(value RegisterNandcr0FieldSyncenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNandcr0FieldSyncenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNandcr0FieldSyncenMask)
	}
}

type RegisterNandcr0FieldBlEnumType uint8

const (
	// RegisterNandcr0FieldBlEnumBl_0 1
	RegisterNandcr0FieldBlEnumBl_0 RegisterNandcr0FieldBlEnumType = 0x0

	// RegisterNandcr0FieldBlEnumBl_1 2
	RegisterNandcr0FieldBlEnumBl_1 RegisterNandcr0FieldBlEnumType = 0x1

	// RegisterNandcr0FieldBlEnumBl_2 4
	RegisterNandcr0FieldBlEnumBl_2 RegisterNandcr0FieldBlEnumType = 0x2

	// RegisterNandcr0FieldBlEnumBl_3 8
	RegisterNandcr0FieldBlEnumBl_3 RegisterNandcr0FieldBlEnumType = 0x3

	// RegisterNandcr0FieldBlEnumBl_4 16
	RegisterNandcr0FieldBlEnumBl_4 RegisterNandcr0FieldBlEnumType = 0x4

	// RegisterNandcr0FieldBlEnumBl_5 32
	RegisterNandcr0FieldBlEnumBl_5 RegisterNandcr0FieldBlEnumType = 0x5

	// RegisterNandcr0FieldBlEnumBl_6 64
	RegisterNandcr0FieldBlEnumBl_6 RegisterNandcr0FieldBlEnumType = 0x6

	// RegisterNandcr0FieldBlEnumBl_7 64
	RegisterNandcr0FieldBlEnumBl_7 RegisterNandcr0FieldBlEnumType = 0x7

	RegisterNandcr0FieldBlShift = 4
	RegisterNandcr0FieldBlMask  = 0x70
)

// GetBl Burst Length
func (r *RegisterNandcr0Type) GetBl() RegisterNandcr0FieldBlEnumType {
	return RegisterNandcr0FieldBlEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr0FieldBlMask) >> RegisterNandcr0FieldBlShift)
}

// SetBl Burst Length
func (r *RegisterNandcr0Type) SetBl(value RegisterNandcr0FieldBlEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr0FieldBlMask)|(uint32(value)<<RegisterNandcr0FieldBlShift))
}

type RegisterNandcr0FieldEdoEnumType bool

const (
	// RegisterNandcr0FieldEdoEnumEdo_0 EDO mode disabled
	RegisterNandcr0FieldEdoEnumEdo_0 RegisterNandcr0FieldEdoEnumType = false

	// RegisterNandcr0FieldEdoEnumEdo_1 EDO mode enabled
	RegisterNandcr0FieldEdoEnumEdo_1 RegisterNandcr0FieldEdoEnumType = true

	RegisterNandcr0FieldEdoShift = 7
	RegisterNandcr0FieldEdoMask  = 0x80
)

// GetEdo EDO mode enabled
func (r *RegisterNandcr0Type) GetEdo() RegisterNandcr0FieldEdoEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNandcr0FieldEdoMask) != 0
}

// SetEdo EDO mode enabled
func (r *RegisterNandcr0Type) SetEdo(value RegisterNandcr0FieldEdoEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNandcr0FieldEdoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNandcr0FieldEdoMask)
	}
}

type RegisterNandcr0FieldColEnumType uint8

const (
	// RegisterNandcr0FieldColEnumCol_0 16
	RegisterNandcr0FieldColEnumCol_0 RegisterNandcr0FieldColEnumType = 0x0

	// RegisterNandcr0FieldColEnumCol_1 15
	RegisterNandcr0FieldColEnumCol_1 RegisterNandcr0FieldColEnumType = 0x1

	// RegisterNandcr0FieldColEnumCol_2 14
	RegisterNandcr0FieldColEnumCol_2 RegisterNandcr0FieldColEnumType = 0x2

	// RegisterNandcr0FieldColEnumCol_3 13
	RegisterNandcr0FieldColEnumCol_3 RegisterNandcr0FieldColEnumType = 0x3

	// RegisterNandcr0FieldColEnumCol_4 12
	RegisterNandcr0FieldColEnumCol_4 RegisterNandcr0FieldColEnumType = 0x4

	// RegisterNandcr0FieldColEnumCol_5 11
	RegisterNandcr0FieldColEnumCol_5 RegisterNandcr0FieldColEnumType = 0x5

	// RegisterNandcr0FieldColEnumCol_6 10
	RegisterNandcr0FieldColEnumCol_6 RegisterNandcr0FieldColEnumType = 0x6

	// RegisterNandcr0FieldColEnumCol_7 9
	RegisterNandcr0FieldColEnumCol_7 RegisterNandcr0FieldColEnumType = 0x7

	RegisterNandcr0FieldColShift = 8
	RegisterNandcr0FieldColMask  = 0x700
)

// GetCol Column address bit number
func (r *RegisterNandcr0Type) GetCol() RegisterNandcr0FieldColEnumType {
	return RegisterNandcr0FieldColEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr0FieldColMask) >> RegisterNandcr0FieldColShift)
}

// SetCol Column address bit number
func (r *RegisterNandcr0Type) SetCol(value RegisterNandcr0FieldColEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr0FieldColMask)|(uint32(value)<<RegisterNandcr0FieldColShift))
}

// RegisterNandcr1Type NAND control register 1
type RegisterNandcr1Type uint32

func (r *RegisterNandcr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNandcr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNandcr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNandcr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNandcr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNandcr1FieldCesShift = 0
	RegisterNandcr1FieldCesMask  = 0xf
)

// GetCes CE setup time
func (r *RegisterNandcr1Type) GetCes() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr1FieldCesMask) >> RegisterNandcr1FieldCesShift)
}

// SetCes CE setup time
func (r *RegisterNandcr1Type) SetCes(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr1FieldCesMask)|(uint32(value)<<RegisterNandcr1FieldCesShift))
}

const (
	RegisterNandcr1FieldCehShift = 4
	RegisterNandcr1FieldCehMask  = 0xf0
)

// GetCeh CE hold time
func (r *RegisterNandcr1Type) GetCeh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr1FieldCehMask) >> RegisterNandcr1FieldCehShift)
}

// SetCeh CE hold time
func (r *RegisterNandcr1Type) SetCeh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr1FieldCehMask)|(uint32(value)<<RegisterNandcr1FieldCehShift))
}

const (
	RegisterNandcr1FieldWelShift = 8
	RegisterNandcr1FieldWelMask  = 0xf00
)

// GetWel WE# LOW time
func (r *RegisterNandcr1Type) GetWel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr1FieldWelMask) >> RegisterNandcr1FieldWelShift)
}

// SetWel WE# LOW time
func (r *RegisterNandcr1Type) SetWel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr1FieldWelMask)|(uint32(value)<<RegisterNandcr1FieldWelShift))
}

const (
	RegisterNandcr1FieldWehShift = 12
	RegisterNandcr1FieldWehMask  = 0xf000
)

// GetWeh WE# HIGH time
func (r *RegisterNandcr1Type) GetWeh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr1FieldWehMask) >> RegisterNandcr1FieldWehShift)
}

// SetWeh WE# HIGH time
func (r *RegisterNandcr1Type) SetWeh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr1FieldWehMask)|(uint32(value)<<RegisterNandcr1FieldWehShift))
}

const (
	RegisterNandcr1FieldRelShift = 16
	RegisterNandcr1FieldRelMask  = 0xf0000
)

// GetRel RE# LOW time
func (r *RegisterNandcr1Type) GetRel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr1FieldRelMask) >> RegisterNandcr1FieldRelShift)
}

// SetRel RE# LOW time
func (r *RegisterNandcr1Type) SetRel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr1FieldRelMask)|(uint32(value)<<RegisterNandcr1FieldRelShift))
}

const (
	RegisterNandcr1FieldRehShift = 20
	RegisterNandcr1FieldRehMask  = 0xf00000
)

// GetReh RE# HIGH time
func (r *RegisterNandcr1Type) GetReh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr1FieldRehMask) >> RegisterNandcr1FieldRehShift)
}

// SetReh RE# HIGH time
func (r *RegisterNandcr1Type) SetReh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr1FieldRehMask)|(uint32(value)<<RegisterNandcr1FieldRehShift))
}

const (
	RegisterNandcr1FieldTaShift = 24
	RegisterNandcr1FieldTaMask  = 0xf000000
)

// GetTa Turnaround time
func (r *RegisterNandcr1Type) GetTa() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr1FieldTaMask) >> RegisterNandcr1FieldTaShift)
}

// SetTa Turnaround time
func (r *RegisterNandcr1Type) SetTa(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr1FieldTaMask)|(uint32(value)<<RegisterNandcr1FieldTaShift))
}

const (
	RegisterNandcr1FieldCeitvShift = 28
	RegisterNandcr1FieldCeitvMask  = 0xf0000000
)

// GetCeitv CE# interval time
func (r *RegisterNandcr1Type) GetCeitv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr1FieldCeitvMask) >> RegisterNandcr1FieldCeitvShift)
}

// SetCeitv CE# interval time
func (r *RegisterNandcr1Type) SetCeitv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr1FieldCeitvMask)|(uint32(value)<<RegisterNandcr1FieldCeitvShift))
}

// RegisterNandcr2Type NAND control register 2
type RegisterNandcr2Type uint32

func (r *RegisterNandcr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNandcr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNandcr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNandcr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNandcr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNandcr2FieldTwhrShift = 0
	RegisterNandcr2FieldTwhrMask  = 0x3f
)

// GetTwhr WE# HIGH to RE# LOW wait time
func (r *RegisterNandcr2Type) GetTwhr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr2FieldTwhrMask) >> RegisterNandcr2FieldTwhrShift)
}

// SetTwhr WE# HIGH to RE# LOW wait time
func (r *RegisterNandcr2Type) SetTwhr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr2FieldTwhrMask)|(uint32(value)<<RegisterNandcr2FieldTwhrShift))
}

const (
	RegisterNandcr2FieldTrhwShift = 6
	RegisterNandcr2FieldTrhwMask  = 0xfc0
)

// GetTrhw RE# HIGH to WE# LOW wait time
func (r *RegisterNandcr2Type) GetTrhw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr2FieldTrhwMask) >> RegisterNandcr2FieldTrhwShift)
}

// SetTrhw RE# HIGH to WE# LOW wait time
func (r *RegisterNandcr2Type) SetTrhw(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr2FieldTrhwMask)|(uint32(value)<<RegisterNandcr2FieldTrhwShift))
}

const (
	RegisterNandcr2FieldTadlShift = 12
	RegisterNandcr2FieldTadlMask  = 0x3f000
)

// GetTadl ALE to WRITE Data start wait time
func (r *RegisterNandcr2Type) GetTadl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr2FieldTadlMask) >> RegisterNandcr2FieldTadlShift)
}

// SetTadl ALE to WRITE Data start wait time
func (r *RegisterNandcr2Type) SetTadl(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr2FieldTadlMask)|(uint32(value)<<RegisterNandcr2FieldTadlShift))
}

const (
	RegisterNandcr2FieldTrrShift = 18
	RegisterNandcr2FieldTrrMask  = 0xfc0000
)

// GetTrr Ready to RE# LOW min wait time
func (r *RegisterNandcr2Type) GetTrr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr2FieldTrrMask) >> RegisterNandcr2FieldTrrShift)
}

// SetTrr Ready to RE# LOW min wait time
func (r *RegisterNandcr2Type) SetTrr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr2FieldTrrMask)|(uint32(value)<<RegisterNandcr2FieldTrrShift))
}

const (
	RegisterNandcr2FieldTwbShift = 24
	RegisterNandcr2FieldTwbMask  = 0x3f000000
)

// GetTwb WE# HIGH to busy wait time
func (r *RegisterNandcr2Type) GetTwb() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr2FieldTwbMask) >> RegisterNandcr2FieldTwbShift)
}

// SetTwb WE# HIGH to busy wait time
func (r *RegisterNandcr2Type) SetTwb(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr2FieldTwbMask)|(uint32(value)<<RegisterNandcr2FieldTwbShift))
}

// RegisterNandcr3Type NAND control register 3
type RegisterNandcr3Type uint32

func (r *RegisterNandcr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNandcr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNandcr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNandcr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNandcr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNandcr3FieldNdopt1Shift = 0
	RegisterNandcr3FieldNdopt1Mask  = 0x1
)

// GetNdopt1 NAND option bit 1
func (r *RegisterNandcr3Type) GetNdopt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNandcr3FieldNdopt1Mask) != 0
}

// SetNdopt1 NAND option bit 1
func (r *RegisterNandcr3Type) SetNdopt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNandcr3FieldNdopt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNandcr3FieldNdopt1Mask)
	}
}

const (
	RegisterNandcr3FieldNdopt2Shift = 1
	RegisterNandcr3FieldNdopt2Mask  = 0x2
)

// GetNdopt2 NAND option bit 2
func (r *RegisterNandcr3Type) GetNdopt2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNandcr3FieldNdopt2Mask) != 0
}

// SetNdopt2 NAND option bit 2
func (r *RegisterNandcr3Type) SetNdopt2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNandcr3FieldNdopt2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNandcr3FieldNdopt2Mask)
	}
}

const (
	RegisterNandcr3FieldNdopt3Shift = 2
	RegisterNandcr3FieldNdopt3Mask  = 0x4
)

// GetNdopt3 NAND option bit 3
func (r *RegisterNandcr3Type) GetNdopt3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNandcr3FieldNdopt3Mask) != 0
}

// SetNdopt3 NAND option bit 3
func (r *RegisterNandcr3Type) SetNdopt3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNandcr3FieldNdopt3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNandcr3FieldNdopt3Mask)
	}
}

const (
	RegisterNandcr3FieldCleShift = 3
	RegisterNandcr3FieldCleMask  = 0x8
)

// GetCle NAND CLE Option
func (r *RegisterNandcr3Type) GetCle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNandcr3FieldCleMask) != 0
}

// SetCle NAND CLE Option
func (r *RegisterNandcr3Type) SetCle(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNandcr3FieldCleMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNandcr3FieldCleMask)
	}
}

const (
	RegisterNandcr3FieldRdsShift = 16
	RegisterNandcr3FieldRdsMask  = 0xf0000
)

// GetRds Read Data Setup cycle time.
func (r *RegisterNandcr3Type) GetRds() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr3FieldRdsMask) >> RegisterNandcr3FieldRdsShift)
}

// SetRds Read Data Setup cycle time.
func (r *RegisterNandcr3Type) SetRds(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr3FieldRdsMask)|(uint32(value)<<RegisterNandcr3FieldRdsShift))
}

const (
	RegisterNandcr3FieldRdhShift = 20
	RegisterNandcr3FieldRdhMask  = 0xf00000
)

// GetRdh Read Data Hold cycle time.
func (r *RegisterNandcr3Type) GetRdh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr3FieldRdhMask) >> RegisterNandcr3FieldRdhShift)
}

// SetRdh Read Data Hold cycle time.
func (r *RegisterNandcr3Type) SetRdh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr3FieldRdhMask)|(uint32(value)<<RegisterNandcr3FieldRdhShift))
}

const (
	RegisterNandcr3FieldWdsShift = 24
	RegisterNandcr3FieldWdsMask  = 0xf000000
)

// GetWds Write Data Setup cycle time.
func (r *RegisterNandcr3Type) GetWds() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr3FieldWdsMask) >> RegisterNandcr3FieldWdsShift)
}

// SetWds Write Data Setup cycle time.
func (r *RegisterNandcr3Type) SetWds(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr3FieldWdsMask)|(uint32(value)<<RegisterNandcr3FieldWdsShift))
}

const (
	RegisterNandcr3FieldWdhShift = 28
	RegisterNandcr3FieldWdhMask  = 0xf0000000
)

// GetWdh Write Data Hold cycle time.
func (r *RegisterNandcr3Type) GetWdh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNandcr3FieldWdhMask) >> RegisterNandcr3FieldWdhShift)
}

// SetWdh Write Data Hold cycle time.
func (r *RegisterNandcr3Type) SetWdh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNandcr3FieldWdhMask)|(uint32(value)<<RegisterNandcr3FieldWdhShift))
}

// RegisterNorcr0Type NOR control register 0
type RegisterNorcr0Type uint32

func (r *RegisterNorcr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNorcr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNorcr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNorcr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNorcr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterNorcr0FieldPsEnumType bool

const (
	// RegisterNorcr0FieldPsEnumPs_0 8bit
	RegisterNorcr0FieldPsEnumPs_0 RegisterNorcr0FieldPsEnumType = false

	// RegisterNorcr0FieldPsEnumPs_1 16bit
	RegisterNorcr0FieldPsEnumPs_1 RegisterNorcr0FieldPsEnumType = true

	RegisterNorcr0FieldPsShift = 0
	RegisterNorcr0FieldPsMask  = 0x1
)

// GetPs Port Size
func (r *RegisterNorcr0Type) GetPs() RegisterNorcr0FieldPsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNorcr0FieldPsMask) != 0
}

// SetPs Port Size
func (r *RegisterNorcr0Type) SetPs(value RegisterNorcr0FieldPsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNorcr0FieldPsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNorcr0FieldPsMask)
	}
}

type RegisterNorcr0FieldSyncenEnumType bool

const (
	// RegisterNorcr0FieldSyncenEnumSyncen_0 Asynchronous mode is enabled.
	RegisterNorcr0FieldSyncenEnumSyncen_0 RegisterNorcr0FieldSyncenEnumType = false

	// RegisterNorcr0FieldSyncenEnumSyncen_1 Synchronous mode is enabled.
	RegisterNorcr0FieldSyncenEnumSyncen_1 RegisterNorcr0FieldSyncenEnumType = true

	RegisterNorcr0FieldSyncenShift = 1
	RegisterNorcr0FieldSyncenMask  = 0x2
)

// GetSyncen Select NOR controller mode.
func (r *RegisterNorcr0Type) GetSyncen() RegisterNorcr0FieldSyncenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNorcr0FieldSyncenMask) != 0
}

// SetSyncen Select NOR controller mode.
func (r *RegisterNorcr0Type) SetSyncen(value RegisterNorcr0FieldSyncenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNorcr0FieldSyncenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNorcr0FieldSyncenMask)
	}
}

type RegisterNorcr0FieldBlEnumType uint8

const (
	// RegisterNorcr0FieldBlEnumBl_0 1
	RegisterNorcr0FieldBlEnumBl_0 RegisterNorcr0FieldBlEnumType = 0x0

	// RegisterNorcr0FieldBlEnumBl_1 2
	RegisterNorcr0FieldBlEnumBl_1 RegisterNorcr0FieldBlEnumType = 0x1

	// RegisterNorcr0FieldBlEnumBl_2 4
	RegisterNorcr0FieldBlEnumBl_2 RegisterNorcr0FieldBlEnumType = 0x2

	// RegisterNorcr0FieldBlEnumBl_3 8
	RegisterNorcr0FieldBlEnumBl_3 RegisterNorcr0FieldBlEnumType = 0x3

	// RegisterNorcr0FieldBlEnumBl_4 16
	RegisterNorcr0FieldBlEnumBl_4 RegisterNorcr0FieldBlEnumType = 0x4

	// RegisterNorcr0FieldBlEnumBl_5 32
	RegisterNorcr0FieldBlEnumBl_5 RegisterNorcr0FieldBlEnumType = 0x5

	// RegisterNorcr0FieldBlEnumBl_6 64
	RegisterNorcr0FieldBlEnumBl_6 RegisterNorcr0FieldBlEnumType = 0x6

	// RegisterNorcr0FieldBlEnumBl_7 64
	RegisterNorcr0FieldBlEnumBl_7 RegisterNorcr0FieldBlEnumType = 0x7

	RegisterNorcr0FieldBlShift = 4
	RegisterNorcr0FieldBlMask  = 0x70
)

// GetBl Burst Length
func (r *RegisterNorcr0Type) GetBl() RegisterNorcr0FieldBlEnumType {
	return RegisterNorcr0FieldBlEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr0FieldBlMask) >> RegisterNorcr0FieldBlShift)
}

// SetBl Burst Length
func (r *RegisterNorcr0Type) SetBl(value RegisterNorcr0FieldBlEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr0FieldBlMask)|(uint32(value)<<RegisterNorcr0FieldBlShift))
}

type RegisterNorcr0FieldAmEnumType uint8

const (
	// RegisterNorcr0FieldAmEnumAm_0 Address/Data MUX mode
	RegisterNorcr0FieldAmEnumAm_0 RegisterNorcr0FieldAmEnumType = 0x0

	// RegisterNorcr0FieldAmEnumAm_1 Advanced Address/Data MUX mode
	RegisterNorcr0FieldAmEnumAm_1 RegisterNorcr0FieldAmEnumType = 0x1

	// RegisterNorcr0FieldAmEnumAm_2 Address/Data non-MUX mode
	RegisterNorcr0FieldAmEnumAm_2 RegisterNorcr0FieldAmEnumType = 0x2

	// RegisterNorcr0FieldAmEnumAm_3 Address/Data non-MUX mode
	RegisterNorcr0FieldAmEnumAm_3 RegisterNorcr0FieldAmEnumType = 0x3

	RegisterNorcr0FieldAmShift = 8
	RegisterNorcr0FieldAmMask  = 0x300
)

// GetAm Address Mode
func (r *RegisterNorcr0Type) GetAm() RegisterNorcr0FieldAmEnumType {
	return RegisterNorcr0FieldAmEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr0FieldAmMask) >> RegisterNorcr0FieldAmShift)
}

// SetAm Address Mode
func (r *RegisterNorcr0Type) SetAm(value RegisterNorcr0FieldAmEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr0FieldAmMask)|(uint32(value)<<RegisterNorcr0FieldAmShift))
}

type RegisterNorcr0FieldAdvpEnumType bool

const (
	// RegisterNorcr0FieldAdvpEnumAdvp_0 ADV# is Low Active. In ASYNC mode, device sample address with ADV# rise edge; In SYNC mode, device sample address when ADV# is LOW.
	RegisterNorcr0FieldAdvpEnumAdvp_0 RegisterNorcr0FieldAdvpEnumType = false

	// RegisterNorcr0FieldAdvpEnumAdvp_1 ADV# is High Active. In ASYNC mode, device sample address with ADV# fall edge; In SYNC mode, device sample address when ADV# is HIGH.
	RegisterNorcr0FieldAdvpEnumAdvp_1 RegisterNorcr0FieldAdvpEnumType = true

	RegisterNorcr0FieldAdvpShift = 10
	RegisterNorcr0FieldAdvpMask  = 0x400
)

// GetAdvp ADV# polarity
func (r *RegisterNorcr0Type) GetAdvp() RegisterNorcr0FieldAdvpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNorcr0FieldAdvpMask) != 0
}

// SetAdvp ADV# polarity
func (r *RegisterNorcr0Type) SetAdvp(value RegisterNorcr0FieldAdvpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNorcr0FieldAdvpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNorcr0FieldAdvpMask)
	}
}

type RegisterNorcr0FieldAdvhEnumType bool

const (
	// RegisterNorcr0FieldAdvhEnumAdvh_0 ADV# is high during address hold state.
	RegisterNorcr0FieldAdvhEnumAdvh_0 RegisterNorcr0FieldAdvhEnumType = false

	// RegisterNorcr0FieldAdvhEnumAdvh_1 ADV# is low during address hold state.
	RegisterNorcr0FieldAdvhEnumAdvh_1 RegisterNorcr0FieldAdvhEnumType = true

	RegisterNorcr0FieldAdvhShift = 11
	RegisterNorcr0FieldAdvhMask  = 0x800
)

// GetAdvh ADV# level control during address hold state
func (r *RegisterNorcr0Type) GetAdvh() RegisterNorcr0FieldAdvhEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterNorcr0FieldAdvhMask) != 0
}

// SetAdvh ADV# level control during address hold state
func (r *RegisterNorcr0Type) SetAdvh(value RegisterNorcr0FieldAdvhEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterNorcr0FieldAdvhMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterNorcr0FieldAdvhMask)
	}
}

type RegisterNorcr0FieldColEnumType uint8

const (
	// RegisterNorcr0FieldColEnumCol_0 12 Bits
	RegisterNorcr0FieldColEnumCol_0 RegisterNorcr0FieldColEnumType = 0x0

	// RegisterNorcr0FieldColEnumCol_1 11 Bits
	RegisterNorcr0FieldColEnumCol_1 RegisterNorcr0FieldColEnumType = 0x1

	// RegisterNorcr0FieldColEnumCol_2 10 Bits
	RegisterNorcr0FieldColEnumCol_2 RegisterNorcr0FieldColEnumType = 0x2

	// RegisterNorcr0FieldColEnumCol_3 9 Bits
	RegisterNorcr0FieldColEnumCol_3 RegisterNorcr0FieldColEnumType = 0x3

	// RegisterNorcr0FieldColEnumCol_4 8 Bits
	RegisterNorcr0FieldColEnumCol_4 RegisterNorcr0FieldColEnumType = 0x4

	// RegisterNorcr0FieldColEnumCol_5 7 Bits
	RegisterNorcr0FieldColEnumCol_5 RegisterNorcr0FieldColEnumType = 0x5

	// RegisterNorcr0FieldColEnumCol_6 6 Bits
	RegisterNorcr0FieldColEnumCol_6 RegisterNorcr0FieldColEnumType = 0x6

	// RegisterNorcr0FieldColEnumCol_7 5 Bits
	RegisterNorcr0FieldColEnumCol_7 RegisterNorcr0FieldColEnumType = 0x7

	// RegisterNorcr0FieldColEnumCol_8 4 Bits
	RegisterNorcr0FieldColEnumCol_8 RegisterNorcr0FieldColEnumType = 0x8

	// RegisterNorcr0FieldColEnumCol_9 3 Bits
	RegisterNorcr0FieldColEnumCol_9 RegisterNorcr0FieldColEnumType = 0x9

	// RegisterNorcr0FieldColEnumCol_10 2 Bits
	RegisterNorcr0FieldColEnumCol_10 RegisterNorcr0FieldColEnumType = 0xa

	// RegisterNorcr0FieldColEnumCol_11 12 Bits
	RegisterNorcr0FieldColEnumCol_11 RegisterNorcr0FieldColEnumType = 0xb

	// RegisterNorcr0FieldColEnumCol_12 12 Bits
	RegisterNorcr0FieldColEnumCol_12 RegisterNorcr0FieldColEnumType = 0xc

	// RegisterNorcr0FieldColEnumCol_13 12 Bits
	RegisterNorcr0FieldColEnumCol_13 RegisterNorcr0FieldColEnumType = 0xd

	// RegisterNorcr0FieldColEnumCol_14 12 Bits
	RegisterNorcr0FieldColEnumCol_14 RegisterNorcr0FieldColEnumType = 0xe

	// RegisterNorcr0FieldColEnumCol_15 12 Bits
	RegisterNorcr0FieldColEnumCol_15 RegisterNorcr0FieldColEnumType = 0xf

	RegisterNorcr0FieldColShift = 12
	RegisterNorcr0FieldColMask  = 0xf000
)

// GetCol Column Address bit width
func (r *RegisterNorcr0Type) GetCol() RegisterNorcr0FieldColEnumType {
	return RegisterNorcr0FieldColEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr0FieldColMask) >> RegisterNorcr0FieldColShift)
}

// SetCol Column Address bit width
func (r *RegisterNorcr0Type) SetCol(value RegisterNorcr0FieldColEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr0FieldColMask)|(uint32(value)<<RegisterNorcr0FieldColShift))
}

// RegisterNorcr1Type NOR control register 1
type RegisterNorcr1Type uint32

func (r *RegisterNorcr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNorcr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNorcr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNorcr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNorcr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNorcr1FieldCesShift = 0
	RegisterNorcr1FieldCesMask  = 0xf
)

// GetCes CE setup time cycle
func (r *RegisterNorcr1Type) GetCes() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr1FieldCesMask) >> RegisterNorcr1FieldCesShift)
}

// SetCes CE setup time cycle
func (r *RegisterNorcr1Type) SetCes(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr1FieldCesMask)|(uint32(value)<<RegisterNorcr1FieldCesShift))
}

const (
	RegisterNorcr1FieldCehShift = 4
	RegisterNorcr1FieldCehMask  = 0xf0
)

// GetCeh CE hold min time (CEH+1) cycle
func (r *RegisterNorcr1Type) GetCeh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr1FieldCehMask) >> RegisterNorcr1FieldCehShift)
}

// SetCeh CE hold min time (CEH+1) cycle
func (r *RegisterNorcr1Type) SetCeh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr1FieldCehMask)|(uint32(value)<<RegisterNorcr1FieldCehShift))
}

const (
	RegisterNorcr1FieldAsShift = 8
	RegisterNorcr1FieldAsMask  = 0xf00
)

// GetAs Address setup time
func (r *RegisterNorcr1Type) GetAs() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr1FieldAsMask) >> RegisterNorcr1FieldAsShift)
}

// SetAs Address setup time
func (r *RegisterNorcr1Type) SetAs(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr1FieldAsMask)|(uint32(value)<<RegisterNorcr1FieldAsShift))
}

const (
	RegisterNorcr1FieldAhShift = 12
	RegisterNorcr1FieldAhMask  = 0xf000
)

// GetAh Address hold time
func (r *RegisterNorcr1Type) GetAh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr1FieldAhMask) >> RegisterNorcr1FieldAhShift)
}

// SetAh Address hold time
func (r *RegisterNorcr1Type) SetAh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr1FieldAhMask)|(uint32(value)<<RegisterNorcr1FieldAhShift))
}

const (
	RegisterNorcr1FieldWelShift = 16
	RegisterNorcr1FieldWelMask  = 0xf0000
)

// GetWel WE LOW time (WEL+1) cycle
func (r *RegisterNorcr1Type) GetWel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr1FieldWelMask) >> RegisterNorcr1FieldWelShift)
}

// SetWel WE LOW time (WEL+1) cycle
func (r *RegisterNorcr1Type) SetWel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr1FieldWelMask)|(uint32(value)<<RegisterNorcr1FieldWelShift))
}

const (
	RegisterNorcr1FieldWehShift = 20
	RegisterNorcr1FieldWehMask  = 0xf00000
)

// GetWeh WE HIGH time (WEH+1) cycle
func (r *RegisterNorcr1Type) GetWeh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr1FieldWehMask) >> RegisterNorcr1FieldWehShift)
}

// SetWeh WE HIGH time (WEH+1) cycle
func (r *RegisterNorcr1Type) SetWeh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr1FieldWehMask)|(uint32(value)<<RegisterNorcr1FieldWehShift))
}

const (
	RegisterNorcr1FieldRelShift = 24
	RegisterNorcr1FieldRelMask  = 0xf000000
)

// GetRel RE LOW time (REL+1) cycle
func (r *RegisterNorcr1Type) GetRel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr1FieldRelMask) >> RegisterNorcr1FieldRelShift)
}

// SetRel RE LOW time (REL+1) cycle
func (r *RegisterNorcr1Type) SetRel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr1FieldRelMask)|(uint32(value)<<RegisterNorcr1FieldRelShift))
}

const (
	RegisterNorcr1FieldRehShift = 28
	RegisterNorcr1FieldRehMask  = 0xf0000000
)

// GetReh RE HIGH time (REH+1) cycle
func (r *RegisterNorcr1Type) GetReh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr1FieldRehMask) >> RegisterNorcr1FieldRehShift)
}

// SetReh RE HIGH time (REH+1) cycle
func (r *RegisterNorcr1Type) SetReh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr1FieldRehMask)|(uint32(value)<<RegisterNorcr1FieldRehShift))
}

// RegisterNorcr2Type NOR control register 2
type RegisterNorcr2Type uint32

func (r *RegisterNorcr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNorcr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNorcr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNorcr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNorcr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNorcr2FieldTaShift = 8
	RegisterNorcr2FieldTaMask  = 0xf00
)

// GetTa Turnaround time cycle
func (r *RegisterNorcr2Type) GetTa() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr2FieldTaMask) >> RegisterNorcr2FieldTaShift)
}

// SetTa Turnaround time cycle
func (r *RegisterNorcr2Type) SetTa(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr2FieldTaMask)|(uint32(value)<<RegisterNorcr2FieldTaShift))
}

const (
	RegisterNorcr2FieldAwdhShift = 12
	RegisterNorcr2FieldAwdhMask  = 0xf000
)

// GetAwdh Address to write data hold time cycle
func (r *RegisterNorcr2Type) GetAwdh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr2FieldAwdhMask) >> RegisterNorcr2FieldAwdhShift)
}

// SetAwdh Address to write data hold time cycle
func (r *RegisterNorcr2Type) SetAwdh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr2FieldAwdhMask)|(uint32(value)<<RegisterNorcr2FieldAwdhShift))
}

const (
	RegisterNorcr2FieldLcShift = 16
	RegisterNorcr2FieldLcMask  = 0xf0000
)

// GetLc Latency count
func (r *RegisterNorcr2Type) GetLc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr2FieldLcMask) >> RegisterNorcr2FieldLcShift)
}

// SetLc Latency count
func (r *RegisterNorcr2Type) SetLc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr2FieldLcMask)|(uint32(value)<<RegisterNorcr2FieldLcShift))
}

const (
	RegisterNorcr2FieldRdShift = 20
	RegisterNorcr2FieldRdMask  = 0xf00000
)

// GetRd Read cycle time
func (r *RegisterNorcr2Type) GetRd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr2FieldRdMask) >> RegisterNorcr2FieldRdShift)
}

// SetRd Read cycle time
func (r *RegisterNorcr2Type) SetRd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr2FieldRdMask)|(uint32(value)<<RegisterNorcr2FieldRdShift))
}

const (
	RegisterNorcr2FieldCeitvShift = 24
	RegisterNorcr2FieldCeitvMask  = 0xf000000
)

// GetCeitv CE# interval min time
func (r *RegisterNorcr2Type) GetCeitv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr2FieldCeitvMask) >> RegisterNorcr2FieldCeitvShift)
}

// SetCeitv CE# interval min time
func (r *RegisterNorcr2Type) SetCeitv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr2FieldCeitvMask)|(uint32(value)<<RegisterNorcr2FieldCeitvShift))
}

const (
	RegisterNorcr2FieldRdhShift = 28
	RegisterNorcr2FieldRdhMask  = 0xf0000000
)

// GetRdh Read cycle hold time
func (r *RegisterNorcr2Type) GetRdh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr2FieldRdhMask) >> RegisterNorcr2FieldRdhShift)
}

// SetRdh Read cycle hold time
func (r *RegisterNorcr2Type) SetRdh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr2FieldRdhMask)|(uint32(value)<<RegisterNorcr2FieldRdhShift))
}

// RegisterNorcr3Type NOR control register 3
type RegisterNorcr3Type uint32

func (r *RegisterNorcr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterNorcr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterNorcr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterNorcr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterNorcr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterNorcr3FieldAssrShift = 0
	RegisterNorcr3FieldAssrMask  = 0xf
)

// GetAssr Address setup time for synchronous read
func (r *RegisterNorcr3Type) GetAssr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr3FieldAssrMask) >> RegisterNorcr3FieldAssrShift)
}

// SetAssr Address setup time for synchronous read
func (r *RegisterNorcr3Type) SetAssr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr3FieldAssrMask)|(uint32(value)<<RegisterNorcr3FieldAssrShift))
}

const (
	RegisterNorcr3FieldAhsrShift = 4
	RegisterNorcr3FieldAhsrMask  = 0xf0
)

// GetAhsr Address hold time for synchronous read
func (r *RegisterNorcr3Type) GetAhsr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterNorcr3FieldAhsrMask) >> RegisterNorcr3FieldAhsrShift)
}

// SetAhsr Address hold time for synchronous read
func (r *RegisterNorcr3Type) SetAhsr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterNorcr3FieldAhsrMask)|(uint32(value)<<RegisterNorcr3FieldAhsrShift))
}

// RegisterSramcr0Type SRAM control register 0
type RegisterSramcr0Type uint32

func (r *RegisterSramcr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramcr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramcr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramcr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramcr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSramcr0FieldPsEnumType bool

const (
	// RegisterSramcr0FieldPsEnumPs_0 8bit
	RegisterSramcr0FieldPsEnumPs_0 RegisterSramcr0FieldPsEnumType = false

	// RegisterSramcr0FieldPsEnumPs_1 16bit
	RegisterSramcr0FieldPsEnumPs_1 RegisterSramcr0FieldPsEnumType = true

	RegisterSramcr0FieldPsShift = 0
	RegisterSramcr0FieldPsMask  = 0x1
)

// GetPs Port Size
func (r *RegisterSramcr0Type) GetPs() RegisterSramcr0FieldPsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcr0FieldPsMask) != 0
}

// SetPs Port Size
func (r *RegisterSramcr0Type) SetPs(value RegisterSramcr0FieldPsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcr0FieldPsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcr0FieldPsMask)
	}
}

type RegisterSramcr0FieldSyncenEnumType bool

const (
	// RegisterSramcr0FieldSyncenEnumSyncen_0 Asynchronous mode is enabled.
	RegisterSramcr0FieldSyncenEnumSyncen_0 RegisterSramcr0FieldSyncenEnumType = false

	// RegisterSramcr0FieldSyncenEnumSyncen_1 Synchronous mode is enabled.
	RegisterSramcr0FieldSyncenEnumSyncen_1 RegisterSramcr0FieldSyncenEnumType = true

	RegisterSramcr0FieldSyncenShift = 1
	RegisterSramcr0FieldSyncenMask  = 0x2
)

// GetSyncen Select SRAM controller mode.
func (r *RegisterSramcr0Type) GetSyncen() RegisterSramcr0FieldSyncenEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcr0FieldSyncenMask) != 0
}

// SetSyncen Select SRAM controller mode.
func (r *RegisterSramcr0Type) SetSyncen(value RegisterSramcr0FieldSyncenEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcr0FieldSyncenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcr0FieldSyncenMask)
	}
}

type RegisterSramcr0FieldBlEnumType uint8

const (
	// RegisterSramcr0FieldBlEnumBl_0 1
	RegisterSramcr0FieldBlEnumBl_0 RegisterSramcr0FieldBlEnumType = 0x0

	// RegisterSramcr0FieldBlEnumBl_1 2
	RegisterSramcr0FieldBlEnumBl_1 RegisterSramcr0FieldBlEnumType = 0x1

	// RegisterSramcr0FieldBlEnumBl_2 4
	RegisterSramcr0FieldBlEnumBl_2 RegisterSramcr0FieldBlEnumType = 0x2

	// RegisterSramcr0FieldBlEnumBl_3 8
	RegisterSramcr0FieldBlEnumBl_3 RegisterSramcr0FieldBlEnumType = 0x3

	// RegisterSramcr0FieldBlEnumBl_4 16
	RegisterSramcr0FieldBlEnumBl_4 RegisterSramcr0FieldBlEnumType = 0x4

	// RegisterSramcr0FieldBlEnumBl_5 32
	RegisterSramcr0FieldBlEnumBl_5 RegisterSramcr0FieldBlEnumType = 0x5

	// RegisterSramcr0FieldBlEnumBl_6 64
	RegisterSramcr0FieldBlEnumBl_6 RegisterSramcr0FieldBlEnumType = 0x6

	// RegisterSramcr0FieldBlEnumBl_7 64
	RegisterSramcr0FieldBlEnumBl_7 RegisterSramcr0FieldBlEnumType = 0x7

	RegisterSramcr0FieldBlShift = 4
	RegisterSramcr0FieldBlMask  = 0x70
)

// GetBl Burst Length
func (r *RegisterSramcr0Type) GetBl() RegisterSramcr0FieldBlEnumType {
	return RegisterSramcr0FieldBlEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr0FieldBlMask) >> RegisterSramcr0FieldBlShift)
}

// SetBl Burst Length
func (r *RegisterSramcr0Type) SetBl(value RegisterSramcr0FieldBlEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr0FieldBlMask)|(uint32(value)<<RegisterSramcr0FieldBlShift))
}

type RegisterSramcr0FieldAmEnumType uint8

const (
	// RegisterSramcr0FieldAmEnumAm_0 Address/Data MUX mode
	RegisterSramcr0FieldAmEnumAm_0 RegisterSramcr0FieldAmEnumType = 0x0

	// RegisterSramcr0FieldAmEnumAm_1 Advanced Address/Data MUX mode
	RegisterSramcr0FieldAmEnumAm_1 RegisterSramcr0FieldAmEnumType = 0x1

	// RegisterSramcr0FieldAmEnumAm_2 Address/Data non-MUX mode
	RegisterSramcr0FieldAmEnumAm_2 RegisterSramcr0FieldAmEnumType = 0x2

	// RegisterSramcr0FieldAmEnumAm_3 Address/Data non-MUX mode
	RegisterSramcr0FieldAmEnumAm_3 RegisterSramcr0FieldAmEnumType = 0x3

	RegisterSramcr0FieldAmShift = 8
	RegisterSramcr0FieldAmMask  = 0x300
)

// GetAm Address Mode
func (r *RegisterSramcr0Type) GetAm() RegisterSramcr0FieldAmEnumType {
	return RegisterSramcr0FieldAmEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr0FieldAmMask) >> RegisterSramcr0FieldAmShift)
}

// SetAm Address Mode
func (r *RegisterSramcr0Type) SetAm(value RegisterSramcr0FieldAmEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr0FieldAmMask)|(uint32(value)<<RegisterSramcr0FieldAmShift))
}

type RegisterSramcr0FieldAdvpEnumType bool

const (
	// RegisterSramcr0FieldAdvpEnumAdvp_0 ADV# is Low Active. In ASYNC mode, device sample address with ADV# rise edge; In SYNC mode, device sample address when ADV# is LOW.
	RegisterSramcr0FieldAdvpEnumAdvp_0 RegisterSramcr0FieldAdvpEnumType = false

	// RegisterSramcr0FieldAdvpEnumAdvp_1 ADV# is High Active. In ASYNC mode, device sample address with ADV# fall edge; In SYNC mode, device sample address when ADV# is HIGH.
	RegisterSramcr0FieldAdvpEnumAdvp_1 RegisterSramcr0FieldAdvpEnumType = true

	RegisterSramcr0FieldAdvpShift = 10
	RegisterSramcr0FieldAdvpMask  = 0x400
)

// GetAdvp ADV# polarity
func (r *RegisterSramcr0Type) GetAdvp() RegisterSramcr0FieldAdvpEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcr0FieldAdvpMask) != 0
}

// SetAdvp ADV# polarity
func (r *RegisterSramcr0Type) SetAdvp(value RegisterSramcr0FieldAdvpEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcr0FieldAdvpMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcr0FieldAdvpMask)
	}
}

type RegisterSramcr0FieldAdvhEnumType bool

const (
	// RegisterSramcr0FieldAdvhEnumAdvh_0 ADV# is high during address hold state.
	RegisterSramcr0FieldAdvhEnumAdvh_0 RegisterSramcr0FieldAdvhEnumType = false

	// RegisterSramcr0FieldAdvhEnumAdvh_1 ADV# is low during address hold state.
	RegisterSramcr0FieldAdvhEnumAdvh_1 RegisterSramcr0FieldAdvhEnumType = true

	RegisterSramcr0FieldAdvhShift = 11
	RegisterSramcr0FieldAdvhMask  = 0x800
)

// GetAdvh ADV# level control during address hold state
func (r *RegisterSramcr0Type) GetAdvh() RegisterSramcr0FieldAdvhEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSramcr0FieldAdvhMask) != 0
}

// SetAdvh ADV# level control during address hold state
func (r *RegisterSramcr0Type) SetAdvh(value RegisterSramcr0FieldAdvhEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSramcr0FieldAdvhMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSramcr0FieldAdvhMask)
	}
}

type RegisterSramcr0FieldColEnumType uint8

const (
	// RegisterSramcr0FieldColEnumCol_0 12 Bits
	RegisterSramcr0FieldColEnumCol_0 RegisterSramcr0FieldColEnumType = 0x0

	// RegisterSramcr0FieldColEnumCol_1 11 Bits
	RegisterSramcr0FieldColEnumCol_1 RegisterSramcr0FieldColEnumType = 0x1

	// RegisterSramcr0FieldColEnumCol_2 10 Bits
	RegisterSramcr0FieldColEnumCol_2 RegisterSramcr0FieldColEnumType = 0x2

	// RegisterSramcr0FieldColEnumCol_3 9 Bits
	RegisterSramcr0FieldColEnumCol_3 RegisterSramcr0FieldColEnumType = 0x3

	// RegisterSramcr0FieldColEnumCol_4 8 Bits
	RegisterSramcr0FieldColEnumCol_4 RegisterSramcr0FieldColEnumType = 0x4

	// RegisterSramcr0FieldColEnumCol_5 7 Bits
	RegisterSramcr0FieldColEnumCol_5 RegisterSramcr0FieldColEnumType = 0x5

	// RegisterSramcr0FieldColEnumCol_6 6 Bits
	RegisterSramcr0FieldColEnumCol_6 RegisterSramcr0FieldColEnumType = 0x6

	// RegisterSramcr0FieldColEnumCol_7 5 Bits
	RegisterSramcr0FieldColEnumCol_7 RegisterSramcr0FieldColEnumType = 0x7

	// RegisterSramcr0FieldColEnumCol_8 4 Bits
	RegisterSramcr0FieldColEnumCol_8 RegisterSramcr0FieldColEnumType = 0x8

	// RegisterSramcr0FieldColEnumCol_9 3 Bits
	RegisterSramcr0FieldColEnumCol_9 RegisterSramcr0FieldColEnumType = 0x9

	// RegisterSramcr0FieldColEnumCol_10 2 Bits
	RegisterSramcr0FieldColEnumCol_10 RegisterSramcr0FieldColEnumType = 0xa

	// RegisterSramcr0FieldColEnumCol_11 12 Bits
	RegisterSramcr0FieldColEnumCol_11 RegisterSramcr0FieldColEnumType = 0xb

	// RegisterSramcr0FieldColEnumCol_12 12 Bits
	RegisterSramcr0FieldColEnumCol_12 RegisterSramcr0FieldColEnumType = 0xc

	// RegisterSramcr0FieldColEnumCol_13 12 Bits
	RegisterSramcr0FieldColEnumCol_13 RegisterSramcr0FieldColEnumType = 0xd

	// RegisterSramcr0FieldColEnumCol_14 12 Bits
	RegisterSramcr0FieldColEnumCol_14 RegisterSramcr0FieldColEnumType = 0xe

	// RegisterSramcr0FieldColEnumCol_15 12 Bits
	RegisterSramcr0FieldColEnumCol_15 RegisterSramcr0FieldColEnumType = 0xf

	RegisterSramcr0FieldColShift = 12
	RegisterSramcr0FieldColMask  = 0xf000
)

// GetCol Column Address bit width
func (r *RegisterSramcr0Type) GetCol() RegisterSramcr0FieldColEnumType {
	return RegisterSramcr0FieldColEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr0FieldColMask) >> RegisterSramcr0FieldColShift)
}

// SetCol Column Address bit width
func (r *RegisterSramcr0Type) SetCol(value RegisterSramcr0FieldColEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr0FieldColMask)|(uint32(value)<<RegisterSramcr0FieldColShift))
}

// RegisterSramcr1Type SRAM control register 1
type RegisterSramcr1Type uint32

func (r *RegisterSramcr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramcr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramcr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramcr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramcr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramcr1FieldCesShift = 0
	RegisterSramcr1FieldCesMask  = 0xf
)

// GetCes CE setup time cycle
func (r *RegisterSramcr1Type) GetCes() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr1FieldCesMask) >> RegisterSramcr1FieldCesShift)
}

// SetCes CE setup time cycle
func (r *RegisterSramcr1Type) SetCes(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr1FieldCesMask)|(uint32(value)<<RegisterSramcr1FieldCesShift))
}

const (
	RegisterSramcr1FieldCehShift = 4
	RegisterSramcr1FieldCehMask  = 0xf0
)

// GetCeh CE hold min time
func (r *RegisterSramcr1Type) GetCeh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr1FieldCehMask) >> RegisterSramcr1FieldCehShift)
}

// SetCeh CE hold min time
func (r *RegisterSramcr1Type) SetCeh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr1FieldCehMask)|(uint32(value)<<RegisterSramcr1FieldCehShift))
}

const (
	RegisterSramcr1FieldAsShift = 8
	RegisterSramcr1FieldAsMask  = 0xf00
)

// GetAs Address setup time
func (r *RegisterSramcr1Type) GetAs() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr1FieldAsMask) >> RegisterSramcr1FieldAsShift)
}

// SetAs Address setup time
func (r *RegisterSramcr1Type) SetAs(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr1FieldAsMask)|(uint32(value)<<RegisterSramcr1FieldAsShift))
}

const (
	RegisterSramcr1FieldAhShift = 12
	RegisterSramcr1FieldAhMask  = 0xf000
)

// GetAh Address hold time
func (r *RegisterSramcr1Type) GetAh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr1FieldAhMask) >> RegisterSramcr1FieldAhShift)
}

// SetAh Address hold time
func (r *RegisterSramcr1Type) SetAh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr1FieldAhMask)|(uint32(value)<<RegisterSramcr1FieldAhShift))
}

const (
	RegisterSramcr1FieldWelShift = 16
	RegisterSramcr1FieldWelMask  = 0xf0000
)

// GetWel WE LOW time (WEL+1) cycle
func (r *RegisterSramcr1Type) GetWel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr1FieldWelMask) >> RegisterSramcr1FieldWelShift)
}

// SetWel WE LOW time (WEL+1) cycle
func (r *RegisterSramcr1Type) SetWel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr1FieldWelMask)|(uint32(value)<<RegisterSramcr1FieldWelShift))
}

const (
	RegisterSramcr1FieldWehShift = 20
	RegisterSramcr1FieldWehMask  = 0xf00000
)

// GetWeh WE HIGH time (WEH+1) cycle
func (r *RegisterSramcr1Type) GetWeh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr1FieldWehMask) >> RegisterSramcr1FieldWehShift)
}

// SetWeh WE HIGH time (WEH+1) cycle
func (r *RegisterSramcr1Type) SetWeh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr1FieldWehMask)|(uint32(value)<<RegisterSramcr1FieldWehShift))
}

const (
	RegisterSramcr1FieldRelShift = 24
	RegisterSramcr1FieldRelMask  = 0xf000000
)

// GetRel RE LOW time (REL+1) cycle
func (r *RegisterSramcr1Type) GetRel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr1FieldRelMask) >> RegisterSramcr1FieldRelShift)
}

// SetRel RE LOW time (REL+1) cycle
func (r *RegisterSramcr1Type) SetRel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr1FieldRelMask)|(uint32(value)<<RegisterSramcr1FieldRelShift))
}

const (
	RegisterSramcr1FieldRehShift = 28
	RegisterSramcr1FieldRehMask  = 0xf0000000
)

// GetReh RE HIGH time (REH+1) cycle
func (r *RegisterSramcr1Type) GetReh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr1FieldRehMask) >> RegisterSramcr1FieldRehShift)
}

// SetReh RE HIGH time (REH+1) cycle
func (r *RegisterSramcr1Type) SetReh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr1FieldRehMask)|(uint32(value)<<RegisterSramcr1FieldRehShift))
}

// RegisterSramcr2Type SRAM control register 2
type RegisterSramcr2Type uint32

func (r *RegisterSramcr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramcr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramcr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramcr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramcr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSramcr2FieldWdsShift = 0
	RegisterSramcr2FieldWdsMask  = 0xf
)

// GetWds Write Data setup time (WDS+1) cycle
func (r *RegisterSramcr2Type) GetWds() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr2FieldWdsMask) >> RegisterSramcr2FieldWdsShift)
}

// SetWds Write Data setup time (WDS+1) cycle
func (r *RegisterSramcr2Type) SetWds(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr2FieldWdsMask)|(uint32(value)<<RegisterSramcr2FieldWdsShift))
}

const (
	RegisterSramcr2FieldWdhShift = 4
	RegisterSramcr2FieldWdhMask  = 0xf0
)

// GetWdh Write Data hold time WDH cycle
func (r *RegisterSramcr2Type) GetWdh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr2FieldWdhMask) >> RegisterSramcr2FieldWdhShift)
}

// SetWdh Write Data hold time WDH cycle
func (r *RegisterSramcr2Type) SetWdh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr2FieldWdhMask)|(uint32(value)<<RegisterSramcr2FieldWdhShift))
}

const (
	RegisterSramcr2FieldTaShift = 8
	RegisterSramcr2FieldTaMask  = 0xf00
)

// GetTa Turnaround time cycle
func (r *RegisterSramcr2Type) GetTa() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr2FieldTaMask) >> RegisterSramcr2FieldTaShift)
}

// SetTa Turnaround time cycle
func (r *RegisterSramcr2Type) SetTa(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr2FieldTaMask)|(uint32(value)<<RegisterSramcr2FieldTaShift))
}

const (
	RegisterSramcr2FieldAwdhShift = 12
	RegisterSramcr2FieldAwdhMask  = 0xf000
)

// GetAwdh Address to write data hold time cycle
func (r *RegisterSramcr2Type) GetAwdh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr2FieldAwdhMask) >> RegisterSramcr2FieldAwdhShift)
}

// SetAwdh Address to write data hold time cycle
func (r *RegisterSramcr2Type) SetAwdh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr2FieldAwdhMask)|(uint32(value)<<RegisterSramcr2FieldAwdhShift))
}

const (
	RegisterSramcr2FieldLcShift = 16
	RegisterSramcr2FieldLcMask  = 0xf0000
)

// GetLc Latency count
func (r *RegisterSramcr2Type) GetLc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr2FieldLcMask) >> RegisterSramcr2FieldLcShift)
}

// SetLc Latency count
func (r *RegisterSramcr2Type) SetLc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr2FieldLcMask)|(uint32(value)<<RegisterSramcr2FieldLcShift))
}

const (
	RegisterSramcr2FieldRdShift = 20
	RegisterSramcr2FieldRdMask  = 0xf00000
)

// GetRd Read cycle time
func (r *RegisterSramcr2Type) GetRd() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr2FieldRdMask) >> RegisterSramcr2FieldRdShift)
}

// SetRd Read cycle time
func (r *RegisterSramcr2Type) SetRd(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr2FieldRdMask)|(uint32(value)<<RegisterSramcr2FieldRdShift))
}

const (
	RegisterSramcr2FieldCeitvShift = 24
	RegisterSramcr2FieldCeitvMask  = 0xf000000
)

// GetCeitv CE# interval min time
func (r *RegisterSramcr2Type) GetCeitv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr2FieldCeitvMask) >> RegisterSramcr2FieldCeitvShift)
}

// SetCeitv CE# interval min time
func (r *RegisterSramcr2Type) SetCeitv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr2FieldCeitvMask)|(uint32(value)<<RegisterSramcr2FieldCeitvShift))
}

const (
	RegisterSramcr2FieldRdhShift = 28
	RegisterSramcr2FieldRdhMask  = 0xf0000000
)

// GetRdh Read cycle hold time
func (r *RegisterSramcr2Type) GetRdh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSramcr2FieldRdhMask) >> RegisterSramcr2FieldRdhShift)
}

// SetRdh Read cycle hold time
func (r *RegisterSramcr2Type) SetRdh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterSramcr2FieldRdhMask)|(uint32(value)<<RegisterSramcr2FieldRdhShift))
}

// RegisterSramcr3Type SRAM control register 3
type RegisterSramcr3Type uint32

func (r *RegisterSramcr3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSramcr3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSramcr3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSramcr3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSramcr3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterDbicr0Type DBI-B control register 0
type RegisterDbicr0Type uint32

func (r *RegisterDbicr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbicr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbicr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbicr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbicr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterDbicr0FieldPsEnumType bool

const (
	// RegisterDbicr0FieldPsEnumPs_0 8bit
	RegisterDbicr0FieldPsEnumPs_0 RegisterDbicr0FieldPsEnumType = false

	// RegisterDbicr0FieldPsEnumPs_1 16bit
	RegisterDbicr0FieldPsEnumPs_1 RegisterDbicr0FieldPsEnumType = true

	RegisterDbicr0FieldPsShift = 0
	RegisterDbicr0FieldPsMask  = 0x1
)

// GetPs Port Size
func (r *RegisterDbicr0Type) GetPs() RegisterDbicr0FieldPsEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDbicr0FieldPsMask) != 0
}

// SetPs Port Size
func (r *RegisterDbicr0Type) SetPs(value RegisterDbicr0FieldPsEnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDbicr0FieldPsMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDbicr0FieldPsMask)
	}
}

type RegisterDbicr0FieldBlEnumType uint8

const (
	// RegisterDbicr0FieldBlEnumBl_0 1
	RegisterDbicr0FieldBlEnumBl_0 RegisterDbicr0FieldBlEnumType = 0x0

	// RegisterDbicr0FieldBlEnumBl_1 2
	RegisterDbicr0FieldBlEnumBl_1 RegisterDbicr0FieldBlEnumType = 0x1

	// RegisterDbicr0FieldBlEnumBl_2 4
	RegisterDbicr0FieldBlEnumBl_2 RegisterDbicr0FieldBlEnumType = 0x2

	// RegisterDbicr0FieldBlEnumBl_3 8
	RegisterDbicr0FieldBlEnumBl_3 RegisterDbicr0FieldBlEnumType = 0x3

	// RegisterDbicr0FieldBlEnumBl_4 16
	RegisterDbicr0FieldBlEnumBl_4 RegisterDbicr0FieldBlEnumType = 0x4

	// RegisterDbicr0FieldBlEnumBl_5 32
	RegisterDbicr0FieldBlEnumBl_5 RegisterDbicr0FieldBlEnumType = 0x5

	// RegisterDbicr0FieldBlEnumBl_6 64
	RegisterDbicr0FieldBlEnumBl_6 RegisterDbicr0FieldBlEnumType = 0x6

	// RegisterDbicr0FieldBlEnumBl_7 64
	RegisterDbicr0FieldBlEnumBl_7 RegisterDbicr0FieldBlEnumType = 0x7

	RegisterDbicr0FieldBlShift = 4
	RegisterDbicr0FieldBlMask  = 0x70
)

// GetBl Burst Length
func (r *RegisterDbicr0Type) GetBl() RegisterDbicr0FieldBlEnumType {
	return RegisterDbicr0FieldBlEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDbicr0FieldBlMask) >> RegisterDbicr0FieldBlShift)
}

// SetBl Burst Length
func (r *RegisterDbicr0Type) SetBl(value RegisterDbicr0FieldBlEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbicr0FieldBlMask)|(uint32(value)<<RegisterDbicr0FieldBlShift))
}

type RegisterDbicr0FieldColEnumType uint8

const (
	// RegisterDbicr0FieldColEnumCol_0 12 Bits
	RegisterDbicr0FieldColEnumCol_0 RegisterDbicr0FieldColEnumType = 0x0

	// RegisterDbicr0FieldColEnumCol_1 11 Bits
	RegisterDbicr0FieldColEnumCol_1 RegisterDbicr0FieldColEnumType = 0x1

	// RegisterDbicr0FieldColEnumCol_2 10 Bits
	RegisterDbicr0FieldColEnumCol_2 RegisterDbicr0FieldColEnumType = 0x2

	// RegisterDbicr0FieldColEnumCol_3 9 Bits
	RegisterDbicr0FieldColEnumCol_3 RegisterDbicr0FieldColEnumType = 0x3

	// RegisterDbicr0FieldColEnumCol_4 8 Bits
	RegisterDbicr0FieldColEnumCol_4 RegisterDbicr0FieldColEnumType = 0x4

	// RegisterDbicr0FieldColEnumCol_5 7 Bits
	RegisterDbicr0FieldColEnumCol_5 RegisterDbicr0FieldColEnumType = 0x5

	// RegisterDbicr0FieldColEnumCol_6 6 Bits
	RegisterDbicr0FieldColEnumCol_6 RegisterDbicr0FieldColEnumType = 0x6

	// RegisterDbicr0FieldColEnumCol_7 5 Bits
	RegisterDbicr0FieldColEnumCol_7 RegisterDbicr0FieldColEnumType = 0x7

	// RegisterDbicr0FieldColEnumCol_8 4 Bits
	RegisterDbicr0FieldColEnumCol_8 RegisterDbicr0FieldColEnumType = 0x8

	// RegisterDbicr0FieldColEnumCol_9 3 Bits
	RegisterDbicr0FieldColEnumCol_9 RegisterDbicr0FieldColEnumType = 0x9

	// RegisterDbicr0FieldColEnumCol_10 2 Bits
	RegisterDbicr0FieldColEnumCol_10 RegisterDbicr0FieldColEnumType = 0xa

	// RegisterDbicr0FieldColEnumCol_11 12 Bits
	RegisterDbicr0FieldColEnumCol_11 RegisterDbicr0FieldColEnumType = 0xb

	// RegisterDbicr0FieldColEnumCol_12 12 Bits
	RegisterDbicr0FieldColEnumCol_12 RegisterDbicr0FieldColEnumType = 0xc

	// RegisterDbicr0FieldColEnumCol_13 12 Bits
	RegisterDbicr0FieldColEnumCol_13 RegisterDbicr0FieldColEnumType = 0xd

	// RegisterDbicr0FieldColEnumCol_14 12 Bits
	RegisterDbicr0FieldColEnumCol_14 RegisterDbicr0FieldColEnumType = 0xe

	// RegisterDbicr0FieldColEnumCol_15 12 Bits
	RegisterDbicr0FieldColEnumCol_15 RegisterDbicr0FieldColEnumType = 0xf

	RegisterDbicr0FieldColShift = 12
	RegisterDbicr0FieldColMask  = 0xf000
)

// GetCol Column Address bit width
func (r *RegisterDbicr0Type) GetCol() RegisterDbicr0FieldColEnumType {
	return RegisterDbicr0FieldColEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterDbicr0FieldColMask) >> RegisterDbicr0FieldColShift)
}

// SetCol Column Address bit width
func (r *RegisterDbicr0Type) SetCol(value RegisterDbicr0FieldColEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbicr0FieldColMask)|(uint32(value)<<RegisterDbicr0FieldColShift))
}

// RegisterDbicr1Type DBI-B control register 1
type RegisterDbicr1Type uint32

func (r *RegisterDbicr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDbicr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDbicr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDbicr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDbicr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDbicr1FieldCesShift = 0
	RegisterDbicr1FieldCesMask  = 0xf
)

// GetCes CSX Setup Time
func (r *RegisterDbicr1Type) GetCes() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbicr1FieldCesMask) >> RegisterDbicr1FieldCesShift)
}

// SetCes CSX Setup Time
func (r *RegisterDbicr1Type) SetCes(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbicr1FieldCesMask)|(uint32(value)<<RegisterDbicr1FieldCesShift))
}

const (
	RegisterDbicr1FieldCehShift = 4
	RegisterDbicr1FieldCehMask  = 0xf0
)

// GetCeh CSX Hold Time
func (r *RegisterDbicr1Type) GetCeh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbicr1FieldCehMask) >> RegisterDbicr1FieldCehShift)
}

// SetCeh CSX Hold Time
func (r *RegisterDbicr1Type) SetCeh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbicr1FieldCehMask)|(uint32(value)<<RegisterDbicr1FieldCehShift))
}

const (
	RegisterDbicr1FieldWelShift = 8
	RegisterDbicr1FieldWelMask  = 0xf00
)

// GetWel WRX Low Time
func (r *RegisterDbicr1Type) GetWel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbicr1FieldWelMask) >> RegisterDbicr1FieldWelShift)
}

// SetWel WRX Low Time
func (r *RegisterDbicr1Type) SetWel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbicr1FieldWelMask)|(uint32(value)<<RegisterDbicr1FieldWelShift))
}

const (
	RegisterDbicr1FieldWehShift = 12
	RegisterDbicr1FieldWehMask  = 0xf000
)

// GetWeh WRX High Time
func (r *RegisterDbicr1Type) GetWeh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbicr1FieldWehMask) >> RegisterDbicr1FieldWehShift)
}

// SetWeh WRX High Time
func (r *RegisterDbicr1Type) SetWeh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbicr1FieldWehMask)|(uint32(value)<<RegisterDbicr1FieldWehShift))
}

const (
	RegisterDbicr1FieldRelShift = 16
	RegisterDbicr1FieldRelMask  = 0x3f0000
)

// GetRel RDX Low Time
func (r *RegisterDbicr1Type) GetRel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbicr1FieldRelMask) >> RegisterDbicr1FieldRelShift)
}

// SetRel RDX Low Time
func (r *RegisterDbicr1Type) SetRel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbicr1FieldRelMask)|(uint32(value)<<RegisterDbicr1FieldRelShift))
}

const (
	RegisterDbicr1FieldRehShift = 22
	RegisterDbicr1FieldRehMask  = 0xfc00000
)

// GetReh RDX High Time
func (r *RegisterDbicr1Type) GetReh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbicr1FieldRehMask) >> RegisterDbicr1FieldRehShift)
}

// SetReh RDX High Time
func (r *RegisterDbicr1Type) SetReh(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbicr1FieldRehMask)|(uint32(value)<<RegisterDbicr1FieldRehShift))
}

const (
	RegisterDbicr1FieldCeitvShift = 28
	RegisterDbicr1FieldCeitvMask  = 0xf0000000
)

// GetCeitv CSX interval min time
func (r *RegisterDbicr1Type) GetCeitv() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDbicr1FieldCeitvMask) >> RegisterDbicr1FieldCeitvShift)
}

// SetCeitv CSX interval min time
func (r *RegisterDbicr1Type) SetCeitv(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDbicr1FieldCeitvMask)|(uint32(value)<<RegisterDbicr1FieldCeitvShift))
}

// RegisterIpcr0Type IP Command control register 0
type RegisterIpcr0Type uint32

func (r *RegisterIpcr0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIpcr0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIpcr0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIpcr0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIpcr0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIpcr0FieldSaShift = 0
	RegisterIpcr0FieldSaMask  = 0xffffffff
)

// GetSa Slave address
func (r *RegisterIpcr0Type) GetSa() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIpcr0FieldSaMask) >> RegisterIpcr0FieldSaShift)
}

// SetSa Slave address
func (r *RegisterIpcr0Type) SetSa(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIpcr0FieldSaMask)|(uint32(value)<<RegisterIpcr0FieldSaShift))
}

// RegisterIpcr1Type IP Command control register 1
type RegisterIpcr1Type uint32

func (r *RegisterIpcr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIpcr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIpcr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIpcr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIpcr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIpcr1FieldDatszEnumType uint8

const (
	// RegisterIpcr1FieldDatszEnumDatsz_0 4
	RegisterIpcr1FieldDatszEnumDatsz_0 RegisterIpcr1FieldDatszEnumType = 0x0

	// RegisterIpcr1FieldDatszEnumDatsz_1 1
	RegisterIpcr1FieldDatszEnumDatsz_1 RegisterIpcr1FieldDatszEnumType = 0x1

	// RegisterIpcr1FieldDatszEnumDatsz_2 2
	RegisterIpcr1FieldDatszEnumDatsz_2 RegisterIpcr1FieldDatszEnumType = 0x2

	// RegisterIpcr1FieldDatszEnumDatsz_3 3
	RegisterIpcr1FieldDatszEnumDatsz_3 RegisterIpcr1FieldDatszEnumType = 0x3

	// RegisterIpcr1FieldDatszEnumDatsz_4 4
	RegisterIpcr1FieldDatszEnumDatsz_4 RegisterIpcr1FieldDatszEnumType = 0x4

	// RegisterIpcr1FieldDatszEnumDatsz_5 4
	RegisterIpcr1FieldDatszEnumDatsz_5 RegisterIpcr1FieldDatszEnumType = 0x5

	// RegisterIpcr1FieldDatszEnumDatsz_6 4
	RegisterIpcr1FieldDatszEnumDatsz_6 RegisterIpcr1FieldDatszEnumType = 0x6

	// RegisterIpcr1FieldDatszEnumDatsz_7 4
	RegisterIpcr1FieldDatszEnumDatsz_7 RegisterIpcr1FieldDatszEnumType = 0x7

	RegisterIpcr1FieldDatszShift = 0
	RegisterIpcr1FieldDatszMask  = 0x7
)

// GetDatsz Data Size in Byte
func (r *RegisterIpcr1Type) GetDatsz() RegisterIpcr1FieldDatszEnumType {
	return RegisterIpcr1FieldDatszEnumType((volatile.LoadUint32((*uint32)(r)) & RegisterIpcr1FieldDatszMask) >> RegisterIpcr1FieldDatszShift)
}

// SetDatsz Data Size in Byte
func (r *RegisterIpcr1Type) SetDatsz(value RegisterIpcr1FieldDatszEnumType) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIpcr1FieldDatszMask)|(uint32(value)<<RegisterIpcr1FieldDatszShift))
}

const (
	RegisterIpcr1FieldNandextaddrShift = 8
	RegisterIpcr1FieldNandextaddrMask  = 0xff00
)

// GetNandextaddr NAND Extended Address
func (r *RegisterIpcr1Type) GetNandextaddr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterIpcr1FieldNandextaddrMask) >> RegisterIpcr1FieldNandextaddrShift)
}

// SetNandextaddr NAND Extended Address
func (r *RegisterIpcr1Type) SetNandextaddr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIpcr1FieldNandextaddrMask)|(uint32(value)<<RegisterIpcr1FieldNandextaddrShift))
}

// RegisterIpcr2Type IP Command control register 2
type RegisterIpcr2Type uint32

func (r *RegisterIpcr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIpcr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIpcr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIpcr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIpcr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterIpcr2FieldBm0EnumType bool

const (
	// RegisterIpcr2FieldBm0EnumBm0_0 Byte Unmasked
	RegisterIpcr2FieldBm0EnumBm0_0 RegisterIpcr2FieldBm0EnumType = false

	// RegisterIpcr2FieldBm0EnumBm0_1 Byte Masked
	RegisterIpcr2FieldBm0EnumBm0_1 RegisterIpcr2FieldBm0EnumType = true

	RegisterIpcr2FieldBm0Shift = 0
	RegisterIpcr2FieldBm0Mask  = 0x1
)

// GetBm0 Byte Mask for Byte 0 (IPTXD bit 7:0)
func (r *RegisterIpcr2Type) GetBm0() RegisterIpcr2FieldBm0EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIpcr2FieldBm0Mask) != 0
}

// SetBm0 Byte Mask for Byte 0 (IPTXD bit 7:0)
func (r *RegisterIpcr2Type) SetBm0(value RegisterIpcr2FieldBm0EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIpcr2FieldBm0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIpcr2FieldBm0Mask)
	}
}

type RegisterIpcr2FieldBm1EnumType bool

const (
	// RegisterIpcr2FieldBm1EnumBm1_0 Byte Unmasked
	RegisterIpcr2FieldBm1EnumBm1_0 RegisterIpcr2FieldBm1EnumType = false

	// RegisterIpcr2FieldBm1EnumBm1_1 Byte Masked
	RegisterIpcr2FieldBm1EnumBm1_1 RegisterIpcr2FieldBm1EnumType = true

	RegisterIpcr2FieldBm1Shift = 1
	RegisterIpcr2FieldBm1Mask  = 0x2
)

// GetBm1 Byte Mask for Byte 1 (IPTXD bit 15:8)
func (r *RegisterIpcr2Type) GetBm1() RegisterIpcr2FieldBm1EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIpcr2FieldBm1Mask) != 0
}

// SetBm1 Byte Mask for Byte 1 (IPTXD bit 15:8)
func (r *RegisterIpcr2Type) SetBm1(value RegisterIpcr2FieldBm1EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIpcr2FieldBm1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIpcr2FieldBm1Mask)
	}
}

type RegisterIpcr2FieldBm2EnumType bool

const (
	// RegisterIpcr2FieldBm2EnumBm2_0 Byte Unmasked
	RegisterIpcr2FieldBm2EnumBm2_0 RegisterIpcr2FieldBm2EnumType = false

	// RegisterIpcr2FieldBm2EnumBm2_1 Byte Masked
	RegisterIpcr2FieldBm2EnumBm2_1 RegisterIpcr2FieldBm2EnumType = true

	RegisterIpcr2FieldBm2Shift = 2
	RegisterIpcr2FieldBm2Mask  = 0x4
)

// GetBm2 Byte Mask for Byte 2 (IPTXD bit 23:16)
func (r *RegisterIpcr2Type) GetBm2() RegisterIpcr2FieldBm2EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIpcr2FieldBm2Mask) != 0
}

// SetBm2 Byte Mask for Byte 2 (IPTXD bit 23:16)
func (r *RegisterIpcr2Type) SetBm2(value RegisterIpcr2FieldBm2EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIpcr2FieldBm2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIpcr2FieldBm2Mask)
	}
}

type RegisterIpcr2FieldBm3EnumType bool

const (
	// RegisterIpcr2FieldBm3EnumBm3_0 Byte Unmasked
	RegisterIpcr2FieldBm3EnumBm3_0 RegisterIpcr2FieldBm3EnumType = false

	// RegisterIpcr2FieldBm3EnumBm3_1 Byte Masked
	RegisterIpcr2FieldBm3EnumBm3_1 RegisterIpcr2FieldBm3EnumType = true

	RegisterIpcr2FieldBm3Shift = 3
	RegisterIpcr2FieldBm3Mask  = 0x8
)

// GetBm3 Byte Mask for Byte 3 (IPTXD bit 31:24)
func (r *RegisterIpcr2Type) GetBm3() RegisterIpcr2FieldBm3EnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIpcr2FieldBm3Mask) != 0
}

// SetBm3 Byte Mask for Byte 3 (IPTXD bit 31:24)
func (r *RegisterIpcr2Type) SetBm3(value RegisterIpcr2FieldBm3EnumType) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIpcr2FieldBm3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIpcr2FieldBm3Mask)
	}
}

// RegisterIpcmdType IP Command register
type RegisterIpcmdType uint32

func (r *RegisterIpcmdType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIpcmdType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIpcmdType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIpcmdType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIpcmdType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIpcmdFieldCmdShift = 0
	RegisterIpcmdFieldCmdMask  = 0xffff
)

// GetCmd SDRAM Commands: 0x8: READ 0x9: WRITE 0xA: MODESET 0xB: ACTIVE 0xC: AUTO REFRESH 0xD: SELF REFRESH 0xE: PRECHARGE 0xF: PRECHARGE ALL Others: RSVD SELF REFRESH will be sent to all SDRAM devices because they shared same SEMC_CLK pin
func (r *RegisterIpcmdType) GetCmd() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterIpcmdFieldCmdMask) >> RegisterIpcmdFieldCmdShift)
}

// SetCmd SDRAM Commands: 0x8: READ 0x9: WRITE 0xA: MODESET 0xB: ACTIVE 0xC: AUTO REFRESH 0xD: SELF REFRESH 0xE: PRECHARGE 0xF: PRECHARGE ALL Others: RSVD SELF REFRESH will be sent to all SDRAM devices because they shared same SEMC_CLK pin
func (r *RegisterIpcmdType) SetCmd(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIpcmdFieldCmdMask)|(uint32(value)<<RegisterIpcmdFieldCmdShift))
}

const (
	RegisterIpcmdFieldKeyShift = 16
	RegisterIpcmdFieldKeyMask  = 0xffff0000
)

// SetKey This field should be written with 0xA55A when trigging an IP command for all device types
func (r *RegisterIpcmdType) SetKey(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIpcmdFieldKeyMask)|(uint32(value)<<RegisterIpcmdFieldKeyShift))
}

// RegisterIptxdatType TX DATA register (for IP Command)
type RegisterIptxdatType uint32

func (r *RegisterIptxdatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIptxdatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIptxdatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIptxdatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIptxdatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIptxdatFieldDatShift = 0
	RegisterIptxdatFieldDatMask  = 0xffffffff
)

// GetDat no description available
func (r *RegisterIptxdatType) GetDat() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIptxdatFieldDatMask) >> RegisterIptxdatFieldDatShift)
}

// SetDat no description available
func (r *RegisterIptxdatType) SetDat(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterIptxdatFieldDatMask)|(uint32(value)<<RegisterIptxdatFieldDatShift))
}

// RegisterIprxdatType RX DATA register (for IP Command)
type RegisterIprxdatType uint32

func (r *RegisterIprxdatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIprxdatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterIprxdatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterIprxdatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterIprxdatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIprxdatFieldDatShift = 0
	RegisterIprxdatFieldDatMask  = 0xffffffff
)

// GetDat no description available
func (r *RegisterIprxdatType) GetDat() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterIprxdatFieldDatMask) >> RegisterIprxdatFieldDatShift)
}

// RegisterSts0Type Status register 0
type RegisterSts0Type uint32

func (r *RegisterSts0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSts0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSts0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSts0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSts0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSts0FieldIdleShift = 0
	RegisterSts0FieldIdleMask  = 0x1
)

// GetIdle Indicating whether SEMC is in IDLE state.
func (r *RegisterSts0Type) GetIdle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSts0FieldIdleMask) != 0
}

type RegisterSts0FieldNardyEnumType bool

const (
	// RegisterSts0FieldNardyEnumNardy_0 NAND device is not ready
	RegisterSts0FieldNardyEnumNardy_0 RegisterSts0FieldNardyEnumType = false

	// RegisterSts0FieldNardyEnumNardy_1 NAND device is ready
	RegisterSts0FieldNardyEnumNardy_1 RegisterSts0FieldNardyEnumType = true

	RegisterSts0FieldNardyShift = 1
	RegisterSts0FieldNardyMask  = 0x2
)

// GetNardy Indicating NAND device Ready/WAIT# pin level.
func (r *RegisterSts0Type) GetNardy() RegisterSts0FieldNardyEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSts0FieldNardyMask) != 0
}

// RegisterSts1Type Status register 1
type RegisterSts1Type uint32

func (r *RegisterSts1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSts1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSts1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSts1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSts1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterSts2Type Status register 2
type RegisterSts2Type uint32

func (r *RegisterSts2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSts2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSts2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSts2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSts2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

type RegisterSts2FieldNdwrpendEnumType bool

const (
	// RegisterSts2FieldNdwrpendEnumNdwrpend_0 No pending
	RegisterSts2FieldNdwrpendEnumNdwrpend_0 RegisterSts2FieldNdwrpendEnumType = false

	// RegisterSts2FieldNdwrpendEnumNdwrpend_1 Pending
	RegisterSts2FieldNdwrpendEnumNdwrpend_1 RegisterSts2FieldNdwrpendEnumType = true

	RegisterSts2FieldNdwrpendShift = 3
	RegisterSts2FieldNdwrpendMask  = 0x8
)

// GetNdwrpend This field indicating whether there is pending AXI command (write) to NAND device.
func (r *RegisterSts2Type) GetNdwrpend() RegisterSts2FieldNdwrpendEnumType {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSts2FieldNdwrpendMask) != 0
}

// RegisterSts3Type Status register 3
type RegisterSts3Type uint32

func (r *RegisterSts3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSts3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSts3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSts3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSts3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterSts4Type Status register 4
type RegisterSts4Type uint32

func (r *RegisterSts4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSts4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSts4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSts4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSts4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterSts5Type Status register 5
type RegisterSts5Type uint32

func (r *RegisterSts5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSts5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSts5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSts5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSts5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterSts6Type Status register 6
type RegisterSts6Type uint32

func (r *RegisterSts6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSts6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSts6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSts6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSts6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterSts7Type Status register 7
type RegisterSts7Type uint32

func (r *RegisterSts7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSts7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSts7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSts7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSts7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterSts8Type Status register 8
type RegisterSts8Type uint32

func (r *RegisterSts8Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSts8Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSts8Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSts8Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSts8Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterSts9Type Status register 9
type RegisterSts9Type uint32

func (r *RegisterSts9Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSts9Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSts9Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSts9Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSts9Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterSts10Type Status register 10
type RegisterSts10Type uint32

func (r *RegisterSts10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSts10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSts10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSts10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSts10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterSts11Type Status register 11
type RegisterSts11Type uint32

func (r *RegisterSts11Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSts11Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSts11Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSts11Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSts11Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterSts12Type Status register 12
type RegisterSts12Type uint32

func (r *RegisterSts12Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSts12Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSts12Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSts12Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSts12Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSts12FieldNdaddrShift = 0
	RegisterSts12FieldNdaddrMask  = 0xffffffff
)

// GetNdaddr This field indicating the last write address (AXI command) to NAND device (without base address in SEMC_BR4).
func (r *RegisterSts12Type) GetNdaddr() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterSts12FieldNdaddrMask) >> RegisterSts12FieldNdaddrShift)
}

// RegisterSts13Type Status register 13
type RegisterSts13Type uint32

func (r *RegisterSts13Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSts13Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSts13Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSts13Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSts13Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSts13FieldSlvlockShift = 0
	RegisterSts13FieldSlvlockMask  = 0x1
)

// GetSlvlock Sample clock slave delay line locked.
func (r *RegisterSts13Type) GetSlvlock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSts13FieldSlvlockMask) != 0
}

const (
	RegisterSts13FieldReflockShift = 1
	RegisterSts13FieldReflockMask  = 0x2
)

// GetReflock Sample clock reference delay line locked.
func (r *RegisterSts13Type) GetReflock() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSts13FieldReflockMask) != 0
}

const (
	RegisterSts13FieldSlvselShift = 2
	RegisterSts13FieldSlvselMask  = 0xfc
)

// GetSlvsel Sample clock slave delay line delay cell number selection .
func (r *RegisterSts13Type) GetSlvsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSts13FieldSlvselMask) >> RegisterSts13FieldSlvselShift)
}

const (
	RegisterSts13FieldRefselShift = 8
	RegisterSts13FieldRefselMask  = 0x3f00
)

// GetRefsel Sample clock reference delay line delay cell number selection.
func (r *RegisterSts13Type) GetRefsel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterSts13FieldRefselMask) >> RegisterSts13FieldRefselShift)
}

// RegisterSts14Type Status register 14
type RegisterSts14Type uint32

func (r *RegisterSts14Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSts14Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSts14Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSts14Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSts14Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

// RegisterSts15Type Status register 15
type RegisterSts15Type uint32

func (r *RegisterSts15Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSts15Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSts15Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSts15Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSts15Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}
