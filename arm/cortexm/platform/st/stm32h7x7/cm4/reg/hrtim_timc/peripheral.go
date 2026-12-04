//go:build arm && cortexm && cortexm4 && armv7m && armv7em && thumb && (stm32h747ag_cm4 || stm32h747ig_cm4 || stm32h747bg_cm4 || stm32h747xg_cm4 || stm32h747zi_cm4 || stm32h747ai_cm4 || stm32h747ii_cm4 || stm32h747bi_cm4 || stm32h747xi_cm4 || stm32h757zi_cm4 || stm32h757ai_cm4 || stm32h757ii_cm4 || stm32h757bi_cm4 || stm32h757xi_cm4)

package hrtim_timc

import (
	"unsafe"
	"volatile"
)

var (
	HrtimTimc = (*_hrtimTimc)(unsafe.Pointer(uintptr(0x40017580)))
)

type _hrtimTimc struct {
	Timccr    RegisterTimccrType
	Timcisr   RegisterTimcisrType
	Timcicr   RegisterTimcicrType
	Timcdier5 RegisterTimcdier5Type
	Cntcr     RegisterCntcrType
	Percr     RegisterPercrType
	Repcr     RegisterRepcrType
	Cmp1cr    RegisterCmp1crType
	Cmp1ccr   RegisterCmp1ccrType
	Cmp2cr    RegisterCmp2crType
	Cmp3cr    RegisterCmp3crType
	Cmp4cr    RegisterCmp4crType
	Cpt1cr    RegisterCpt1crType
	Cpt2cr    RegisterCpt2crType
	Dtcr      RegisterDtcrType
	Setc1r    RegisterSetc1rType
	Rstc1r    RegisterRstc1rType
	Setc2r    RegisterSetc2rType
	Rstc2r    RegisterRstc2rType
	Eefcr1    RegisterEefcr1Type
	Eefcr2    RegisterEefcr2Type
	Rstcr     RegisterRstcrType
	Chpcr     RegisterChpcrType
	Cpt1ccr   RegisterCpt1ccrType
	Cpt2ccr   RegisterCpt2ccrType
	Outcr     RegisterOutcrType
	Fltcr     RegisterFltcrType
}

// RegisterTimccrType Timerx Control Register
type RegisterTimccrType uint32

func (r *RegisterTimccrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimccrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimccrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimccrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimccrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimccrFieldCkpscxShift = 0
	RegisterTimccrFieldCkpscxMask  = 0x7
)

// GetCkpscx HRTIM Timer x Clock prescaler
func (r *RegisterTimccrType) GetCkpscx() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldCkpscxMask) >> RegisterTimccrFieldCkpscxShift)
}

// SetCkpscx HRTIM Timer x Clock prescaler
func (r *RegisterTimccrType) SetCkpscx(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldCkpscxMask)|(uint32(value)<<RegisterTimccrFieldCkpscxShift))
}

const (
	RegisterTimccrFieldContShift = 3
	RegisterTimccrFieldContMask  = 0x8
)

// GetCont Continuous mode
func (r *RegisterTimccrType) GetCont() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldContMask) != 0
}

// SetCont Continuous mode
func (r *RegisterTimccrType) SetCont(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimccrFieldContMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldContMask)
	}
}

const (
	RegisterTimccrFieldRetrigShift = 4
	RegisterTimccrFieldRetrigMask  = 0x10
)

// GetRetrig Re-triggerable mode
func (r *RegisterTimccrType) GetRetrig() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldRetrigMask) != 0
}

// SetRetrig Re-triggerable mode
func (r *RegisterTimccrType) SetRetrig(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimccrFieldRetrigMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldRetrigMask)
	}
}

const (
	RegisterTimccrFieldHalfShift = 5
	RegisterTimccrFieldHalfMask  = 0x20
)

// GetHalf Half mode enable
func (r *RegisterTimccrType) GetHalf() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldHalfMask) != 0
}

// SetHalf Half mode enable
func (r *RegisterTimccrType) SetHalf(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimccrFieldHalfMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldHalfMask)
	}
}

const (
	RegisterTimccrFieldPshpllShift = 6
	RegisterTimccrFieldPshpllMask  = 0x40
)

// GetPshpll Push-Pull mode enable
func (r *RegisterTimccrType) GetPshpll() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldPshpllMask) != 0
}

// SetPshpll Push-Pull mode enable
func (r *RegisterTimccrType) SetPshpll(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimccrFieldPshpllMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldPshpllMask)
	}
}

const (
	RegisterTimccrFieldSyncrstxShift = 10
	RegisterTimccrFieldSyncrstxMask  = 0x400
)

// GetSyncrstx Synchronization Resets Timer x
func (r *RegisterTimccrType) GetSyncrstx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldSyncrstxMask) != 0
}

// SetSyncrstx Synchronization Resets Timer x
func (r *RegisterTimccrType) SetSyncrstx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimccrFieldSyncrstxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldSyncrstxMask)
	}
}

const (
	RegisterTimccrFieldSyncstrtxShift = 11
	RegisterTimccrFieldSyncstrtxMask  = 0x800
)

// GetSyncstrtx Synchronization Starts Timer x
func (r *RegisterTimccrType) GetSyncstrtx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldSyncstrtxMask) != 0
}

// SetSyncstrtx Synchronization Starts Timer x
func (r *RegisterTimccrType) SetSyncstrtx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimccrFieldSyncstrtxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldSyncstrtxMask)
	}
}

const (
	RegisterTimccrFieldDelcmp2Shift = 12
	RegisterTimccrFieldDelcmp2Mask  = 0x3000
)

// GetDelcmp2 Delayed CMP2 mode
func (r *RegisterTimccrType) GetDelcmp2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldDelcmp2Mask) >> RegisterTimccrFieldDelcmp2Shift)
}

// SetDelcmp2 Delayed CMP2 mode
func (r *RegisterTimccrType) SetDelcmp2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldDelcmp2Mask)|(uint32(value)<<RegisterTimccrFieldDelcmp2Shift))
}

const (
	RegisterTimccrFieldDelcmp4Shift = 14
	RegisterTimccrFieldDelcmp4Mask  = 0xc000
)

// GetDelcmp4 Delayed CMP4 mode
func (r *RegisterTimccrType) GetDelcmp4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldDelcmp4Mask) >> RegisterTimccrFieldDelcmp4Shift)
}

// SetDelcmp4 Delayed CMP4 mode
func (r *RegisterTimccrType) SetDelcmp4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldDelcmp4Mask)|(uint32(value)<<RegisterTimccrFieldDelcmp4Shift))
}

const (
	RegisterTimccrFieldTxrepuShift = 17
	RegisterTimccrFieldTxrepuMask  = 0x20000
)

// GetTxrepu Timer x Repetition update
func (r *RegisterTimccrType) GetTxrepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldTxrepuMask) != 0
}

// SetTxrepu Timer x Repetition update
func (r *RegisterTimccrType) SetTxrepu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimccrFieldTxrepuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldTxrepuMask)
	}
}

const (
	RegisterTimccrFieldTxrstuShift = 18
	RegisterTimccrFieldTxrstuMask  = 0x40000
)

// GetTxrstu Timerx reset update
func (r *RegisterTimccrType) GetTxrstu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldTxrstuMask) != 0
}

// SetTxrstu Timerx reset update
func (r *RegisterTimccrType) SetTxrstu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimccrFieldTxrstuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldTxrstuMask)
	}
}

const (
	RegisterTimccrFieldTbuShift = 20
	RegisterTimccrFieldTbuMask  = 0x100000
)

// GetTbu TBU
func (r *RegisterTimccrType) GetTbu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldTbuMask) != 0
}

// SetTbu TBU
func (r *RegisterTimccrType) SetTbu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimccrFieldTbuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldTbuMask)
	}
}

const (
	RegisterTimccrFieldTcuShift = 21
	RegisterTimccrFieldTcuMask  = 0x200000
)

// GetTcu TCU
func (r *RegisterTimccrType) GetTcu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldTcuMask) != 0
}

// SetTcu TCU
func (r *RegisterTimccrType) SetTcu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimccrFieldTcuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldTcuMask)
	}
}

const (
	RegisterTimccrFieldTduShift = 22
	RegisterTimccrFieldTduMask  = 0x400000
)

// GetTdu TDU
func (r *RegisterTimccrType) GetTdu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldTduMask) != 0
}

// SetTdu TDU
func (r *RegisterTimccrType) SetTdu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimccrFieldTduMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldTduMask)
	}
}

const (
	RegisterTimccrFieldTeuShift = 23
	RegisterTimccrFieldTeuMask  = 0x800000
)

// GetTeu TEU
func (r *RegisterTimccrType) GetTeu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldTeuMask) != 0
}

// SetTeu TEU
func (r *RegisterTimccrType) SetTeu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimccrFieldTeuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldTeuMask)
	}
}

const (
	RegisterTimccrFieldMstuShift = 24
	RegisterTimccrFieldMstuMask  = 0x1000000
)

// GetMstu Master Timer update
func (r *RegisterTimccrType) GetMstu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldMstuMask) != 0
}

// SetMstu Master Timer update
func (r *RegisterTimccrType) SetMstu(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimccrFieldMstuMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldMstuMask)
	}
}

const (
	RegisterTimccrFieldDacsyncShift = 25
	RegisterTimccrFieldDacsyncMask  = 0x6000000
)

// GetDacsync AC Synchronization
func (r *RegisterTimccrType) GetDacsync() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldDacsyncMask) >> RegisterTimccrFieldDacsyncShift)
}

// SetDacsync AC Synchronization
func (r *RegisterTimccrType) SetDacsync(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldDacsyncMask)|(uint32(value)<<RegisterTimccrFieldDacsyncShift))
}

const (
	RegisterTimccrFieldPreenShift = 27
	RegisterTimccrFieldPreenMask  = 0x8000000
)

// GetPreen Preload enable
func (r *RegisterTimccrType) GetPreen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldPreenMask) != 0
}

// SetPreen Preload enable
func (r *RegisterTimccrType) SetPreen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimccrFieldPreenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldPreenMask)
	}
}

const (
	RegisterTimccrFieldUpdgatShift = 28
	RegisterTimccrFieldUpdgatMask  = 0xf0000000
)

// GetUpdgat Update Gating
func (r *RegisterTimccrType) GetUpdgat() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimccrFieldUpdgatMask) >> RegisterTimccrFieldUpdgatShift)
}

// SetUpdgat Update Gating
func (r *RegisterTimccrType) SetUpdgat(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimccrFieldUpdgatMask)|(uint32(value)<<RegisterTimccrFieldUpdgatShift))
}

// RegisterTimcisrType Timerx Interrupt Status Register
type RegisterTimcisrType uint32

func (r *RegisterTimcisrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimcisrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimcisrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimcisrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimcisrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimcisrFieldCmp1Shift = 0
	RegisterTimcisrFieldCmp1Mask  = 0x1
)

// GetCmp1 Compare 1 Interrupt Flag
func (r *RegisterTimcisrType) GetCmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldCmp1Mask) != 0
}

// SetCmp1 Compare 1 Interrupt Flag
func (r *RegisterTimcisrType) SetCmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldCmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldCmp1Mask)
	}
}

const (
	RegisterTimcisrFieldCmp2Shift = 1
	RegisterTimcisrFieldCmp2Mask  = 0x2
)

// GetCmp2 Compare 2 Interrupt Flag
func (r *RegisterTimcisrType) GetCmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldCmp2Mask) != 0
}

// SetCmp2 Compare 2 Interrupt Flag
func (r *RegisterTimcisrType) SetCmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldCmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldCmp2Mask)
	}
}

const (
	RegisterTimcisrFieldCmp3Shift = 2
	RegisterTimcisrFieldCmp3Mask  = 0x4
)

// GetCmp3 Compare 3 Interrupt Flag
func (r *RegisterTimcisrType) GetCmp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldCmp3Mask) != 0
}

// SetCmp3 Compare 3 Interrupt Flag
func (r *RegisterTimcisrType) SetCmp3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldCmp3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldCmp3Mask)
	}
}

const (
	RegisterTimcisrFieldCmp4Shift = 3
	RegisterTimcisrFieldCmp4Mask  = 0x8
)

// GetCmp4 Compare 4 Interrupt Flag
func (r *RegisterTimcisrType) GetCmp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldCmp4Mask) != 0
}

// SetCmp4 Compare 4 Interrupt Flag
func (r *RegisterTimcisrType) SetCmp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldCmp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldCmp4Mask)
	}
}

const (
	RegisterTimcisrFieldRepShift = 4
	RegisterTimcisrFieldRepMask  = 0x10
)

// GetRep Repetition Interrupt Flag
func (r *RegisterTimcisrType) GetRep() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldRepMask) != 0
}

// SetRep Repetition Interrupt Flag
func (r *RegisterTimcisrType) SetRep(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldRepMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldRepMask)
	}
}

const (
	RegisterTimcisrFieldUpdShift = 6
	RegisterTimcisrFieldUpdMask  = 0x40
)

// GetUpd Update Interrupt Flag
func (r *RegisterTimcisrType) GetUpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldUpdMask) != 0
}

// SetUpd Update Interrupt Flag
func (r *RegisterTimcisrType) SetUpd(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldUpdMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldUpdMask)
	}
}

const (
	RegisterTimcisrFieldCpt1Shift = 7
	RegisterTimcisrFieldCpt1Mask  = 0x80
)

// GetCpt1 Capture1 Interrupt Flag
func (r *RegisterTimcisrType) GetCpt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldCpt1Mask) != 0
}

// SetCpt1 Capture1 Interrupt Flag
func (r *RegisterTimcisrType) SetCpt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldCpt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldCpt1Mask)
	}
}

const (
	RegisterTimcisrFieldCpt2Shift = 8
	RegisterTimcisrFieldCpt2Mask  = 0x100
)

// GetCpt2 Capture2 Interrupt Flag
func (r *RegisterTimcisrType) GetCpt2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldCpt2Mask) != 0
}

// SetCpt2 Capture2 Interrupt Flag
func (r *RegisterTimcisrType) SetCpt2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldCpt2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldCpt2Mask)
	}
}

const (
	RegisterTimcisrFieldSetx1Shift = 9
	RegisterTimcisrFieldSetx1Mask  = 0x200
)

// GetSetx1 Output 1 Set Interrupt Flag
func (r *RegisterTimcisrType) GetSetx1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldSetx1Mask) != 0
}

// SetSetx1 Output 1 Set Interrupt Flag
func (r *RegisterTimcisrType) SetSetx1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldSetx1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldSetx1Mask)
	}
}

const (
	RegisterTimcisrFieldRstx1Shift = 10
	RegisterTimcisrFieldRstx1Mask  = 0x400
)

// GetRstx1 Output 1 Reset Interrupt Flag
func (r *RegisterTimcisrType) GetRstx1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldRstx1Mask) != 0
}

// SetRstx1 Output 1 Reset Interrupt Flag
func (r *RegisterTimcisrType) SetRstx1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldRstx1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldRstx1Mask)
	}
}

const (
	RegisterTimcisrFieldSetx2Shift = 11
	RegisterTimcisrFieldSetx2Mask  = 0x800
)

// GetSetx2 Output 2 Set Interrupt Flag
func (r *RegisterTimcisrType) GetSetx2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldSetx2Mask) != 0
}

// SetSetx2 Output 2 Set Interrupt Flag
func (r *RegisterTimcisrType) SetSetx2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldSetx2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldSetx2Mask)
	}
}

const (
	RegisterTimcisrFieldRstx2Shift = 12
	RegisterTimcisrFieldRstx2Mask  = 0x1000
)

// GetRstx2 Output 2 Reset Interrupt Flag
func (r *RegisterTimcisrType) GetRstx2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldRstx2Mask) != 0
}

// SetRstx2 Output 2 Reset Interrupt Flag
func (r *RegisterTimcisrType) SetRstx2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldRstx2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldRstx2Mask)
	}
}

const (
	RegisterTimcisrFieldRstShift = 13
	RegisterTimcisrFieldRstMask  = 0x2000
)

// GetRst Reset Interrupt Flag
func (r *RegisterTimcisrType) GetRst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldRstMask) != 0
}

// SetRst Reset Interrupt Flag
func (r *RegisterTimcisrType) SetRst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldRstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldRstMask)
	}
}

const (
	RegisterTimcisrFieldDlyprtShift = 14
	RegisterTimcisrFieldDlyprtMask  = 0x4000
)

// GetDlyprt Delayed Protection Flag
func (r *RegisterTimcisrType) GetDlyprt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldDlyprtMask) != 0
}

// SetDlyprt Delayed Protection Flag
func (r *RegisterTimcisrType) SetDlyprt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldDlyprtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldDlyprtMask)
	}
}

const (
	RegisterTimcisrFieldCppstatShift = 16
	RegisterTimcisrFieldCppstatMask  = 0x10000
)

// GetCppstat Current Push Pull Status
func (r *RegisterTimcisrType) GetCppstat() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldCppstatMask) != 0
}

// SetCppstat Current Push Pull Status
func (r *RegisterTimcisrType) SetCppstat(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldCppstatMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldCppstatMask)
	}
}

const (
	RegisterTimcisrFieldIppstatShift = 17
	RegisterTimcisrFieldIppstatMask  = 0x20000
)

// GetIppstat Idle Push Pull Status
func (r *RegisterTimcisrType) GetIppstat() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldIppstatMask) != 0
}

// SetIppstat Idle Push Pull Status
func (r *RegisterTimcisrType) SetIppstat(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldIppstatMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldIppstatMask)
	}
}

const (
	RegisterTimcisrFieldO1statShift = 18
	RegisterTimcisrFieldO1statMask  = 0x40000
)

// GetO1stat Output 1 State
func (r *RegisterTimcisrType) GetO1stat() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldO1statMask) != 0
}

// SetO1stat Output 1 State
func (r *RegisterTimcisrType) SetO1stat(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldO1statMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldO1statMask)
	}
}

const (
	RegisterTimcisrFieldO2statShift = 19
	RegisterTimcisrFieldO2statMask  = 0x80000
)

// GetO2stat Output 2 State
func (r *RegisterTimcisrType) GetO2stat() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcisrFieldO2statMask) != 0
}

// SetO2stat Output 2 State
func (r *RegisterTimcisrType) SetO2stat(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcisrFieldO2statMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcisrFieldO2statMask)
	}
}

// RegisterTimcicrType Timerx Interrupt Clear Register
type RegisterTimcicrType uint32

func (r *RegisterTimcicrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimcicrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimcicrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimcicrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimcicrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimcicrFieldCmp1cShift = 0
	RegisterTimcicrFieldCmp1cMask  = 0x1
)

// GetCmp1c Compare 1 Interrupt flag Clear
func (r *RegisterTimcicrType) GetCmp1c() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcicrFieldCmp1cMask) != 0
}

// SetCmp1c Compare 1 Interrupt flag Clear
func (r *RegisterTimcicrType) SetCmp1c(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcicrFieldCmp1cMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcicrFieldCmp1cMask)
	}
}

const (
	RegisterTimcicrFieldCmp2cShift = 1
	RegisterTimcicrFieldCmp2cMask  = 0x2
)

// GetCmp2c Compare 2 Interrupt flag Clear
func (r *RegisterTimcicrType) GetCmp2c() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcicrFieldCmp2cMask) != 0
}

// SetCmp2c Compare 2 Interrupt flag Clear
func (r *RegisterTimcicrType) SetCmp2c(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcicrFieldCmp2cMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcicrFieldCmp2cMask)
	}
}

const (
	RegisterTimcicrFieldCmp3cShift = 2
	RegisterTimcicrFieldCmp3cMask  = 0x4
)

// GetCmp3c Compare 3 Interrupt flag Clear
func (r *RegisterTimcicrType) GetCmp3c() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcicrFieldCmp3cMask) != 0
}

// SetCmp3c Compare 3 Interrupt flag Clear
func (r *RegisterTimcicrType) SetCmp3c(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcicrFieldCmp3cMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcicrFieldCmp3cMask)
	}
}

const (
	RegisterTimcicrFieldCmp4cShift = 3
	RegisterTimcicrFieldCmp4cMask  = 0x8
)

// GetCmp4c Compare 4 Interrupt flag Clear
func (r *RegisterTimcicrType) GetCmp4c() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcicrFieldCmp4cMask) != 0
}

// SetCmp4c Compare 4 Interrupt flag Clear
func (r *RegisterTimcicrType) SetCmp4c(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcicrFieldCmp4cMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcicrFieldCmp4cMask)
	}
}

const (
	RegisterTimcicrFieldRepcShift = 4
	RegisterTimcicrFieldRepcMask  = 0x10
)

// GetRepc Repetition Interrupt flag Clear
func (r *RegisterTimcicrType) GetRepc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcicrFieldRepcMask) != 0
}

// SetRepc Repetition Interrupt flag Clear
func (r *RegisterTimcicrType) SetRepc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcicrFieldRepcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcicrFieldRepcMask)
	}
}

const (
	RegisterTimcicrFieldUpdcShift = 6
	RegisterTimcicrFieldUpdcMask  = 0x40
)

// GetUpdc Update Interrupt flag Clear
func (r *RegisterTimcicrType) GetUpdc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcicrFieldUpdcMask) != 0
}

// SetUpdc Update Interrupt flag Clear
func (r *RegisterTimcicrType) SetUpdc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcicrFieldUpdcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcicrFieldUpdcMask)
	}
}

const (
	RegisterTimcicrFieldCpt1cShift = 7
	RegisterTimcicrFieldCpt1cMask  = 0x80
)

// GetCpt1c Capture1 Interrupt flag Clear
func (r *RegisterTimcicrType) GetCpt1c() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcicrFieldCpt1cMask) != 0
}

// SetCpt1c Capture1 Interrupt flag Clear
func (r *RegisterTimcicrType) SetCpt1c(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcicrFieldCpt1cMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcicrFieldCpt1cMask)
	}
}

const (
	RegisterTimcicrFieldCpt2cShift = 8
	RegisterTimcicrFieldCpt2cMask  = 0x100
)

// GetCpt2c Capture2 Interrupt flag Clear
func (r *RegisterTimcicrType) GetCpt2c() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcicrFieldCpt2cMask) != 0
}

// SetCpt2c Capture2 Interrupt flag Clear
func (r *RegisterTimcicrType) SetCpt2c(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcicrFieldCpt2cMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcicrFieldCpt2cMask)
	}
}

const (
	RegisterTimcicrFieldSet1xcShift = 9
	RegisterTimcicrFieldSet1xcMask  = 0x200
)

// GetSet1xc Output 1 Set flag Clear
func (r *RegisterTimcicrType) GetSet1xc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcicrFieldSet1xcMask) != 0
}

// SetSet1xc Output 1 Set flag Clear
func (r *RegisterTimcicrType) SetSet1xc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcicrFieldSet1xcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcicrFieldSet1xcMask)
	}
}

const (
	RegisterTimcicrFieldRstx1cShift = 10
	RegisterTimcicrFieldRstx1cMask  = 0x400
)

// GetRstx1c Output 1 Reset flag Clear
func (r *RegisterTimcicrType) GetRstx1c() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcicrFieldRstx1cMask) != 0
}

// SetRstx1c Output 1 Reset flag Clear
func (r *RegisterTimcicrType) SetRstx1c(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcicrFieldRstx1cMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcicrFieldRstx1cMask)
	}
}

const (
	RegisterTimcicrFieldSet2xcShift = 11
	RegisterTimcicrFieldSet2xcMask  = 0x800
)

// GetSet2xc Output 2 Set flag Clear
func (r *RegisterTimcicrType) GetSet2xc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcicrFieldSet2xcMask) != 0
}

// SetSet2xc Output 2 Set flag Clear
func (r *RegisterTimcicrType) SetSet2xc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcicrFieldSet2xcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcicrFieldSet2xcMask)
	}
}

const (
	RegisterTimcicrFieldRstx2cShift = 12
	RegisterTimcicrFieldRstx2cMask  = 0x1000
)

// GetRstx2c Output 2 Reset flag Clear
func (r *RegisterTimcicrType) GetRstx2c() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcicrFieldRstx2cMask) != 0
}

// SetRstx2c Output 2 Reset flag Clear
func (r *RegisterTimcicrType) SetRstx2c(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcicrFieldRstx2cMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcicrFieldRstx2cMask)
	}
}

const (
	RegisterTimcicrFieldRstcShift = 13
	RegisterTimcicrFieldRstcMask  = 0x2000
)

// GetRstc Reset Interrupt flag Clear
func (r *RegisterTimcicrType) GetRstc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcicrFieldRstcMask) != 0
}

// SetRstc Reset Interrupt flag Clear
func (r *RegisterTimcicrType) SetRstc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcicrFieldRstcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcicrFieldRstcMask)
	}
}

const (
	RegisterTimcicrFieldDlyprtcShift = 14
	RegisterTimcicrFieldDlyprtcMask  = 0x4000
)

// GetDlyprtc Delayed Protection Flag Clear
func (r *RegisterTimcicrType) GetDlyprtc() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcicrFieldDlyprtcMask) != 0
}

// SetDlyprtc Delayed Protection Flag Clear
func (r *RegisterTimcicrType) SetDlyprtc(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcicrFieldDlyprtcMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcicrFieldDlyprtcMask)
	}
}

// RegisterTimcdier5Type TIMxDIER5
type RegisterTimcdier5Type uint32

func (r *RegisterTimcdier5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimcdier5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimcdier5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimcdier5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimcdier5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimcdier5FieldCmp1ieShift = 0
	RegisterTimcdier5FieldCmp1ieMask  = 0x1
)

// GetCmp1ie CMP1IE
func (r *RegisterTimcdier5Type) GetCmp1ie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldCmp1ieMask) != 0
}

// SetCmp1ie CMP1IE
func (r *RegisterTimcdier5Type) SetCmp1ie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldCmp1ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldCmp1ieMask)
	}
}

const (
	RegisterTimcdier5FieldCmp2ieShift = 1
	RegisterTimcdier5FieldCmp2ieMask  = 0x2
)

// GetCmp2ie CMP2IE
func (r *RegisterTimcdier5Type) GetCmp2ie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldCmp2ieMask) != 0
}

// SetCmp2ie CMP2IE
func (r *RegisterTimcdier5Type) SetCmp2ie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldCmp2ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldCmp2ieMask)
	}
}

const (
	RegisterTimcdier5FieldCmp3ieShift = 2
	RegisterTimcdier5FieldCmp3ieMask  = 0x4
)

// GetCmp3ie CMP3IE
func (r *RegisterTimcdier5Type) GetCmp3ie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldCmp3ieMask) != 0
}

// SetCmp3ie CMP3IE
func (r *RegisterTimcdier5Type) SetCmp3ie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldCmp3ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldCmp3ieMask)
	}
}

const (
	RegisterTimcdier5FieldCmp4ieShift = 3
	RegisterTimcdier5FieldCmp4ieMask  = 0x8
)

// GetCmp4ie CMP4IE
func (r *RegisterTimcdier5Type) GetCmp4ie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldCmp4ieMask) != 0
}

// SetCmp4ie CMP4IE
func (r *RegisterTimcdier5Type) SetCmp4ie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldCmp4ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldCmp4ieMask)
	}
}

const (
	RegisterTimcdier5FieldRepieShift = 4
	RegisterTimcdier5FieldRepieMask  = 0x10
)

// GetRepie REPIE
func (r *RegisterTimcdier5Type) GetRepie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldRepieMask) != 0
}

// SetRepie REPIE
func (r *RegisterTimcdier5Type) SetRepie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldRepieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldRepieMask)
	}
}

const (
	RegisterTimcdier5FieldUpdieShift = 6
	RegisterTimcdier5FieldUpdieMask  = 0x40
)

// GetUpdie UPDIE
func (r *RegisterTimcdier5Type) GetUpdie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldUpdieMask) != 0
}

// SetUpdie UPDIE
func (r *RegisterTimcdier5Type) SetUpdie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldUpdieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldUpdieMask)
	}
}

const (
	RegisterTimcdier5FieldCpt1ieShift = 7
	RegisterTimcdier5FieldCpt1ieMask  = 0x80
)

// GetCpt1ie CPT1IE
func (r *RegisterTimcdier5Type) GetCpt1ie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldCpt1ieMask) != 0
}

// SetCpt1ie CPT1IE
func (r *RegisterTimcdier5Type) SetCpt1ie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldCpt1ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldCpt1ieMask)
	}
}

const (
	RegisterTimcdier5FieldCpt2ieShift = 8
	RegisterTimcdier5FieldCpt2ieMask  = 0x100
)

// GetCpt2ie CPT2IE
func (r *RegisterTimcdier5Type) GetCpt2ie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldCpt2ieMask) != 0
}

// SetCpt2ie CPT2IE
func (r *RegisterTimcdier5Type) SetCpt2ie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldCpt2ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldCpt2ieMask)
	}
}

const (
	RegisterTimcdier5FieldSet1xieShift = 9
	RegisterTimcdier5FieldSet1xieMask  = 0x200
)

// GetSet1xie SET1xIE
func (r *RegisterTimcdier5Type) GetSet1xie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldSet1xieMask) != 0
}

// SetSet1xie SET1xIE
func (r *RegisterTimcdier5Type) SetSet1xie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldSet1xieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldSet1xieMask)
	}
}

const (
	RegisterTimcdier5FieldRstx1ieShift = 10
	RegisterTimcdier5FieldRstx1ieMask  = 0x400
)

// GetRstx1ie RSTx1IE
func (r *RegisterTimcdier5Type) GetRstx1ie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldRstx1ieMask) != 0
}

// SetRstx1ie RSTx1IE
func (r *RegisterTimcdier5Type) SetRstx1ie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldRstx1ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldRstx1ieMask)
	}
}

const (
	RegisterTimcdier5FieldSetx2ieShift = 11
	RegisterTimcdier5FieldSetx2ieMask  = 0x800
)

// GetSetx2ie SETx2IE
func (r *RegisterTimcdier5Type) GetSetx2ie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldSetx2ieMask) != 0
}

// SetSetx2ie SETx2IE
func (r *RegisterTimcdier5Type) SetSetx2ie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldSetx2ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldSetx2ieMask)
	}
}

const (
	RegisterTimcdier5FieldRstx2ieShift = 12
	RegisterTimcdier5FieldRstx2ieMask  = 0x1000
)

// GetRstx2ie RSTx2IE
func (r *RegisterTimcdier5Type) GetRstx2ie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldRstx2ieMask) != 0
}

// SetRstx2ie RSTx2IE
func (r *RegisterTimcdier5Type) SetRstx2ie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldRstx2ieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldRstx2ieMask)
	}
}

const (
	RegisterTimcdier5FieldRstieShift = 13
	RegisterTimcdier5FieldRstieMask  = 0x2000
)

// GetRstie RSTIE
func (r *RegisterTimcdier5Type) GetRstie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldRstieMask) != 0
}

// SetRstie RSTIE
func (r *RegisterTimcdier5Type) SetRstie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldRstieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldRstieMask)
	}
}

const (
	RegisterTimcdier5FieldDlyprtieShift = 14
	RegisterTimcdier5FieldDlyprtieMask  = 0x4000
)

// GetDlyprtie DLYPRTIE
func (r *RegisterTimcdier5Type) GetDlyprtie() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldDlyprtieMask) != 0
}

// SetDlyprtie DLYPRTIE
func (r *RegisterTimcdier5Type) SetDlyprtie(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldDlyprtieMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldDlyprtieMask)
	}
}

const (
	RegisterTimcdier5FieldCmp1deShift = 16
	RegisterTimcdier5FieldCmp1deMask  = 0x10000
)

// GetCmp1de CMP1DE
func (r *RegisterTimcdier5Type) GetCmp1de() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldCmp1deMask) != 0
}

// SetCmp1de CMP1DE
func (r *RegisterTimcdier5Type) SetCmp1de(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldCmp1deMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldCmp1deMask)
	}
}

const (
	RegisterTimcdier5FieldCmp2deShift = 17
	RegisterTimcdier5FieldCmp2deMask  = 0x20000
)

// GetCmp2de CMP2DE
func (r *RegisterTimcdier5Type) GetCmp2de() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldCmp2deMask) != 0
}

// SetCmp2de CMP2DE
func (r *RegisterTimcdier5Type) SetCmp2de(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldCmp2deMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldCmp2deMask)
	}
}

const (
	RegisterTimcdier5FieldCmp3deShift = 18
	RegisterTimcdier5FieldCmp3deMask  = 0x40000
)

// GetCmp3de CMP3DE
func (r *RegisterTimcdier5Type) GetCmp3de() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldCmp3deMask) != 0
}

// SetCmp3de CMP3DE
func (r *RegisterTimcdier5Type) SetCmp3de(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldCmp3deMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldCmp3deMask)
	}
}

const (
	RegisterTimcdier5FieldCmp4deShift = 19
	RegisterTimcdier5FieldCmp4deMask  = 0x80000
)

// GetCmp4de CMP4DE
func (r *RegisterTimcdier5Type) GetCmp4de() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldCmp4deMask) != 0
}

// SetCmp4de CMP4DE
func (r *RegisterTimcdier5Type) SetCmp4de(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldCmp4deMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldCmp4deMask)
	}
}

const (
	RegisterTimcdier5FieldRepdeShift = 20
	RegisterTimcdier5FieldRepdeMask  = 0x100000
)

// GetRepde REPDE
func (r *RegisterTimcdier5Type) GetRepde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldRepdeMask) != 0
}

// SetRepde REPDE
func (r *RegisterTimcdier5Type) SetRepde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldRepdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldRepdeMask)
	}
}

const (
	RegisterTimcdier5FieldUpddeShift = 22
	RegisterTimcdier5FieldUpddeMask  = 0x400000
)

// GetUpdde UPDDE
func (r *RegisterTimcdier5Type) GetUpdde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldUpddeMask) != 0
}

// SetUpdde UPDDE
func (r *RegisterTimcdier5Type) SetUpdde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldUpddeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldUpddeMask)
	}
}

const (
	RegisterTimcdier5FieldCpt1deShift = 23
	RegisterTimcdier5FieldCpt1deMask  = 0x800000
)

// GetCpt1de CPT1DE
func (r *RegisterTimcdier5Type) GetCpt1de() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldCpt1deMask) != 0
}

// SetCpt1de CPT1DE
func (r *RegisterTimcdier5Type) SetCpt1de(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldCpt1deMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldCpt1deMask)
	}
}

const (
	RegisterTimcdier5FieldCpt2deShift = 24
	RegisterTimcdier5FieldCpt2deMask  = 0x1000000
)

// GetCpt2de CPT2DE
func (r *RegisterTimcdier5Type) GetCpt2de() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldCpt2deMask) != 0
}

// SetCpt2de CPT2DE
func (r *RegisterTimcdier5Type) SetCpt2de(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldCpt2deMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldCpt2deMask)
	}
}

const (
	RegisterTimcdier5FieldSet1xdeShift = 25
	RegisterTimcdier5FieldSet1xdeMask  = 0x2000000
)

// GetSet1xde SET1xDE
func (r *RegisterTimcdier5Type) GetSet1xde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldSet1xdeMask) != 0
}

// SetSet1xde SET1xDE
func (r *RegisterTimcdier5Type) SetSet1xde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldSet1xdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldSet1xdeMask)
	}
}

const (
	RegisterTimcdier5FieldRstx1deShift = 26
	RegisterTimcdier5FieldRstx1deMask  = 0x4000000
)

// GetRstx1de RSTx1DE
func (r *RegisterTimcdier5Type) GetRstx1de() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldRstx1deMask) != 0
}

// SetRstx1de RSTx1DE
func (r *RegisterTimcdier5Type) SetRstx1de(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldRstx1deMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldRstx1deMask)
	}
}

const (
	RegisterTimcdier5FieldSetx2deShift = 27
	RegisterTimcdier5FieldSetx2deMask  = 0x8000000
)

// GetSetx2de SETx2DE
func (r *RegisterTimcdier5Type) GetSetx2de() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldSetx2deMask) != 0
}

// SetSetx2de SETx2DE
func (r *RegisterTimcdier5Type) SetSetx2de(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldSetx2deMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldSetx2deMask)
	}
}

const (
	RegisterTimcdier5FieldRstx2deShift = 28
	RegisterTimcdier5FieldRstx2deMask  = 0x10000000
)

// GetRstx2de RSTx2DE
func (r *RegisterTimcdier5Type) GetRstx2de() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldRstx2deMask) != 0
}

// SetRstx2de RSTx2DE
func (r *RegisterTimcdier5Type) SetRstx2de(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldRstx2deMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldRstx2deMask)
	}
}

const (
	RegisterTimcdier5FieldRstdeShift = 29
	RegisterTimcdier5FieldRstdeMask  = 0x20000000
)

// GetRstde RSTDE
func (r *RegisterTimcdier5Type) GetRstde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldRstdeMask) != 0
}

// SetRstde RSTDE
func (r *RegisterTimcdier5Type) SetRstde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldRstdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldRstdeMask)
	}
}

const (
	RegisterTimcdier5FieldDlyprtdeShift = 30
	RegisterTimcdier5FieldDlyprtdeMask  = 0x40000000
)

// GetDlyprtde DLYPRTDE
func (r *RegisterTimcdier5Type) GetDlyprtde() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimcdier5FieldDlyprtdeMask) != 0
}

// SetDlyprtde DLYPRTDE
func (r *RegisterTimcdier5Type) SetDlyprtde(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimcdier5FieldDlyprtdeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimcdier5FieldDlyprtdeMask)
	}
}

// RegisterCntcrType Timerx Counter Register
type RegisterCntcrType uint32

func (r *RegisterCntcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCntcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCntcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCntcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCntcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCntcrFieldCntxShift = 0
	RegisterCntcrFieldCntxMask  = 0xffff
)

// GetCntx Timerx Counter value
func (r *RegisterCntcrType) GetCntx() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCntcrFieldCntxMask) >> RegisterCntcrFieldCntxShift)
}

// SetCntx Timerx Counter value
func (r *RegisterCntcrType) SetCntx(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCntcrFieldCntxMask)|(uint32(value)<<RegisterCntcrFieldCntxShift))
}

// RegisterPercrType Timerx Period Register
type RegisterPercrType uint32

func (r *RegisterPercrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPercrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPercrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPercrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPercrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPercrFieldPerxShift = 0
	RegisterPercrFieldPerxMask  = 0xffff
)

// GetPerx Timerx Period value
func (r *RegisterPercrType) GetPerx() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterPercrFieldPerxMask) >> RegisterPercrFieldPerxShift)
}

// SetPerx Timerx Period value
func (r *RegisterPercrType) SetPerx(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPercrFieldPerxMask)|(uint32(value)<<RegisterPercrFieldPerxShift))
}

// RegisterRepcrType Timerx Repetition Register
type RegisterRepcrType uint32

func (r *RegisterRepcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRepcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRepcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRepcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRepcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRepcrFieldRepxShift = 0
	RegisterRepcrFieldRepxMask  = 0xff
)

// GetRepx Timerx Repetition counter value
func (r *RegisterRepcrType) GetRepx() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRepcrFieldRepxMask) >> RegisterRepcrFieldRepxShift)
}

// SetRepx Timerx Repetition counter value
func (r *RegisterRepcrType) SetRepx(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRepcrFieldRepxMask)|(uint32(value)<<RegisterRepcrFieldRepxShift))
}

// RegisterCmp1crType Timerx Compare 1 Register
type RegisterCmp1crType uint32

func (r *RegisterCmp1crType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmp1crType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmp1crType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmp1crType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmp1crType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmp1crFieldCmp1xShift = 0
	RegisterCmp1crFieldCmp1xMask  = 0xffff
)

// GetCmp1x Timerx Compare 1 value
func (r *RegisterCmp1crType) GetCmp1x() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmp1crFieldCmp1xMask) >> RegisterCmp1crFieldCmp1xShift)
}

// SetCmp1x Timerx Compare 1 value
func (r *RegisterCmp1crType) SetCmp1x(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmp1crFieldCmp1xMask)|(uint32(value)<<RegisterCmp1crFieldCmp1xShift))
}

// RegisterCmp1ccrType Timerx Compare 1 Compound Register
type RegisterCmp1ccrType uint32

func (r *RegisterCmp1ccrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmp1ccrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmp1ccrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmp1ccrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmp1ccrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmp1ccrFieldCmp1xShift = 0
	RegisterCmp1ccrFieldCmp1xMask  = 0xffff
)

// GetCmp1x Timerx Compare 1 value
func (r *RegisterCmp1ccrType) GetCmp1x() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmp1ccrFieldCmp1xMask) >> RegisterCmp1ccrFieldCmp1xShift)
}

// SetCmp1x Timerx Compare 1 value
func (r *RegisterCmp1ccrType) SetCmp1x(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmp1ccrFieldCmp1xMask)|(uint32(value)<<RegisterCmp1ccrFieldCmp1xShift))
}

const (
	RegisterCmp1ccrFieldRepxShift = 16
	RegisterCmp1ccrFieldRepxMask  = 0xff0000
)

// GetRepx Timerx Repetition value (aliased from HRTIM_REPx register)
func (r *RegisterCmp1ccrType) GetRepx() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCmp1ccrFieldRepxMask) >> RegisterCmp1ccrFieldRepxShift)
}

// SetRepx Timerx Repetition value (aliased from HRTIM_REPx register)
func (r *RegisterCmp1ccrType) SetRepx(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmp1ccrFieldRepxMask)|(uint32(value)<<RegisterCmp1ccrFieldRepxShift))
}

// RegisterCmp2crType Timerx Compare 2 Register
type RegisterCmp2crType uint32

func (r *RegisterCmp2crType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmp2crType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmp2crType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmp2crType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmp2crType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmp2crFieldCmp2xShift = 0
	RegisterCmp2crFieldCmp2xMask  = 0xffff
)

// GetCmp2x Timerx Compare 2 value
func (r *RegisterCmp2crType) GetCmp2x() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmp2crFieldCmp2xMask) >> RegisterCmp2crFieldCmp2xShift)
}

// SetCmp2x Timerx Compare 2 value
func (r *RegisterCmp2crType) SetCmp2x(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmp2crFieldCmp2xMask)|(uint32(value)<<RegisterCmp2crFieldCmp2xShift))
}

// RegisterCmp3crType Timerx Compare 3 Register
type RegisterCmp3crType uint32

func (r *RegisterCmp3crType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmp3crType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmp3crType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmp3crType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmp3crType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmp3crFieldCmp3xShift = 0
	RegisterCmp3crFieldCmp3xMask  = 0xffff
)

// GetCmp3x Timerx Compare 3 value
func (r *RegisterCmp3crType) GetCmp3x() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmp3crFieldCmp3xMask) >> RegisterCmp3crFieldCmp3xShift)
}

// SetCmp3x Timerx Compare 3 value
func (r *RegisterCmp3crType) SetCmp3x(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmp3crFieldCmp3xMask)|(uint32(value)<<RegisterCmp3crFieldCmp3xShift))
}

// RegisterCmp4crType Timerx Compare 4 Register
type RegisterCmp4crType uint32

func (r *RegisterCmp4crType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCmp4crType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCmp4crType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCmp4crType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCmp4crType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCmp4crFieldCmp4xShift = 0
	RegisterCmp4crFieldCmp4xMask  = 0xffff
)

// GetCmp4x Timerx Compare 4 value
func (r *RegisterCmp4crType) GetCmp4x() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCmp4crFieldCmp4xMask) >> RegisterCmp4crFieldCmp4xShift)
}

// SetCmp4x Timerx Compare 4 value
func (r *RegisterCmp4crType) SetCmp4x(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCmp4crFieldCmp4xMask)|(uint32(value)<<RegisterCmp4crFieldCmp4xShift))
}

// RegisterCpt1crType Timerx Capture 1 Register
type RegisterCpt1crType uint32

func (r *RegisterCpt1crType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpt1crType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpt1crType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpt1crType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpt1crType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpt1crFieldCpt1xShift = 0
	RegisterCpt1crFieldCpt1xMask  = 0xffff
)

// GetCpt1x Timerx Capture 1 value
func (r *RegisterCpt1crType) GetCpt1x() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCpt1crFieldCpt1xMask) >> RegisterCpt1crFieldCpt1xShift)
}

// SetCpt1x Timerx Capture 1 value
func (r *RegisterCpt1crType) SetCpt1x(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpt1crFieldCpt1xMask)|(uint32(value)<<RegisterCpt1crFieldCpt1xShift))
}

// RegisterCpt2crType Timerx Capture 2 Register
type RegisterCpt2crType uint32

func (r *RegisterCpt2crType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpt2crType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpt2crType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpt2crType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpt2crType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpt2crFieldCpt2xShift = 0
	RegisterCpt2crFieldCpt2xMask  = 0xffff
)

// GetCpt2x Timerx Capture 2 value
func (r *RegisterCpt2crType) GetCpt2x() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterCpt2crFieldCpt2xMask) >> RegisterCpt2crFieldCpt2xShift)
}

// SetCpt2x Timerx Capture 2 value
func (r *RegisterCpt2crType) SetCpt2x(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCpt2crFieldCpt2xMask)|(uint32(value)<<RegisterCpt2crFieldCpt2xShift))
}

// RegisterDtcrType Timerx Deadtime Register
type RegisterDtcrType uint32

func (r *RegisterDtcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDtcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDtcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDtcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDtcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDtcrFieldDtrxShift = 0
	RegisterDtcrFieldDtrxMask  = 0x1ff
)

// GetDtrx Deadtime Rising value
func (r *RegisterDtcrType) GetDtrx() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDtcrFieldDtrxMask) >> RegisterDtcrFieldDtrxShift)
}

// SetDtrx Deadtime Rising value
func (r *RegisterDtcrType) SetDtrx(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDtcrFieldDtrxMask)|(uint32(value)<<RegisterDtcrFieldDtrxShift))
}

const (
	RegisterDtcrFieldSdtrxShift = 9
	RegisterDtcrFieldSdtrxMask  = 0x200
)

// GetSdtrx Sign Deadtime Rising value
func (r *RegisterDtcrType) GetSdtrx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDtcrFieldSdtrxMask) != 0
}

// SetSdtrx Sign Deadtime Rising value
func (r *RegisterDtcrType) SetSdtrx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDtcrFieldSdtrxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDtcrFieldSdtrxMask)
	}
}

const (
	RegisterDtcrFieldDtprscShift = 10
	RegisterDtcrFieldDtprscMask  = 0x1c00
)

// GetDtprsc Deadtime Prescaler
func (r *RegisterDtcrType) GetDtprsc() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterDtcrFieldDtprscMask) >> RegisterDtcrFieldDtprscShift)
}

// SetDtprsc Deadtime Prescaler
func (r *RegisterDtcrType) SetDtprsc(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDtcrFieldDtprscMask)|(uint32(value)<<RegisterDtcrFieldDtprscShift))
}

const (
	RegisterDtcrFieldDtrslkxShift = 14
	RegisterDtcrFieldDtrslkxMask  = 0x4000
)

// GetDtrslkx Deadtime Rising Sign Lock
func (r *RegisterDtcrType) GetDtrslkx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDtcrFieldDtrslkxMask) != 0
}

// SetDtrslkx Deadtime Rising Sign Lock
func (r *RegisterDtcrType) SetDtrslkx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDtcrFieldDtrslkxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDtcrFieldDtrslkxMask)
	}
}

const (
	RegisterDtcrFieldDtrlkxShift = 15
	RegisterDtcrFieldDtrlkxMask  = 0x8000
)

// GetDtrlkx Deadtime Rising Lock
func (r *RegisterDtcrType) GetDtrlkx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDtcrFieldDtrlkxMask) != 0
}

// SetDtrlkx Deadtime Rising Lock
func (r *RegisterDtcrType) SetDtrlkx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDtcrFieldDtrlkxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDtcrFieldDtrlkxMask)
	}
}

const (
	RegisterDtcrFieldDtfxShift = 16
	RegisterDtcrFieldDtfxMask  = 0x1ff0000
)

// GetDtfx Deadtime Falling value
func (r *RegisterDtcrType) GetDtfx() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterDtcrFieldDtfxMask) >> RegisterDtcrFieldDtfxShift)
}

// SetDtfx Deadtime Falling value
func (r *RegisterDtcrType) SetDtfx(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDtcrFieldDtfxMask)|(uint32(value)<<RegisterDtcrFieldDtfxShift))
}

const (
	RegisterDtcrFieldSdtfxShift = 25
	RegisterDtcrFieldSdtfxMask  = 0x2000000
)

// GetSdtfx Sign Deadtime Falling value
func (r *RegisterDtcrType) GetSdtfx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDtcrFieldSdtfxMask) != 0
}

// SetSdtfx Sign Deadtime Falling value
func (r *RegisterDtcrType) SetSdtfx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDtcrFieldSdtfxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDtcrFieldSdtfxMask)
	}
}

const (
	RegisterDtcrFieldDtfslkxShift = 30
	RegisterDtcrFieldDtfslkxMask  = 0x40000000
)

// GetDtfslkx Deadtime Falling Sign Lock
func (r *RegisterDtcrType) GetDtfslkx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDtcrFieldDtfslkxMask) != 0
}

// SetDtfslkx Deadtime Falling Sign Lock
func (r *RegisterDtcrType) SetDtfslkx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDtcrFieldDtfslkxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDtcrFieldDtfslkxMask)
	}
}

const (
	RegisterDtcrFieldDtflkxShift = 31
	RegisterDtcrFieldDtflkxMask  = 0x80000000
)

// GetDtflkx Deadtime Falling Lock
func (r *RegisterDtcrType) GetDtflkx() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDtcrFieldDtflkxMask) != 0
}

// SetDtflkx Deadtime Falling Lock
func (r *RegisterDtcrType) SetDtflkx(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDtcrFieldDtflkxMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDtcrFieldDtflkxMask)
	}
}

// RegisterSetc1rType Timerx Output1 Set Register
type RegisterSetc1rType uint32

func (r *RegisterSetc1rType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetc1rType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSetc1rType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSetc1rType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSetc1rType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetc1rFieldSstShift = 0
	RegisterSetc1rFieldSstMask  = 0x1
)

// GetSst Software Set trigger
func (r *RegisterSetc1rType) GetSst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldSstMask) != 0
}

// SetSst Software Set trigger
func (r *RegisterSetc1rType) SetSst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldSstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldSstMask)
	}
}

const (
	RegisterSetc1rFieldResyncShift = 1
	RegisterSetc1rFieldResyncMask  = 0x2
)

// GetResync Timer A resynchronizaton
func (r *RegisterSetc1rType) GetResync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldResyncMask) != 0
}

// SetResync Timer A resynchronizaton
func (r *RegisterSetc1rType) SetResync(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldResyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldResyncMask)
	}
}

const (
	RegisterSetc1rFieldPerShift = 2
	RegisterSetc1rFieldPerMask  = 0x4
)

// GetPer Timer A Period
func (r *RegisterSetc1rType) GetPer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldPerMask) != 0
}

// SetPer Timer A Period
func (r *RegisterSetc1rType) SetPer(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldPerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldPerMask)
	}
}

const (
	RegisterSetc1rFieldCmp1Shift = 3
	RegisterSetc1rFieldCmp1Mask  = 0x8
)

// GetCmp1 Timer A compare 1
func (r *RegisterSetc1rType) GetCmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldCmp1Mask) != 0
}

// SetCmp1 Timer A compare 1
func (r *RegisterSetc1rType) SetCmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldCmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldCmp1Mask)
	}
}

const (
	RegisterSetc1rFieldCmp2Shift = 4
	RegisterSetc1rFieldCmp2Mask  = 0x10
)

// GetCmp2 Timer A compare 2
func (r *RegisterSetc1rType) GetCmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldCmp2Mask) != 0
}

// SetCmp2 Timer A compare 2
func (r *RegisterSetc1rType) SetCmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldCmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldCmp2Mask)
	}
}

const (
	RegisterSetc1rFieldCmp3Shift = 5
	RegisterSetc1rFieldCmp3Mask  = 0x20
)

// GetCmp3 Timer A compare 3
func (r *RegisterSetc1rType) GetCmp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldCmp3Mask) != 0
}

// SetCmp3 Timer A compare 3
func (r *RegisterSetc1rType) SetCmp3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldCmp3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldCmp3Mask)
	}
}

const (
	RegisterSetc1rFieldCmp4Shift = 6
	RegisterSetc1rFieldCmp4Mask  = 0x40
)

// GetCmp4 Timer A compare 4
func (r *RegisterSetc1rType) GetCmp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldCmp4Mask) != 0
}

// SetCmp4 Timer A compare 4
func (r *RegisterSetc1rType) SetCmp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldCmp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldCmp4Mask)
	}
}

const (
	RegisterSetc1rFieldMstperShift = 7
	RegisterSetc1rFieldMstperMask  = 0x80
)

// GetMstper Master Period
func (r *RegisterSetc1rType) GetMstper() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldMstperMask) != 0
}

// SetMstper Master Period
func (r *RegisterSetc1rType) SetMstper(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldMstperMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldMstperMask)
	}
}

const (
	RegisterSetc1rFieldMstcmp1Shift = 8
	RegisterSetc1rFieldMstcmp1Mask  = 0x100
)

// GetMstcmp1 Master Compare 1
func (r *RegisterSetc1rType) GetMstcmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldMstcmp1Mask) != 0
}

// SetMstcmp1 Master Compare 1
func (r *RegisterSetc1rType) SetMstcmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldMstcmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldMstcmp1Mask)
	}
}

const (
	RegisterSetc1rFieldMstcmp2Shift = 9
	RegisterSetc1rFieldMstcmp2Mask  = 0x200
)

// GetMstcmp2 Master Compare 2
func (r *RegisterSetc1rType) GetMstcmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldMstcmp2Mask) != 0
}

// SetMstcmp2 Master Compare 2
func (r *RegisterSetc1rType) SetMstcmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldMstcmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldMstcmp2Mask)
	}
}

const (
	RegisterSetc1rFieldMstcmp3Shift = 10
	RegisterSetc1rFieldMstcmp3Mask  = 0x400
)

// GetMstcmp3 Master Compare 3
func (r *RegisterSetc1rType) GetMstcmp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldMstcmp3Mask) != 0
}

// SetMstcmp3 Master Compare 3
func (r *RegisterSetc1rType) SetMstcmp3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldMstcmp3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldMstcmp3Mask)
	}
}

const (
	RegisterSetc1rFieldMstcmp4Shift = 11
	RegisterSetc1rFieldMstcmp4Mask  = 0x800
)

// GetMstcmp4 Master Compare 4
func (r *RegisterSetc1rType) GetMstcmp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldMstcmp4Mask) != 0
}

// SetMstcmp4 Master Compare 4
func (r *RegisterSetc1rType) SetMstcmp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldMstcmp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldMstcmp4Mask)
	}
}

const (
	RegisterSetc1rFieldTimevnt1Shift = 12
	RegisterSetc1rFieldTimevnt1Mask  = 0x1000
)

// GetTimevnt1 Timer Event 1
func (r *RegisterSetc1rType) GetTimevnt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldTimevnt1Mask) != 0
}

// SetTimevnt1 Timer Event 1
func (r *RegisterSetc1rType) SetTimevnt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldTimevnt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldTimevnt1Mask)
	}
}

const (
	RegisterSetc1rFieldTimevnt2Shift = 13
	RegisterSetc1rFieldTimevnt2Mask  = 0x2000
)

// GetTimevnt2 Timer Event 2
func (r *RegisterSetc1rType) GetTimevnt2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldTimevnt2Mask) != 0
}

// SetTimevnt2 Timer Event 2
func (r *RegisterSetc1rType) SetTimevnt2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldTimevnt2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldTimevnt2Mask)
	}
}

const (
	RegisterSetc1rFieldTimevnt3Shift = 14
	RegisterSetc1rFieldTimevnt3Mask  = 0x4000
)

// GetTimevnt3 Timer Event 3
func (r *RegisterSetc1rType) GetTimevnt3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldTimevnt3Mask) != 0
}

// SetTimevnt3 Timer Event 3
func (r *RegisterSetc1rType) SetTimevnt3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldTimevnt3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldTimevnt3Mask)
	}
}

const (
	RegisterSetc1rFieldTimevnt4Shift = 15
	RegisterSetc1rFieldTimevnt4Mask  = 0x8000
)

// GetTimevnt4 Timer Event 4
func (r *RegisterSetc1rType) GetTimevnt4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldTimevnt4Mask) != 0
}

// SetTimevnt4 Timer Event 4
func (r *RegisterSetc1rType) SetTimevnt4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldTimevnt4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldTimevnt4Mask)
	}
}

const (
	RegisterSetc1rFieldTimevnt5Shift = 16
	RegisterSetc1rFieldTimevnt5Mask  = 0x10000
)

// GetTimevnt5 Timer Event 5
func (r *RegisterSetc1rType) GetTimevnt5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldTimevnt5Mask) != 0
}

// SetTimevnt5 Timer Event 5
func (r *RegisterSetc1rType) SetTimevnt5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldTimevnt5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldTimevnt5Mask)
	}
}

const (
	RegisterSetc1rFieldTimevnt6Shift = 17
	RegisterSetc1rFieldTimevnt6Mask  = 0x20000
)

// GetTimevnt6 Timer Event 6
func (r *RegisterSetc1rType) GetTimevnt6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldTimevnt6Mask) != 0
}

// SetTimevnt6 Timer Event 6
func (r *RegisterSetc1rType) SetTimevnt6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldTimevnt6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldTimevnt6Mask)
	}
}

const (
	RegisterSetc1rFieldTimevnt7Shift = 18
	RegisterSetc1rFieldTimevnt7Mask  = 0x40000
)

// GetTimevnt7 Timer Event 7
func (r *RegisterSetc1rType) GetTimevnt7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldTimevnt7Mask) != 0
}

// SetTimevnt7 Timer Event 7
func (r *RegisterSetc1rType) SetTimevnt7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldTimevnt7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldTimevnt7Mask)
	}
}

const (
	RegisterSetc1rFieldTimevnt8Shift = 19
	RegisterSetc1rFieldTimevnt8Mask  = 0x80000
)

// GetTimevnt8 Timer Event 8
func (r *RegisterSetc1rType) GetTimevnt8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldTimevnt8Mask) != 0
}

// SetTimevnt8 Timer Event 8
func (r *RegisterSetc1rType) SetTimevnt8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldTimevnt8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldTimevnt8Mask)
	}
}

const (
	RegisterSetc1rFieldTimevnt9Shift = 20
	RegisterSetc1rFieldTimevnt9Mask  = 0x100000
)

// GetTimevnt9 Timer Event 9
func (r *RegisterSetc1rType) GetTimevnt9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldTimevnt9Mask) != 0
}

// SetTimevnt9 Timer Event 9
func (r *RegisterSetc1rType) SetTimevnt9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldTimevnt9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldTimevnt9Mask)
	}
}

const (
	RegisterSetc1rFieldExtevnt1Shift = 21
	RegisterSetc1rFieldExtevnt1Mask  = 0x200000
)

// GetExtevnt1 External Event 1
func (r *RegisterSetc1rType) GetExtevnt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldExtevnt1Mask) != 0
}

// SetExtevnt1 External Event 1
func (r *RegisterSetc1rType) SetExtevnt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldExtevnt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldExtevnt1Mask)
	}
}

const (
	RegisterSetc1rFieldExtevnt2Shift = 22
	RegisterSetc1rFieldExtevnt2Mask  = 0x400000
)

// GetExtevnt2 External Event 2
func (r *RegisterSetc1rType) GetExtevnt2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldExtevnt2Mask) != 0
}

// SetExtevnt2 External Event 2
func (r *RegisterSetc1rType) SetExtevnt2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldExtevnt2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldExtevnt2Mask)
	}
}

const (
	RegisterSetc1rFieldExtevnt3Shift = 23
	RegisterSetc1rFieldExtevnt3Mask  = 0x800000
)

// GetExtevnt3 External Event 3
func (r *RegisterSetc1rType) GetExtevnt3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldExtevnt3Mask) != 0
}

// SetExtevnt3 External Event 3
func (r *RegisterSetc1rType) SetExtevnt3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldExtevnt3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldExtevnt3Mask)
	}
}

const (
	RegisterSetc1rFieldExtevnt4Shift = 24
	RegisterSetc1rFieldExtevnt4Mask  = 0x1000000
)

// GetExtevnt4 External Event 4
func (r *RegisterSetc1rType) GetExtevnt4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldExtevnt4Mask) != 0
}

// SetExtevnt4 External Event 4
func (r *RegisterSetc1rType) SetExtevnt4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldExtevnt4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldExtevnt4Mask)
	}
}

const (
	RegisterSetc1rFieldExtevnt5Shift = 25
	RegisterSetc1rFieldExtevnt5Mask  = 0x2000000
)

// GetExtevnt5 External Event 5
func (r *RegisterSetc1rType) GetExtevnt5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldExtevnt5Mask) != 0
}

// SetExtevnt5 External Event 5
func (r *RegisterSetc1rType) SetExtevnt5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldExtevnt5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldExtevnt5Mask)
	}
}

const (
	RegisterSetc1rFieldExtevnt6Shift = 26
	RegisterSetc1rFieldExtevnt6Mask  = 0x4000000
)

// GetExtevnt6 External Event 6
func (r *RegisterSetc1rType) GetExtevnt6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldExtevnt6Mask) != 0
}

// SetExtevnt6 External Event 6
func (r *RegisterSetc1rType) SetExtevnt6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldExtevnt6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldExtevnt6Mask)
	}
}

const (
	RegisterSetc1rFieldExtevnt7Shift = 27
	RegisterSetc1rFieldExtevnt7Mask  = 0x8000000
)

// GetExtevnt7 External Event 7
func (r *RegisterSetc1rType) GetExtevnt7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldExtevnt7Mask) != 0
}

// SetExtevnt7 External Event 7
func (r *RegisterSetc1rType) SetExtevnt7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldExtevnt7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldExtevnt7Mask)
	}
}

const (
	RegisterSetc1rFieldExtevnt8Shift = 28
	RegisterSetc1rFieldExtevnt8Mask  = 0x10000000
)

// GetExtevnt8 External Event 8
func (r *RegisterSetc1rType) GetExtevnt8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldExtevnt8Mask) != 0
}

// SetExtevnt8 External Event 8
func (r *RegisterSetc1rType) SetExtevnt8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldExtevnt8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldExtevnt8Mask)
	}
}

const (
	RegisterSetc1rFieldExtevnt9Shift = 29
	RegisterSetc1rFieldExtevnt9Mask  = 0x20000000
)

// GetExtevnt9 External Event 9
func (r *RegisterSetc1rType) GetExtevnt9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldExtevnt9Mask) != 0
}

// SetExtevnt9 External Event 9
func (r *RegisterSetc1rType) SetExtevnt9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldExtevnt9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldExtevnt9Mask)
	}
}

const (
	RegisterSetc1rFieldExtevnt10Shift = 30
	RegisterSetc1rFieldExtevnt10Mask  = 0x40000000
)

// GetExtevnt10 External Event 10
func (r *RegisterSetc1rType) GetExtevnt10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldExtevnt10Mask) != 0
}

// SetExtevnt10 External Event 10
func (r *RegisterSetc1rType) SetExtevnt10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldExtevnt10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldExtevnt10Mask)
	}
}

const (
	RegisterSetc1rFieldUpdateShift = 31
	RegisterSetc1rFieldUpdateMask  = 0x80000000
)

// GetUpdate Registers update (transfer preload to active)
func (r *RegisterSetc1rType) GetUpdate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc1rFieldUpdateMask) != 0
}

// SetUpdate Registers update (transfer preload to active)
func (r *RegisterSetc1rType) SetUpdate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc1rFieldUpdateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc1rFieldUpdateMask)
	}
}

// RegisterRstc1rType Timerx Output1 Reset Register
type RegisterRstc1rType uint32

func (r *RegisterRstc1rType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRstc1rType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRstc1rType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRstc1rType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRstc1rType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRstc1rFieldSrtShift = 0
	RegisterRstc1rFieldSrtMask  = 0x1
)

// GetSrt SRT
func (r *RegisterRstc1rType) GetSrt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldSrtMask) != 0
}

// SetSrt SRT
func (r *RegisterRstc1rType) SetSrt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldSrtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldSrtMask)
	}
}

const (
	RegisterRstc1rFieldResyncShift = 1
	RegisterRstc1rFieldResyncMask  = 0x2
)

// GetResync RESYNC
func (r *RegisterRstc1rType) GetResync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldResyncMask) != 0
}

// SetResync RESYNC
func (r *RegisterRstc1rType) SetResync(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldResyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldResyncMask)
	}
}

const (
	RegisterRstc1rFieldPerShift = 2
	RegisterRstc1rFieldPerMask  = 0x4
)

// GetPer PER
func (r *RegisterRstc1rType) GetPer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldPerMask) != 0
}

// SetPer PER
func (r *RegisterRstc1rType) SetPer(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldPerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldPerMask)
	}
}

const (
	RegisterRstc1rFieldCmp1Shift = 3
	RegisterRstc1rFieldCmp1Mask  = 0x8
)

// GetCmp1 CMP1
func (r *RegisterRstc1rType) GetCmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldCmp1Mask) != 0
}

// SetCmp1 CMP1
func (r *RegisterRstc1rType) SetCmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldCmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldCmp1Mask)
	}
}

const (
	RegisterRstc1rFieldCmp2Shift = 4
	RegisterRstc1rFieldCmp2Mask  = 0x10
)

// GetCmp2 CMP2
func (r *RegisterRstc1rType) GetCmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldCmp2Mask) != 0
}

// SetCmp2 CMP2
func (r *RegisterRstc1rType) SetCmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldCmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldCmp2Mask)
	}
}

const (
	RegisterRstc1rFieldCmp3Shift = 5
	RegisterRstc1rFieldCmp3Mask  = 0x20
)

// GetCmp3 CMP3
func (r *RegisterRstc1rType) GetCmp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldCmp3Mask) != 0
}

// SetCmp3 CMP3
func (r *RegisterRstc1rType) SetCmp3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldCmp3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldCmp3Mask)
	}
}

const (
	RegisterRstc1rFieldCmp4Shift = 6
	RegisterRstc1rFieldCmp4Mask  = 0x40
)

// GetCmp4 CMP4
func (r *RegisterRstc1rType) GetCmp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldCmp4Mask) != 0
}

// SetCmp4 CMP4
func (r *RegisterRstc1rType) SetCmp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldCmp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldCmp4Mask)
	}
}

const (
	RegisterRstc1rFieldMstperShift = 7
	RegisterRstc1rFieldMstperMask  = 0x80
)

// GetMstper MSTPER
func (r *RegisterRstc1rType) GetMstper() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldMstperMask) != 0
}

// SetMstper MSTPER
func (r *RegisterRstc1rType) SetMstper(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldMstperMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldMstperMask)
	}
}

const (
	RegisterRstc1rFieldMstcmp1Shift = 8
	RegisterRstc1rFieldMstcmp1Mask  = 0x100
)

// GetMstcmp1 MSTCMP1
func (r *RegisterRstc1rType) GetMstcmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldMstcmp1Mask) != 0
}

// SetMstcmp1 MSTCMP1
func (r *RegisterRstc1rType) SetMstcmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldMstcmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldMstcmp1Mask)
	}
}

const (
	RegisterRstc1rFieldMstcmp2Shift = 9
	RegisterRstc1rFieldMstcmp2Mask  = 0x200
)

// GetMstcmp2 MSTCMP2
func (r *RegisterRstc1rType) GetMstcmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldMstcmp2Mask) != 0
}

// SetMstcmp2 MSTCMP2
func (r *RegisterRstc1rType) SetMstcmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldMstcmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldMstcmp2Mask)
	}
}

const (
	RegisterRstc1rFieldMstcmp3Shift = 10
	RegisterRstc1rFieldMstcmp3Mask  = 0x400
)

// GetMstcmp3 MSTCMP3
func (r *RegisterRstc1rType) GetMstcmp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldMstcmp3Mask) != 0
}

// SetMstcmp3 MSTCMP3
func (r *RegisterRstc1rType) SetMstcmp3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldMstcmp3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldMstcmp3Mask)
	}
}

const (
	RegisterRstc1rFieldMstcmp4Shift = 11
	RegisterRstc1rFieldMstcmp4Mask  = 0x800
)

// GetMstcmp4 MSTCMP4
func (r *RegisterRstc1rType) GetMstcmp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldMstcmp4Mask) != 0
}

// SetMstcmp4 MSTCMP4
func (r *RegisterRstc1rType) SetMstcmp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldMstcmp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldMstcmp4Mask)
	}
}

const (
	RegisterRstc1rFieldTimevnt1Shift = 12
	RegisterRstc1rFieldTimevnt1Mask  = 0x1000
)

// GetTimevnt1 TIMEVNT1
func (r *RegisterRstc1rType) GetTimevnt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldTimevnt1Mask) != 0
}

// SetTimevnt1 TIMEVNT1
func (r *RegisterRstc1rType) SetTimevnt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldTimevnt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldTimevnt1Mask)
	}
}

const (
	RegisterRstc1rFieldTimevnt2Shift = 13
	RegisterRstc1rFieldTimevnt2Mask  = 0x2000
)

// GetTimevnt2 TIMEVNT2
func (r *RegisterRstc1rType) GetTimevnt2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldTimevnt2Mask) != 0
}

// SetTimevnt2 TIMEVNT2
func (r *RegisterRstc1rType) SetTimevnt2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldTimevnt2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldTimevnt2Mask)
	}
}

const (
	RegisterRstc1rFieldTimevnt3Shift = 14
	RegisterRstc1rFieldTimevnt3Mask  = 0x4000
)

// GetTimevnt3 TIMEVNT3
func (r *RegisterRstc1rType) GetTimevnt3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldTimevnt3Mask) != 0
}

// SetTimevnt3 TIMEVNT3
func (r *RegisterRstc1rType) SetTimevnt3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldTimevnt3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldTimevnt3Mask)
	}
}

const (
	RegisterRstc1rFieldTimevnt4Shift = 15
	RegisterRstc1rFieldTimevnt4Mask  = 0x8000
)

// GetTimevnt4 TIMEVNT4
func (r *RegisterRstc1rType) GetTimevnt4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldTimevnt4Mask) != 0
}

// SetTimevnt4 TIMEVNT4
func (r *RegisterRstc1rType) SetTimevnt4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldTimevnt4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldTimevnt4Mask)
	}
}

const (
	RegisterRstc1rFieldTimevnt5Shift = 16
	RegisterRstc1rFieldTimevnt5Mask  = 0x10000
)

// GetTimevnt5 TIMEVNT5
func (r *RegisterRstc1rType) GetTimevnt5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldTimevnt5Mask) != 0
}

// SetTimevnt5 TIMEVNT5
func (r *RegisterRstc1rType) SetTimevnt5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldTimevnt5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldTimevnt5Mask)
	}
}

const (
	RegisterRstc1rFieldTimevnt6Shift = 17
	RegisterRstc1rFieldTimevnt6Mask  = 0x20000
)

// GetTimevnt6 TIMEVNT6
func (r *RegisterRstc1rType) GetTimevnt6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldTimevnt6Mask) != 0
}

// SetTimevnt6 TIMEVNT6
func (r *RegisterRstc1rType) SetTimevnt6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldTimevnt6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldTimevnt6Mask)
	}
}

const (
	RegisterRstc1rFieldTimevnt7Shift = 18
	RegisterRstc1rFieldTimevnt7Mask  = 0x40000
)

// GetTimevnt7 TIMEVNT7
func (r *RegisterRstc1rType) GetTimevnt7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldTimevnt7Mask) != 0
}

// SetTimevnt7 TIMEVNT7
func (r *RegisterRstc1rType) SetTimevnt7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldTimevnt7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldTimevnt7Mask)
	}
}

const (
	RegisterRstc1rFieldTimevnt8Shift = 19
	RegisterRstc1rFieldTimevnt8Mask  = 0x80000
)

// GetTimevnt8 TIMEVNT8
func (r *RegisterRstc1rType) GetTimevnt8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldTimevnt8Mask) != 0
}

// SetTimevnt8 TIMEVNT8
func (r *RegisterRstc1rType) SetTimevnt8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldTimevnt8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldTimevnt8Mask)
	}
}

const (
	RegisterRstc1rFieldTimevnt9Shift = 20
	RegisterRstc1rFieldTimevnt9Mask  = 0x100000
)

// GetTimevnt9 TIMEVNT9
func (r *RegisterRstc1rType) GetTimevnt9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldTimevnt9Mask) != 0
}

// SetTimevnt9 TIMEVNT9
func (r *RegisterRstc1rType) SetTimevnt9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldTimevnt9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldTimevnt9Mask)
	}
}

const (
	RegisterRstc1rFieldExtevnt1Shift = 21
	RegisterRstc1rFieldExtevnt1Mask  = 0x200000
)

// GetExtevnt1 EXTEVNT1
func (r *RegisterRstc1rType) GetExtevnt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldExtevnt1Mask) != 0
}

// SetExtevnt1 EXTEVNT1
func (r *RegisterRstc1rType) SetExtevnt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldExtevnt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldExtevnt1Mask)
	}
}

const (
	RegisterRstc1rFieldExtevnt2Shift = 22
	RegisterRstc1rFieldExtevnt2Mask  = 0x400000
)

// GetExtevnt2 EXTEVNT2
func (r *RegisterRstc1rType) GetExtevnt2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldExtevnt2Mask) != 0
}

// SetExtevnt2 EXTEVNT2
func (r *RegisterRstc1rType) SetExtevnt2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldExtevnt2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldExtevnt2Mask)
	}
}

const (
	RegisterRstc1rFieldExtevnt3Shift = 23
	RegisterRstc1rFieldExtevnt3Mask  = 0x800000
)

// GetExtevnt3 EXTEVNT3
func (r *RegisterRstc1rType) GetExtevnt3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldExtevnt3Mask) != 0
}

// SetExtevnt3 EXTEVNT3
func (r *RegisterRstc1rType) SetExtevnt3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldExtevnt3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldExtevnt3Mask)
	}
}

const (
	RegisterRstc1rFieldExtevnt4Shift = 24
	RegisterRstc1rFieldExtevnt4Mask  = 0x1000000
)

// GetExtevnt4 EXTEVNT4
func (r *RegisterRstc1rType) GetExtevnt4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldExtevnt4Mask) != 0
}

// SetExtevnt4 EXTEVNT4
func (r *RegisterRstc1rType) SetExtevnt4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldExtevnt4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldExtevnt4Mask)
	}
}

const (
	RegisterRstc1rFieldExtevnt5Shift = 25
	RegisterRstc1rFieldExtevnt5Mask  = 0x2000000
)

// GetExtevnt5 EXTEVNT5
func (r *RegisterRstc1rType) GetExtevnt5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldExtevnt5Mask) != 0
}

// SetExtevnt5 EXTEVNT5
func (r *RegisterRstc1rType) SetExtevnt5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldExtevnt5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldExtevnt5Mask)
	}
}

const (
	RegisterRstc1rFieldExtevnt6Shift = 26
	RegisterRstc1rFieldExtevnt6Mask  = 0x4000000
)

// GetExtevnt6 EXTEVNT6
func (r *RegisterRstc1rType) GetExtevnt6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldExtevnt6Mask) != 0
}

// SetExtevnt6 EXTEVNT6
func (r *RegisterRstc1rType) SetExtevnt6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldExtevnt6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldExtevnt6Mask)
	}
}

const (
	RegisterRstc1rFieldExtevnt7Shift = 27
	RegisterRstc1rFieldExtevnt7Mask  = 0x8000000
)

// GetExtevnt7 EXTEVNT7
func (r *RegisterRstc1rType) GetExtevnt7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldExtevnt7Mask) != 0
}

// SetExtevnt7 EXTEVNT7
func (r *RegisterRstc1rType) SetExtevnt7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldExtevnt7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldExtevnt7Mask)
	}
}

const (
	RegisterRstc1rFieldExtevnt8Shift = 28
	RegisterRstc1rFieldExtevnt8Mask  = 0x10000000
)

// GetExtevnt8 EXTEVNT8
func (r *RegisterRstc1rType) GetExtevnt8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldExtevnt8Mask) != 0
}

// SetExtevnt8 EXTEVNT8
func (r *RegisterRstc1rType) SetExtevnt8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldExtevnt8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldExtevnt8Mask)
	}
}

const (
	RegisterRstc1rFieldExtevnt9Shift = 29
	RegisterRstc1rFieldExtevnt9Mask  = 0x20000000
)

// GetExtevnt9 EXTEVNT9
func (r *RegisterRstc1rType) GetExtevnt9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldExtevnt9Mask) != 0
}

// SetExtevnt9 EXTEVNT9
func (r *RegisterRstc1rType) SetExtevnt9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldExtevnt9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldExtevnt9Mask)
	}
}

const (
	RegisterRstc1rFieldExtevnt10Shift = 30
	RegisterRstc1rFieldExtevnt10Mask  = 0x40000000
)

// GetExtevnt10 EXTEVNT10
func (r *RegisterRstc1rType) GetExtevnt10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldExtevnt10Mask) != 0
}

// SetExtevnt10 EXTEVNT10
func (r *RegisterRstc1rType) SetExtevnt10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldExtevnt10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldExtevnt10Mask)
	}
}

const (
	RegisterRstc1rFieldUpdateShift = 31
	RegisterRstc1rFieldUpdateMask  = 0x80000000
)

// GetUpdate UPDATE
func (r *RegisterRstc1rType) GetUpdate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc1rFieldUpdateMask) != 0
}

// SetUpdate UPDATE
func (r *RegisterRstc1rType) SetUpdate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc1rFieldUpdateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc1rFieldUpdateMask)
	}
}

// RegisterSetc2rType Timerx Output2 Set Register
type RegisterSetc2rType uint32

func (r *RegisterSetc2rType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSetc2rType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSetc2rType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSetc2rType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSetc2rType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSetc2rFieldSstShift = 0
	RegisterSetc2rFieldSstMask  = 0x1
)

// GetSst SST
func (r *RegisterSetc2rType) GetSst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldSstMask) != 0
}

// SetSst SST
func (r *RegisterSetc2rType) SetSst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldSstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldSstMask)
	}
}

const (
	RegisterSetc2rFieldResyncShift = 1
	RegisterSetc2rFieldResyncMask  = 0x2
)

// GetResync RESYNC
func (r *RegisterSetc2rType) GetResync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldResyncMask) != 0
}

// SetResync RESYNC
func (r *RegisterSetc2rType) SetResync(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldResyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldResyncMask)
	}
}

const (
	RegisterSetc2rFieldPerShift = 2
	RegisterSetc2rFieldPerMask  = 0x4
)

// GetPer PER
func (r *RegisterSetc2rType) GetPer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldPerMask) != 0
}

// SetPer PER
func (r *RegisterSetc2rType) SetPer(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldPerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldPerMask)
	}
}

const (
	RegisterSetc2rFieldCmp1Shift = 3
	RegisterSetc2rFieldCmp1Mask  = 0x8
)

// GetCmp1 CMP1
func (r *RegisterSetc2rType) GetCmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldCmp1Mask) != 0
}

// SetCmp1 CMP1
func (r *RegisterSetc2rType) SetCmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldCmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldCmp1Mask)
	}
}

const (
	RegisterSetc2rFieldCmp2Shift = 4
	RegisterSetc2rFieldCmp2Mask  = 0x10
)

// GetCmp2 CMP2
func (r *RegisterSetc2rType) GetCmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldCmp2Mask) != 0
}

// SetCmp2 CMP2
func (r *RegisterSetc2rType) SetCmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldCmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldCmp2Mask)
	}
}

const (
	RegisterSetc2rFieldCmp3Shift = 5
	RegisterSetc2rFieldCmp3Mask  = 0x20
)

// GetCmp3 CMP3
func (r *RegisterSetc2rType) GetCmp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldCmp3Mask) != 0
}

// SetCmp3 CMP3
func (r *RegisterSetc2rType) SetCmp3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldCmp3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldCmp3Mask)
	}
}

const (
	RegisterSetc2rFieldCmp4Shift = 6
	RegisterSetc2rFieldCmp4Mask  = 0x40
)

// GetCmp4 CMP4
func (r *RegisterSetc2rType) GetCmp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldCmp4Mask) != 0
}

// SetCmp4 CMP4
func (r *RegisterSetc2rType) SetCmp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldCmp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldCmp4Mask)
	}
}

const (
	RegisterSetc2rFieldMstperShift = 7
	RegisterSetc2rFieldMstperMask  = 0x80
)

// GetMstper MSTPER
func (r *RegisterSetc2rType) GetMstper() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldMstperMask) != 0
}

// SetMstper MSTPER
func (r *RegisterSetc2rType) SetMstper(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldMstperMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldMstperMask)
	}
}

const (
	RegisterSetc2rFieldMstcmp1Shift = 8
	RegisterSetc2rFieldMstcmp1Mask  = 0x100
)

// GetMstcmp1 MSTCMP1
func (r *RegisterSetc2rType) GetMstcmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldMstcmp1Mask) != 0
}

// SetMstcmp1 MSTCMP1
func (r *RegisterSetc2rType) SetMstcmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldMstcmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldMstcmp1Mask)
	}
}

const (
	RegisterSetc2rFieldMstcmp2Shift = 9
	RegisterSetc2rFieldMstcmp2Mask  = 0x200
)

// GetMstcmp2 MSTCMP2
func (r *RegisterSetc2rType) GetMstcmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldMstcmp2Mask) != 0
}

// SetMstcmp2 MSTCMP2
func (r *RegisterSetc2rType) SetMstcmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldMstcmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldMstcmp2Mask)
	}
}

const (
	RegisterSetc2rFieldMstcmp3Shift = 10
	RegisterSetc2rFieldMstcmp3Mask  = 0x400
)

// GetMstcmp3 MSTCMP3
func (r *RegisterSetc2rType) GetMstcmp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldMstcmp3Mask) != 0
}

// SetMstcmp3 MSTCMP3
func (r *RegisterSetc2rType) SetMstcmp3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldMstcmp3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldMstcmp3Mask)
	}
}

const (
	RegisterSetc2rFieldMstcmp4Shift = 11
	RegisterSetc2rFieldMstcmp4Mask  = 0x800
)

// GetMstcmp4 MSTCMP4
func (r *RegisterSetc2rType) GetMstcmp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldMstcmp4Mask) != 0
}

// SetMstcmp4 MSTCMP4
func (r *RegisterSetc2rType) SetMstcmp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldMstcmp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldMstcmp4Mask)
	}
}

const (
	RegisterSetc2rFieldTimevnt1Shift = 12
	RegisterSetc2rFieldTimevnt1Mask  = 0x1000
)

// GetTimevnt1 TIMEVNT1
func (r *RegisterSetc2rType) GetTimevnt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldTimevnt1Mask) != 0
}

// SetTimevnt1 TIMEVNT1
func (r *RegisterSetc2rType) SetTimevnt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldTimevnt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldTimevnt1Mask)
	}
}

const (
	RegisterSetc2rFieldTimevnt2Shift = 13
	RegisterSetc2rFieldTimevnt2Mask  = 0x2000
)

// GetTimevnt2 TIMEVNT2
func (r *RegisterSetc2rType) GetTimevnt2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldTimevnt2Mask) != 0
}

// SetTimevnt2 TIMEVNT2
func (r *RegisterSetc2rType) SetTimevnt2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldTimevnt2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldTimevnt2Mask)
	}
}

const (
	RegisterSetc2rFieldTimevnt3Shift = 14
	RegisterSetc2rFieldTimevnt3Mask  = 0x4000
)

// GetTimevnt3 TIMEVNT3
func (r *RegisterSetc2rType) GetTimevnt3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldTimevnt3Mask) != 0
}

// SetTimevnt3 TIMEVNT3
func (r *RegisterSetc2rType) SetTimevnt3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldTimevnt3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldTimevnt3Mask)
	}
}

const (
	RegisterSetc2rFieldTimevnt4Shift = 15
	RegisterSetc2rFieldTimevnt4Mask  = 0x8000
)

// GetTimevnt4 TIMEVNT4
func (r *RegisterSetc2rType) GetTimevnt4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldTimevnt4Mask) != 0
}

// SetTimevnt4 TIMEVNT4
func (r *RegisterSetc2rType) SetTimevnt4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldTimevnt4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldTimevnt4Mask)
	}
}

const (
	RegisterSetc2rFieldTimevnt5Shift = 16
	RegisterSetc2rFieldTimevnt5Mask  = 0x10000
)

// GetTimevnt5 TIMEVNT5
func (r *RegisterSetc2rType) GetTimevnt5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldTimevnt5Mask) != 0
}

// SetTimevnt5 TIMEVNT5
func (r *RegisterSetc2rType) SetTimevnt5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldTimevnt5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldTimevnt5Mask)
	}
}

const (
	RegisterSetc2rFieldTimevnt6Shift = 17
	RegisterSetc2rFieldTimevnt6Mask  = 0x20000
)

// GetTimevnt6 TIMEVNT6
func (r *RegisterSetc2rType) GetTimevnt6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldTimevnt6Mask) != 0
}

// SetTimevnt6 TIMEVNT6
func (r *RegisterSetc2rType) SetTimevnt6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldTimevnt6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldTimevnt6Mask)
	}
}

const (
	RegisterSetc2rFieldTimevnt7Shift = 18
	RegisterSetc2rFieldTimevnt7Mask  = 0x40000
)

// GetTimevnt7 TIMEVNT7
func (r *RegisterSetc2rType) GetTimevnt7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldTimevnt7Mask) != 0
}

// SetTimevnt7 TIMEVNT7
func (r *RegisterSetc2rType) SetTimevnt7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldTimevnt7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldTimevnt7Mask)
	}
}

const (
	RegisterSetc2rFieldTimevnt8Shift = 19
	RegisterSetc2rFieldTimevnt8Mask  = 0x80000
)

// GetTimevnt8 TIMEVNT8
func (r *RegisterSetc2rType) GetTimevnt8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldTimevnt8Mask) != 0
}

// SetTimevnt8 TIMEVNT8
func (r *RegisterSetc2rType) SetTimevnt8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldTimevnt8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldTimevnt8Mask)
	}
}

const (
	RegisterSetc2rFieldTimevnt9Shift = 20
	RegisterSetc2rFieldTimevnt9Mask  = 0x100000
)

// GetTimevnt9 TIMEVNT9
func (r *RegisterSetc2rType) GetTimevnt9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldTimevnt9Mask) != 0
}

// SetTimevnt9 TIMEVNT9
func (r *RegisterSetc2rType) SetTimevnt9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldTimevnt9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldTimevnt9Mask)
	}
}

const (
	RegisterSetc2rFieldExtevnt1Shift = 21
	RegisterSetc2rFieldExtevnt1Mask  = 0x200000
)

// GetExtevnt1 EXTEVNT1
func (r *RegisterSetc2rType) GetExtevnt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldExtevnt1Mask) != 0
}

// SetExtevnt1 EXTEVNT1
func (r *RegisterSetc2rType) SetExtevnt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldExtevnt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldExtevnt1Mask)
	}
}

const (
	RegisterSetc2rFieldExtevnt2Shift = 22
	RegisterSetc2rFieldExtevnt2Mask  = 0x400000
)

// GetExtevnt2 EXTEVNT2
func (r *RegisterSetc2rType) GetExtevnt2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldExtevnt2Mask) != 0
}

// SetExtevnt2 EXTEVNT2
func (r *RegisterSetc2rType) SetExtevnt2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldExtevnt2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldExtevnt2Mask)
	}
}

const (
	RegisterSetc2rFieldExtevnt3Shift = 23
	RegisterSetc2rFieldExtevnt3Mask  = 0x800000
)

// GetExtevnt3 EXTEVNT3
func (r *RegisterSetc2rType) GetExtevnt3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldExtevnt3Mask) != 0
}

// SetExtevnt3 EXTEVNT3
func (r *RegisterSetc2rType) SetExtevnt3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldExtevnt3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldExtevnt3Mask)
	}
}

const (
	RegisterSetc2rFieldExtevnt4Shift = 24
	RegisterSetc2rFieldExtevnt4Mask  = 0x1000000
)

// GetExtevnt4 EXTEVNT4
func (r *RegisterSetc2rType) GetExtevnt4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldExtevnt4Mask) != 0
}

// SetExtevnt4 EXTEVNT4
func (r *RegisterSetc2rType) SetExtevnt4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldExtevnt4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldExtevnt4Mask)
	}
}

const (
	RegisterSetc2rFieldExtevnt5Shift = 25
	RegisterSetc2rFieldExtevnt5Mask  = 0x2000000
)

// GetExtevnt5 EXTEVNT5
func (r *RegisterSetc2rType) GetExtevnt5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldExtevnt5Mask) != 0
}

// SetExtevnt5 EXTEVNT5
func (r *RegisterSetc2rType) SetExtevnt5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldExtevnt5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldExtevnt5Mask)
	}
}

const (
	RegisterSetc2rFieldExtevnt6Shift = 26
	RegisterSetc2rFieldExtevnt6Mask  = 0x4000000
)

// GetExtevnt6 EXTEVNT6
func (r *RegisterSetc2rType) GetExtevnt6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldExtevnt6Mask) != 0
}

// SetExtevnt6 EXTEVNT6
func (r *RegisterSetc2rType) SetExtevnt6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldExtevnt6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldExtevnt6Mask)
	}
}

const (
	RegisterSetc2rFieldExtevnt7Shift = 27
	RegisterSetc2rFieldExtevnt7Mask  = 0x8000000
)

// GetExtevnt7 EXTEVNT7
func (r *RegisterSetc2rType) GetExtevnt7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldExtevnt7Mask) != 0
}

// SetExtevnt7 EXTEVNT7
func (r *RegisterSetc2rType) SetExtevnt7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldExtevnt7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldExtevnt7Mask)
	}
}

const (
	RegisterSetc2rFieldExtevnt8Shift = 28
	RegisterSetc2rFieldExtevnt8Mask  = 0x10000000
)

// GetExtevnt8 EXTEVNT8
func (r *RegisterSetc2rType) GetExtevnt8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldExtevnt8Mask) != 0
}

// SetExtevnt8 EXTEVNT8
func (r *RegisterSetc2rType) SetExtevnt8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldExtevnt8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldExtevnt8Mask)
	}
}

const (
	RegisterSetc2rFieldExtevnt9Shift = 29
	RegisterSetc2rFieldExtevnt9Mask  = 0x20000000
)

// GetExtevnt9 EXTEVNT9
func (r *RegisterSetc2rType) GetExtevnt9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldExtevnt9Mask) != 0
}

// SetExtevnt9 EXTEVNT9
func (r *RegisterSetc2rType) SetExtevnt9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldExtevnt9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldExtevnt9Mask)
	}
}

const (
	RegisterSetc2rFieldExtevnt10Shift = 30
	RegisterSetc2rFieldExtevnt10Mask  = 0x40000000
)

// GetExtevnt10 EXTEVNT10
func (r *RegisterSetc2rType) GetExtevnt10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldExtevnt10Mask) != 0
}

// SetExtevnt10 EXTEVNT10
func (r *RegisterSetc2rType) SetExtevnt10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldExtevnt10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldExtevnt10Mask)
	}
}

const (
	RegisterSetc2rFieldUpdateShift = 31
	RegisterSetc2rFieldUpdateMask  = 0x80000000
)

// GetUpdate UPDATE
func (r *RegisterSetc2rType) GetUpdate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSetc2rFieldUpdateMask) != 0
}

// SetUpdate UPDATE
func (r *RegisterSetc2rType) SetUpdate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSetc2rFieldUpdateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSetc2rFieldUpdateMask)
	}
}

// RegisterRstc2rType Timerx Output2 Reset Register
type RegisterRstc2rType uint32

func (r *RegisterRstc2rType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRstc2rType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRstc2rType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRstc2rType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRstc2rType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRstc2rFieldSrtShift = 0
	RegisterRstc2rFieldSrtMask  = 0x1
)

// GetSrt SRT
func (r *RegisterRstc2rType) GetSrt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldSrtMask) != 0
}

// SetSrt SRT
func (r *RegisterRstc2rType) SetSrt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldSrtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldSrtMask)
	}
}

const (
	RegisterRstc2rFieldResyncShift = 1
	RegisterRstc2rFieldResyncMask  = 0x2
)

// GetResync RESYNC
func (r *RegisterRstc2rType) GetResync() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldResyncMask) != 0
}

// SetResync RESYNC
func (r *RegisterRstc2rType) SetResync(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldResyncMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldResyncMask)
	}
}

const (
	RegisterRstc2rFieldPerShift = 2
	RegisterRstc2rFieldPerMask  = 0x4
)

// GetPer PER
func (r *RegisterRstc2rType) GetPer() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldPerMask) != 0
}

// SetPer PER
func (r *RegisterRstc2rType) SetPer(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldPerMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldPerMask)
	}
}

const (
	RegisterRstc2rFieldCmp1Shift = 3
	RegisterRstc2rFieldCmp1Mask  = 0x8
)

// GetCmp1 CMP1
func (r *RegisterRstc2rType) GetCmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldCmp1Mask) != 0
}

// SetCmp1 CMP1
func (r *RegisterRstc2rType) SetCmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldCmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldCmp1Mask)
	}
}

const (
	RegisterRstc2rFieldCmp2Shift = 4
	RegisterRstc2rFieldCmp2Mask  = 0x10
)

// GetCmp2 CMP2
func (r *RegisterRstc2rType) GetCmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldCmp2Mask) != 0
}

// SetCmp2 CMP2
func (r *RegisterRstc2rType) SetCmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldCmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldCmp2Mask)
	}
}

const (
	RegisterRstc2rFieldCmp3Shift = 5
	RegisterRstc2rFieldCmp3Mask  = 0x20
)

// GetCmp3 CMP3
func (r *RegisterRstc2rType) GetCmp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldCmp3Mask) != 0
}

// SetCmp3 CMP3
func (r *RegisterRstc2rType) SetCmp3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldCmp3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldCmp3Mask)
	}
}

const (
	RegisterRstc2rFieldCmp4Shift = 6
	RegisterRstc2rFieldCmp4Mask  = 0x40
)

// GetCmp4 CMP4
func (r *RegisterRstc2rType) GetCmp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldCmp4Mask) != 0
}

// SetCmp4 CMP4
func (r *RegisterRstc2rType) SetCmp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldCmp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldCmp4Mask)
	}
}

const (
	RegisterRstc2rFieldMstperShift = 7
	RegisterRstc2rFieldMstperMask  = 0x80
)

// GetMstper MSTPER
func (r *RegisterRstc2rType) GetMstper() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldMstperMask) != 0
}

// SetMstper MSTPER
func (r *RegisterRstc2rType) SetMstper(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldMstperMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldMstperMask)
	}
}

const (
	RegisterRstc2rFieldMstcmp1Shift = 8
	RegisterRstc2rFieldMstcmp1Mask  = 0x100
)

// GetMstcmp1 MSTCMP1
func (r *RegisterRstc2rType) GetMstcmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldMstcmp1Mask) != 0
}

// SetMstcmp1 MSTCMP1
func (r *RegisterRstc2rType) SetMstcmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldMstcmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldMstcmp1Mask)
	}
}

const (
	RegisterRstc2rFieldMstcmp2Shift = 9
	RegisterRstc2rFieldMstcmp2Mask  = 0x200
)

// GetMstcmp2 MSTCMP2
func (r *RegisterRstc2rType) GetMstcmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldMstcmp2Mask) != 0
}

// SetMstcmp2 MSTCMP2
func (r *RegisterRstc2rType) SetMstcmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldMstcmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldMstcmp2Mask)
	}
}

const (
	RegisterRstc2rFieldMstcmp3Shift = 10
	RegisterRstc2rFieldMstcmp3Mask  = 0x400
)

// GetMstcmp3 MSTCMP3
func (r *RegisterRstc2rType) GetMstcmp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldMstcmp3Mask) != 0
}

// SetMstcmp3 MSTCMP3
func (r *RegisterRstc2rType) SetMstcmp3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldMstcmp3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldMstcmp3Mask)
	}
}

const (
	RegisterRstc2rFieldMstcmp4Shift = 11
	RegisterRstc2rFieldMstcmp4Mask  = 0x800
)

// GetMstcmp4 MSTCMP4
func (r *RegisterRstc2rType) GetMstcmp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldMstcmp4Mask) != 0
}

// SetMstcmp4 MSTCMP4
func (r *RegisterRstc2rType) SetMstcmp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldMstcmp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldMstcmp4Mask)
	}
}

const (
	RegisterRstc2rFieldTimevnt1Shift = 12
	RegisterRstc2rFieldTimevnt1Mask  = 0x1000
)

// GetTimevnt1 TIMEVNT1
func (r *RegisterRstc2rType) GetTimevnt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldTimevnt1Mask) != 0
}

// SetTimevnt1 TIMEVNT1
func (r *RegisterRstc2rType) SetTimevnt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldTimevnt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldTimevnt1Mask)
	}
}

const (
	RegisterRstc2rFieldTimevnt2Shift = 13
	RegisterRstc2rFieldTimevnt2Mask  = 0x2000
)

// GetTimevnt2 TIMEVNT2
func (r *RegisterRstc2rType) GetTimevnt2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldTimevnt2Mask) != 0
}

// SetTimevnt2 TIMEVNT2
func (r *RegisterRstc2rType) SetTimevnt2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldTimevnt2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldTimevnt2Mask)
	}
}

const (
	RegisterRstc2rFieldTimevnt3Shift = 14
	RegisterRstc2rFieldTimevnt3Mask  = 0x4000
)

// GetTimevnt3 TIMEVNT3
func (r *RegisterRstc2rType) GetTimevnt3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldTimevnt3Mask) != 0
}

// SetTimevnt3 TIMEVNT3
func (r *RegisterRstc2rType) SetTimevnt3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldTimevnt3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldTimevnt3Mask)
	}
}

const (
	RegisterRstc2rFieldTimevnt4Shift = 15
	RegisterRstc2rFieldTimevnt4Mask  = 0x8000
)

// GetTimevnt4 TIMEVNT4
func (r *RegisterRstc2rType) GetTimevnt4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldTimevnt4Mask) != 0
}

// SetTimevnt4 TIMEVNT4
func (r *RegisterRstc2rType) SetTimevnt4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldTimevnt4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldTimevnt4Mask)
	}
}

const (
	RegisterRstc2rFieldTimevnt5Shift = 16
	RegisterRstc2rFieldTimevnt5Mask  = 0x10000
)

// GetTimevnt5 TIMEVNT5
func (r *RegisterRstc2rType) GetTimevnt5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldTimevnt5Mask) != 0
}

// SetTimevnt5 TIMEVNT5
func (r *RegisterRstc2rType) SetTimevnt5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldTimevnt5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldTimevnt5Mask)
	}
}

const (
	RegisterRstc2rFieldTimevnt6Shift = 17
	RegisterRstc2rFieldTimevnt6Mask  = 0x20000
)

// GetTimevnt6 TIMEVNT6
func (r *RegisterRstc2rType) GetTimevnt6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldTimevnt6Mask) != 0
}

// SetTimevnt6 TIMEVNT6
func (r *RegisterRstc2rType) SetTimevnt6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldTimevnt6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldTimevnt6Mask)
	}
}

const (
	RegisterRstc2rFieldTimevnt7Shift = 18
	RegisterRstc2rFieldTimevnt7Mask  = 0x40000
)

// GetTimevnt7 TIMEVNT7
func (r *RegisterRstc2rType) GetTimevnt7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldTimevnt7Mask) != 0
}

// SetTimevnt7 TIMEVNT7
func (r *RegisterRstc2rType) SetTimevnt7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldTimevnt7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldTimevnt7Mask)
	}
}

const (
	RegisterRstc2rFieldTimevnt8Shift = 19
	RegisterRstc2rFieldTimevnt8Mask  = 0x80000
)

// GetTimevnt8 TIMEVNT8
func (r *RegisterRstc2rType) GetTimevnt8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldTimevnt8Mask) != 0
}

// SetTimevnt8 TIMEVNT8
func (r *RegisterRstc2rType) SetTimevnt8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldTimevnt8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldTimevnt8Mask)
	}
}

const (
	RegisterRstc2rFieldTimevnt9Shift = 20
	RegisterRstc2rFieldTimevnt9Mask  = 0x100000
)

// GetTimevnt9 TIMEVNT9
func (r *RegisterRstc2rType) GetTimevnt9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldTimevnt9Mask) != 0
}

// SetTimevnt9 TIMEVNT9
func (r *RegisterRstc2rType) SetTimevnt9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldTimevnt9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldTimevnt9Mask)
	}
}

const (
	RegisterRstc2rFieldExtevnt1Shift = 21
	RegisterRstc2rFieldExtevnt1Mask  = 0x200000
)

// GetExtevnt1 EXTEVNT1
func (r *RegisterRstc2rType) GetExtevnt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldExtevnt1Mask) != 0
}

// SetExtevnt1 EXTEVNT1
func (r *RegisterRstc2rType) SetExtevnt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldExtevnt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldExtevnt1Mask)
	}
}

const (
	RegisterRstc2rFieldExtevnt2Shift = 22
	RegisterRstc2rFieldExtevnt2Mask  = 0x400000
)

// GetExtevnt2 EXTEVNT2
func (r *RegisterRstc2rType) GetExtevnt2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldExtevnt2Mask) != 0
}

// SetExtevnt2 EXTEVNT2
func (r *RegisterRstc2rType) SetExtevnt2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldExtevnt2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldExtevnt2Mask)
	}
}

const (
	RegisterRstc2rFieldExtevnt3Shift = 23
	RegisterRstc2rFieldExtevnt3Mask  = 0x800000
)

// GetExtevnt3 EXTEVNT3
func (r *RegisterRstc2rType) GetExtevnt3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldExtevnt3Mask) != 0
}

// SetExtevnt3 EXTEVNT3
func (r *RegisterRstc2rType) SetExtevnt3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldExtevnt3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldExtevnt3Mask)
	}
}

const (
	RegisterRstc2rFieldExtevnt4Shift = 24
	RegisterRstc2rFieldExtevnt4Mask  = 0x1000000
)

// GetExtevnt4 EXTEVNT4
func (r *RegisterRstc2rType) GetExtevnt4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldExtevnt4Mask) != 0
}

// SetExtevnt4 EXTEVNT4
func (r *RegisterRstc2rType) SetExtevnt4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldExtevnt4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldExtevnt4Mask)
	}
}

const (
	RegisterRstc2rFieldExtevnt5Shift = 25
	RegisterRstc2rFieldExtevnt5Mask  = 0x2000000
)

// GetExtevnt5 EXTEVNT5
func (r *RegisterRstc2rType) GetExtevnt5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldExtevnt5Mask) != 0
}

// SetExtevnt5 EXTEVNT5
func (r *RegisterRstc2rType) SetExtevnt5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldExtevnt5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldExtevnt5Mask)
	}
}

const (
	RegisterRstc2rFieldExtevnt6Shift = 26
	RegisterRstc2rFieldExtevnt6Mask  = 0x4000000
)

// GetExtevnt6 EXTEVNT6
func (r *RegisterRstc2rType) GetExtevnt6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldExtevnt6Mask) != 0
}

// SetExtevnt6 EXTEVNT6
func (r *RegisterRstc2rType) SetExtevnt6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldExtevnt6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldExtevnt6Mask)
	}
}

const (
	RegisterRstc2rFieldExtevnt7Shift = 27
	RegisterRstc2rFieldExtevnt7Mask  = 0x8000000
)

// GetExtevnt7 EXTEVNT7
func (r *RegisterRstc2rType) GetExtevnt7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldExtevnt7Mask) != 0
}

// SetExtevnt7 EXTEVNT7
func (r *RegisterRstc2rType) SetExtevnt7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldExtevnt7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldExtevnt7Mask)
	}
}

const (
	RegisterRstc2rFieldExtevnt8Shift = 28
	RegisterRstc2rFieldExtevnt8Mask  = 0x10000000
)

// GetExtevnt8 EXTEVNT8
func (r *RegisterRstc2rType) GetExtevnt8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldExtevnt8Mask) != 0
}

// SetExtevnt8 EXTEVNT8
func (r *RegisterRstc2rType) SetExtevnt8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldExtevnt8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldExtevnt8Mask)
	}
}

const (
	RegisterRstc2rFieldExtevnt9Shift = 29
	RegisterRstc2rFieldExtevnt9Mask  = 0x20000000
)

// GetExtevnt9 EXTEVNT9
func (r *RegisterRstc2rType) GetExtevnt9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldExtevnt9Mask) != 0
}

// SetExtevnt9 EXTEVNT9
func (r *RegisterRstc2rType) SetExtevnt9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldExtevnt9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldExtevnt9Mask)
	}
}

const (
	RegisterRstc2rFieldExtevnt10Shift = 30
	RegisterRstc2rFieldExtevnt10Mask  = 0x40000000
)

// GetExtevnt10 EXTEVNT10
func (r *RegisterRstc2rType) GetExtevnt10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldExtevnt10Mask) != 0
}

// SetExtevnt10 EXTEVNT10
func (r *RegisterRstc2rType) SetExtevnt10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldExtevnt10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldExtevnt10Mask)
	}
}

const (
	RegisterRstc2rFieldUpdateShift = 31
	RegisterRstc2rFieldUpdateMask  = 0x80000000
)

// GetUpdate UPDATE
func (r *RegisterRstc2rType) GetUpdate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstc2rFieldUpdateMask) != 0
}

// SetUpdate UPDATE
func (r *RegisterRstc2rType) SetUpdate(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstc2rFieldUpdateMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstc2rFieldUpdateMask)
	}
}

// RegisterEefcr1Type Timerx External Event Filtering Register 1
type RegisterEefcr1Type uint32

func (r *RegisterEefcr1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEefcr1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEefcr1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEefcr1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEefcr1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEefcr1FieldEe1ltchShift = 0
	RegisterEefcr1FieldEe1ltchMask  = 0x1
)

// GetEe1ltch External Event 1 latch
func (r *RegisterEefcr1Type) GetEe1ltch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEefcr1FieldEe1ltchMask) != 0
}

// SetEe1ltch External Event 1 latch
func (r *RegisterEefcr1Type) SetEe1ltch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEefcr1FieldEe1ltchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEefcr1FieldEe1ltchMask)
	}
}

const (
	RegisterEefcr1FieldEe1fltrShift = 1
	RegisterEefcr1FieldEe1fltrMask  = 0x1e
)

// GetEe1fltr External Event 1 filter
func (r *RegisterEefcr1Type) GetEe1fltr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEefcr1FieldEe1fltrMask) >> RegisterEefcr1FieldEe1fltrShift)
}

// SetEe1fltr External Event 1 filter
func (r *RegisterEefcr1Type) SetEe1fltr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEefcr1FieldEe1fltrMask)|(uint32(value)<<RegisterEefcr1FieldEe1fltrShift))
}

const (
	RegisterEefcr1FieldEe2ltchShift = 6
	RegisterEefcr1FieldEe2ltchMask  = 0x40
)

// GetEe2ltch External Event 2 latch
func (r *RegisterEefcr1Type) GetEe2ltch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEefcr1FieldEe2ltchMask) != 0
}

// SetEe2ltch External Event 2 latch
func (r *RegisterEefcr1Type) SetEe2ltch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEefcr1FieldEe2ltchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEefcr1FieldEe2ltchMask)
	}
}

const (
	RegisterEefcr1FieldEe2fltrShift = 7
	RegisterEefcr1FieldEe2fltrMask  = 0x780
)

// GetEe2fltr External Event 2 filter
func (r *RegisterEefcr1Type) GetEe2fltr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEefcr1FieldEe2fltrMask) >> RegisterEefcr1FieldEe2fltrShift)
}

// SetEe2fltr External Event 2 filter
func (r *RegisterEefcr1Type) SetEe2fltr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEefcr1FieldEe2fltrMask)|(uint32(value)<<RegisterEefcr1FieldEe2fltrShift))
}

const (
	RegisterEefcr1FieldEe3ltchShift = 12
	RegisterEefcr1FieldEe3ltchMask  = 0x1000
)

// GetEe3ltch External Event 3 latch
func (r *RegisterEefcr1Type) GetEe3ltch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEefcr1FieldEe3ltchMask) != 0
}

// SetEe3ltch External Event 3 latch
func (r *RegisterEefcr1Type) SetEe3ltch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEefcr1FieldEe3ltchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEefcr1FieldEe3ltchMask)
	}
}

const (
	RegisterEefcr1FieldEe3fltrShift = 13
	RegisterEefcr1FieldEe3fltrMask  = 0x1e000
)

// GetEe3fltr External Event 3 filter
func (r *RegisterEefcr1Type) GetEe3fltr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEefcr1FieldEe3fltrMask) >> RegisterEefcr1FieldEe3fltrShift)
}

// SetEe3fltr External Event 3 filter
func (r *RegisterEefcr1Type) SetEe3fltr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEefcr1FieldEe3fltrMask)|(uint32(value)<<RegisterEefcr1FieldEe3fltrShift))
}

const (
	RegisterEefcr1FieldEe4ltchShift = 18
	RegisterEefcr1FieldEe4ltchMask  = 0x40000
)

// GetEe4ltch External Event 4 latch
func (r *RegisterEefcr1Type) GetEe4ltch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEefcr1FieldEe4ltchMask) != 0
}

// SetEe4ltch External Event 4 latch
func (r *RegisterEefcr1Type) SetEe4ltch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEefcr1FieldEe4ltchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEefcr1FieldEe4ltchMask)
	}
}

const (
	RegisterEefcr1FieldEe4fltrShift = 19
	RegisterEefcr1FieldEe4fltrMask  = 0x780000
)

// GetEe4fltr External Event 4 filter
func (r *RegisterEefcr1Type) GetEe4fltr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEefcr1FieldEe4fltrMask) >> RegisterEefcr1FieldEe4fltrShift)
}

// SetEe4fltr External Event 4 filter
func (r *RegisterEefcr1Type) SetEe4fltr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEefcr1FieldEe4fltrMask)|(uint32(value)<<RegisterEefcr1FieldEe4fltrShift))
}

const (
	RegisterEefcr1FieldEe5ltchShift = 24
	RegisterEefcr1FieldEe5ltchMask  = 0x1000000
)

// GetEe5ltch External Event 5 latch
func (r *RegisterEefcr1Type) GetEe5ltch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEefcr1FieldEe5ltchMask) != 0
}

// SetEe5ltch External Event 5 latch
func (r *RegisterEefcr1Type) SetEe5ltch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEefcr1FieldEe5ltchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEefcr1FieldEe5ltchMask)
	}
}

const (
	RegisterEefcr1FieldEe5fltrShift = 25
	RegisterEefcr1FieldEe5fltrMask  = 0x1e000000
)

// GetEe5fltr External Event 5 filter
func (r *RegisterEefcr1Type) GetEe5fltr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEefcr1FieldEe5fltrMask) >> RegisterEefcr1FieldEe5fltrShift)
}

// SetEe5fltr External Event 5 filter
func (r *RegisterEefcr1Type) SetEe5fltr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEefcr1FieldEe5fltrMask)|(uint32(value)<<RegisterEefcr1FieldEe5fltrShift))
}

// RegisterEefcr2Type Timerx External Event Filtering Register 2
type RegisterEefcr2Type uint32

func (r *RegisterEefcr2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterEefcr2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterEefcr2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterEefcr2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterEefcr2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterEefcr2FieldEe6ltchShift = 0
	RegisterEefcr2FieldEe6ltchMask  = 0x1
)

// GetEe6ltch External Event 6 latch
func (r *RegisterEefcr2Type) GetEe6ltch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEefcr2FieldEe6ltchMask) != 0
}

// SetEe6ltch External Event 6 latch
func (r *RegisterEefcr2Type) SetEe6ltch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEefcr2FieldEe6ltchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEefcr2FieldEe6ltchMask)
	}
}

const (
	RegisterEefcr2FieldEe6fltrShift = 1
	RegisterEefcr2FieldEe6fltrMask  = 0x1e
)

// GetEe6fltr External Event 6 filter
func (r *RegisterEefcr2Type) GetEe6fltr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEefcr2FieldEe6fltrMask) >> RegisterEefcr2FieldEe6fltrShift)
}

// SetEe6fltr External Event 6 filter
func (r *RegisterEefcr2Type) SetEe6fltr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEefcr2FieldEe6fltrMask)|(uint32(value)<<RegisterEefcr2FieldEe6fltrShift))
}

const (
	RegisterEefcr2FieldEe7ltchShift = 6
	RegisterEefcr2FieldEe7ltchMask  = 0x40
)

// GetEe7ltch External Event 7 latch
func (r *RegisterEefcr2Type) GetEe7ltch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEefcr2FieldEe7ltchMask) != 0
}

// SetEe7ltch External Event 7 latch
func (r *RegisterEefcr2Type) SetEe7ltch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEefcr2FieldEe7ltchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEefcr2FieldEe7ltchMask)
	}
}

const (
	RegisterEefcr2FieldEe7fltrShift = 7
	RegisterEefcr2FieldEe7fltrMask  = 0x780
)

// GetEe7fltr External Event 7 filter
func (r *RegisterEefcr2Type) GetEe7fltr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEefcr2FieldEe7fltrMask) >> RegisterEefcr2FieldEe7fltrShift)
}

// SetEe7fltr External Event 7 filter
func (r *RegisterEefcr2Type) SetEe7fltr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEefcr2FieldEe7fltrMask)|(uint32(value)<<RegisterEefcr2FieldEe7fltrShift))
}

const (
	RegisterEefcr2FieldEe8ltchShift = 12
	RegisterEefcr2FieldEe8ltchMask  = 0x1000
)

// GetEe8ltch External Event 8 latch
func (r *RegisterEefcr2Type) GetEe8ltch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEefcr2FieldEe8ltchMask) != 0
}

// SetEe8ltch External Event 8 latch
func (r *RegisterEefcr2Type) SetEe8ltch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEefcr2FieldEe8ltchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEefcr2FieldEe8ltchMask)
	}
}

const (
	RegisterEefcr2FieldEe8fltrShift = 13
	RegisterEefcr2FieldEe8fltrMask  = 0x1e000
)

// GetEe8fltr External Event 8 filter
func (r *RegisterEefcr2Type) GetEe8fltr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEefcr2FieldEe8fltrMask) >> RegisterEefcr2FieldEe8fltrShift)
}

// SetEe8fltr External Event 8 filter
func (r *RegisterEefcr2Type) SetEe8fltr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEefcr2FieldEe8fltrMask)|(uint32(value)<<RegisterEefcr2FieldEe8fltrShift))
}

const (
	RegisterEefcr2FieldEe9ltchShift = 18
	RegisterEefcr2FieldEe9ltchMask  = 0x40000
)

// GetEe9ltch External Event 9 latch
func (r *RegisterEefcr2Type) GetEe9ltch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEefcr2FieldEe9ltchMask) != 0
}

// SetEe9ltch External Event 9 latch
func (r *RegisterEefcr2Type) SetEe9ltch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEefcr2FieldEe9ltchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEefcr2FieldEe9ltchMask)
	}
}

const (
	RegisterEefcr2FieldEe9fltrShift = 19
	RegisterEefcr2FieldEe9fltrMask  = 0x780000
)

// GetEe9fltr External Event 9 filter
func (r *RegisterEefcr2Type) GetEe9fltr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEefcr2FieldEe9fltrMask) >> RegisterEefcr2FieldEe9fltrShift)
}

// SetEe9fltr External Event 9 filter
func (r *RegisterEefcr2Type) SetEe9fltr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEefcr2FieldEe9fltrMask)|(uint32(value)<<RegisterEefcr2FieldEe9fltrShift))
}

const (
	RegisterEefcr2FieldEe10ltchShift = 24
	RegisterEefcr2FieldEe10ltchMask  = 0x1000000
)

// GetEe10ltch External Event 10 latch
func (r *RegisterEefcr2Type) GetEe10ltch() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterEefcr2FieldEe10ltchMask) != 0
}

// SetEe10ltch External Event 10 latch
func (r *RegisterEefcr2Type) SetEe10ltch(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterEefcr2FieldEe10ltchMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterEefcr2FieldEe10ltchMask)
	}
}

const (
	RegisterEefcr2FieldEe10fltrShift = 25
	RegisterEefcr2FieldEe10fltrMask  = 0x1e000000
)

// GetEe10fltr External Event 10 filter
func (r *RegisterEefcr2Type) GetEe10fltr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterEefcr2FieldEe10fltrMask) >> RegisterEefcr2FieldEe10fltrShift)
}

// SetEe10fltr External Event 10 filter
func (r *RegisterEefcr2Type) SetEe10fltr(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterEefcr2FieldEe10fltrMask)|(uint32(value)<<RegisterEefcr2FieldEe10fltrShift))
}

// RegisterRstcrType TimerA Reset Register
type RegisterRstcrType uint32

func (r *RegisterRstcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRstcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRstcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRstcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRstcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRstcrFieldUpdtShift = 1
	RegisterRstcrFieldUpdtMask  = 0x2
)

// GetUpdt Timer A Update reset
func (r *RegisterRstcrType) GetUpdt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldUpdtMask) != 0
}

// SetUpdt Timer A Update reset
func (r *RegisterRstcrType) SetUpdt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldUpdtMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldUpdtMask)
	}
}

const (
	RegisterRstcrFieldCmp2Shift = 2
	RegisterRstcrFieldCmp2Mask  = 0x4
)

// GetCmp2 Timer A compare 2 reset
func (r *RegisterRstcrType) GetCmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldCmp2Mask) != 0
}

// SetCmp2 Timer A compare 2 reset
func (r *RegisterRstcrType) SetCmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldCmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldCmp2Mask)
	}
}

const (
	RegisterRstcrFieldCmp4Shift = 3
	RegisterRstcrFieldCmp4Mask  = 0x8
)

// GetCmp4 Timer A compare 4 reset
func (r *RegisterRstcrType) GetCmp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldCmp4Mask) != 0
}

// SetCmp4 Timer A compare 4 reset
func (r *RegisterRstcrType) SetCmp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldCmp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldCmp4Mask)
	}
}

const (
	RegisterRstcrFieldMstperShift = 4
	RegisterRstcrFieldMstperMask  = 0x10
)

// GetMstper Master timer Period
func (r *RegisterRstcrType) GetMstper() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldMstperMask) != 0
}

// SetMstper Master timer Period
func (r *RegisterRstcrType) SetMstper(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldMstperMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldMstperMask)
	}
}

const (
	RegisterRstcrFieldMstcmp1Shift = 5
	RegisterRstcrFieldMstcmp1Mask  = 0x20
)

// GetMstcmp1 Master compare 1
func (r *RegisterRstcrType) GetMstcmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldMstcmp1Mask) != 0
}

// SetMstcmp1 Master compare 1
func (r *RegisterRstcrType) SetMstcmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldMstcmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldMstcmp1Mask)
	}
}

const (
	RegisterRstcrFieldMstcmp2Shift = 6
	RegisterRstcrFieldMstcmp2Mask  = 0x40
)

// GetMstcmp2 Master compare 2
func (r *RegisterRstcrType) GetMstcmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldMstcmp2Mask) != 0
}

// SetMstcmp2 Master compare 2
func (r *RegisterRstcrType) SetMstcmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldMstcmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldMstcmp2Mask)
	}
}

const (
	RegisterRstcrFieldMstcmp3Shift = 7
	RegisterRstcrFieldMstcmp3Mask  = 0x80
)

// GetMstcmp3 Master compare 3
func (r *RegisterRstcrType) GetMstcmp3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldMstcmp3Mask) != 0
}

// SetMstcmp3 Master compare 3
func (r *RegisterRstcrType) SetMstcmp3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldMstcmp3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldMstcmp3Mask)
	}
}

const (
	RegisterRstcrFieldMstcmp4Shift = 8
	RegisterRstcrFieldMstcmp4Mask  = 0x100
)

// GetMstcmp4 Master compare 4
func (r *RegisterRstcrType) GetMstcmp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldMstcmp4Mask) != 0
}

// SetMstcmp4 Master compare 4
func (r *RegisterRstcrType) SetMstcmp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldMstcmp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldMstcmp4Mask)
	}
}

const (
	RegisterRstcrFieldExtevnt1Shift = 9
	RegisterRstcrFieldExtevnt1Mask  = 0x200
)

// GetExtevnt1 External Event 1
func (r *RegisterRstcrType) GetExtevnt1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldExtevnt1Mask) != 0
}

// SetExtevnt1 External Event 1
func (r *RegisterRstcrType) SetExtevnt1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldExtevnt1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldExtevnt1Mask)
	}
}

const (
	RegisterRstcrFieldExtevnt2Shift = 10
	RegisterRstcrFieldExtevnt2Mask  = 0x400
)

// GetExtevnt2 External Event 2
func (r *RegisterRstcrType) GetExtevnt2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldExtevnt2Mask) != 0
}

// SetExtevnt2 External Event 2
func (r *RegisterRstcrType) SetExtevnt2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldExtevnt2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldExtevnt2Mask)
	}
}

const (
	RegisterRstcrFieldExtevnt3Shift = 11
	RegisterRstcrFieldExtevnt3Mask  = 0x800
)

// GetExtevnt3 External Event 3
func (r *RegisterRstcrType) GetExtevnt3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldExtevnt3Mask) != 0
}

// SetExtevnt3 External Event 3
func (r *RegisterRstcrType) SetExtevnt3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldExtevnt3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldExtevnt3Mask)
	}
}

const (
	RegisterRstcrFieldExtevnt4Shift = 12
	RegisterRstcrFieldExtevnt4Mask  = 0x1000
)

// GetExtevnt4 External Event 4
func (r *RegisterRstcrType) GetExtevnt4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldExtevnt4Mask) != 0
}

// SetExtevnt4 External Event 4
func (r *RegisterRstcrType) SetExtevnt4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldExtevnt4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldExtevnt4Mask)
	}
}

const (
	RegisterRstcrFieldExtevnt5Shift = 13
	RegisterRstcrFieldExtevnt5Mask  = 0x2000
)

// GetExtevnt5 External Event 5
func (r *RegisterRstcrType) GetExtevnt5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldExtevnt5Mask) != 0
}

// SetExtevnt5 External Event 5
func (r *RegisterRstcrType) SetExtevnt5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldExtevnt5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldExtevnt5Mask)
	}
}

const (
	RegisterRstcrFieldExtevnt6Shift = 14
	RegisterRstcrFieldExtevnt6Mask  = 0x4000
)

// GetExtevnt6 External Event 6
func (r *RegisterRstcrType) GetExtevnt6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldExtevnt6Mask) != 0
}

// SetExtevnt6 External Event 6
func (r *RegisterRstcrType) SetExtevnt6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldExtevnt6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldExtevnt6Mask)
	}
}

const (
	RegisterRstcrFieldExtevnt7Shift = 15
	RegisterRstcrFieldExtevnt7Mask  = 0x8000
)

// GetExtevnt7 External Event 7
func (r *RegisterRstcrType) GetExtevnt7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldExtevnt7Mask) != 0
}

// SetExtevnt7 External Event 7
func (r *RegisterRstcrType) SetExtevnt7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldExtevnt7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldExtevnt7Mask)
	}
}

const (
	RegisterRstcrFieldExtevnt8Shift = 16
	RegisterRstcrFieldExtevnt8Mask  = 0x10000
)

// GetExtevnt8 External Event 8
func (r *RegisterRstcrType) GetExtevnt8() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldExtevnt8Mask) != 0
}

// SetExtevnt8 External Event 8
func (r *RegisterRstcrType) SetExtevnt8(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldExtevnt8Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldExtevnt8Mask)
	}
}

const (
	RegisterRstcrFieldExtevnt9Shift = 17
	RegisterRstcrFieldExtevnt9Mask  = 0x20000
)

// GetExtevnt9 External Event 9
func (r *RegisterRstcrType) GetExtevnt9() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldExtevnt9Mask) != 0
}

// SetExtevnt9 External Event 9
func (r *RegisterRstcrType) SetExtevnt9(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldExtevnt9Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldExtevnt9Mask)
	}
}

const (
	RegisterRstcrFieldExtevnt10Shift = 18
	RegisterRstcrFieldExtevnt10Mask  = 0x40000
)

// GetExtevnt10 External Event 10
func (r *RegisterRstcrType) GetExtevnt10() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldExtevnt10Mask) != 0
}

// SetExtevnt10 External Event 10
func (r *RegisterRstcrType) SetExtevnt10(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldExtevnt10Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldExtevnt10Mask)
	}
}

const (
	RegisterRstcrFieldTimacmp1Shift = 19
	RegisterRstcrFieldTimacmp1Mask  = 0x80000
)

// GetTimacmp1 Timer A Compare 1
func (r *RegisterRstcrType) GetTimacmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldTimacmp1Mask) != 0
}

// SetTimacmp1 Timer A Compare 1
func (r *RegisterRstcrType) SetTimacmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldTimacmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldTimacmp1Mask)
	}
}

const (
	RegisterRstcrFieldTimacmp2Shift = 20
	RegisterRstcrFieldTimacmp2Mask  = 0x100000
)

// GetTimacmp2 Timer A Compare 2
func (r *RegisterRstcrType) GetTimacmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldTimacmp2Mask) != 0
}

// SetTimacmp2 Timer A Compare 2
func (r *RegisterRstcrType) SetTimacmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldTimacmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldTimacmp2Mask)
	}
}

const (
	RegisterRstcrFieldTimacmp4Shift = 21
	RegisterRstcrFieldTimacmp4Mask  = 0x200000
)

// GetTimacmp4 Timer A Compare 4
func (r *RegisterRstcrType) GetTimacmp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldTimacmp4Mask) != 0
}

// SetTimacmp4 Timer A Compare 4
func (r *RegisterRstcrType) SetTimacmp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldTimacmp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldTimacmp4Mask)
	}
}

const (
	RegisterRstcrFieldTimbcmp1Shift = 22
	RegisterRstcrFieldTimbcmp1Mask  = 0x400000
)

// GetTimbcmp1 Timer B Compare 1
func (r *RegisterRstcrType) GetTimbcmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldTimbcmp1Mask) != 0
}

// SetTimbcmp1 Timer B Compare 1
func (r *RegisterRstcrType) SetTimbcmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldTimbcmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldTimbcmp1Mask)
	}
}

const (
	RegisterRstcrFieldTimbcmp2Shift = 23
	RegisterRstcrFieldTimbcmp2Mask  = 0x800000
)

// GetTimbcmp2 Timer B Compare 2
func (r *RegisterRstcrType) GetTimbcmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldTimbcmp2Mask) != 0
}

// SetTimbcmp2 Timer B Compare 2
func (r *RegisterRstcrType) SetTimbcmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldTimbcmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldTimbcmp2Mask)
	}
}

const (
	RegisterRstcrFieldTimbcmp4Shift = 24
	RegisterRstcrFieldTimbcmp4Mask  = 0x1000000
)

// GetTimbcmp4 Timer B Compare 4
func (r *RegisterRstcrType) GetTimbcmp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldTimbcmp4Mask) != 0
}

// SetTimbcmp4 Timer B Compare 4
func (r *RegisterRstcrType) SetTimbcmp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldTimbcmp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldTimbcmp4Mask)
	}
}

const (
	RegisterRstcrFieldTimdcmp1Shift = 25
	RegisterRstcrFieldTimdcmp1Mask  = 0x2000000
)

// GetTimdcmp1 Timer D Compare 1
func (r *RegisterRstcrType) GetTimdcmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldTimdcmp1Mask) != 0
}

// SetTimdcmp1 Timer D Compare 1
func (r *RegisterRstcrType) SetTimdcmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldTimdcmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldTimdcmp1Mask)
	}
}

const (
	RegisterRstcrFieldTimdcmp2Shift = 26
	RegisterRstcrFieldTimdcmp2Mask  = 0x4000000
)

// GetTimdcmp2 Timer D Compare 2
func (r *RegisterRstcrType) GetTimdcmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldTimdcmp2Mask) != 0
}

// SetTimdcmp2 Timer D Compare 2
func (r *RegisterRstcrType) SetTimdcmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldTimdcmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldTimdcmp2Mask)
	}
}

const (
	RegisterRstcrFieldTimdcmp4Shift = 27
	RegisterRstcrFieldTimdcmp4Mask  = 0x8000000
)

// GetTimdcmp4 Timer D Compare 4
func (r *RegisterRstcrType) GetTimdcmp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldTimdcmp4Mask) != 0
}

// SetTimdcmp4 Timer D Compare 4
func (r *RegisterRstcrType) SetTimdcmp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldTimdcmp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldTimdcmp4Mask)
	}
}

const (
	RegisterRstcrFieldTimecmp1Shift = 28
	RegisterRstcrFieldTimecmp1Mask  = 0x10000000
)

// GetTimecmp1 Timer E Compare 1
func (r *RegisterRstcrType) GetTimecmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldTimecmp1Mask) != 0
}

// SetTimecmp1 Timer E Compare 1
func (r *RegisterRstcrType) SetTimecmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldTimecmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldTimecmp1Mask)
	}
}

const (
	RegisterRstcrFieldTimecmp2Shift = 29
	RegisterRstcrFieldTimecmp2Mask  = 0x20000000
)

// GetTimecmp2 Timer E Compare 2
func (r *RegisterRstcrType) GetTimecmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldTimecmp2Mask) != 0
}

// SetTimecmp2 Timer E Compare 2
func (r *RegisterRstcrType) SetTimecmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldTimecmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldTimecmp2Mask)
	}
}

const (
	RegisterRstcrFieldTimecmp4Shift = 30
	RegisterRstcrFieldTimecmp4Mask  = 0x40000000
)

// GetTimecmp4 Timer E Compare 4
func (r *RegisterRstcrType) GetTimecmp4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRstcrFieldTimecmp4Mask) != 0
}

// SetTimecmp4 Timer E Compare 4
func (r *RegisterRstcrType) SetTimecmp4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRstcrFieldTimecmp4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRstcrFieldTimecmp4Mask)
	}
}

// RegisterChpcrType Timerx Chopper Register
type RegisterChpcrType uint32

func (r *RegisterChpcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterChpcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterChpcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterChpcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterChpcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterChpcrFieldChpfrqShift = 0
	RegisterChpcrFieldChpfrqMask  = 0xf
)

// GetChpfrq Timerx carrier frequency value
func (r *RegisterChpcrType) GetChpfrq() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChpcrFieldChpfrqMask) >> RegisterChpcrFieldChpfrqShift)
}

// SetChpfrq Timerx carrier frequency value
func (r *RegisterChpcrType) SetChpfrq(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChpcrFieldChpfrqMask)|(uint32(value)<<RegisterChpcrFieldChpfrqShift))
}

const (
	RegisterChpcrFieldChpdtyShift = 4
	RegisterChpcrFieldChpdtyMask  = 0x70
)

// GetChpdty Timerx chopper duty cycle value
func (r *RegisterChpcrType) GetChpdty() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChpcrFieldChpdtyMask) >> RegisterChpcrFieldChpdtyShift)
}

// SetChpdty Timerx chopper duty cycle value
func (r *RegisterChpcrType) SetChpdty(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChpcrFieldChpdtyMask)|(uint32(value)<<RegisterChpcrFieldChpdtyShift))
}

const (
	RegisterChpcrFieldStrtpwShift = 7
	RegisterChpcrFieldStrtpwMask  = 0x780
)

// GetStrtpw STRTPW
func (r *RegisterChpcrType) GetStrtpw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterChpcrFieldStrtpwMask) >> RegisterChpcrFieldStrtpwShift)
}

// SetStrtpw STRTPW
func (r *RegisterChpcrType) SetStrtpw(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterChpcrFieldStrtpwMask)|(uint32(value)<<RegisterChpcrFieldStrtpwShift))
}

// RegisterCpt1ccrType Timerx Capture 2 Control Register
type RegisterCpt1ccrType uint32

func (r *RegisterCpt1ccrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpt1ccrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpt1ccrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpt1ccrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpt1ccrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpt1ccrFieldSwcptShift = 0
	RegisterCpt1ccrFieldSwcptMask  = 0x1
)

// GetSwcpt Software Capture
func (r *RegisterCpt1ccrType) GetSwcpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldSwcptMask) != 0
}

// SetSwcpt Software Capture
func (r *RegisterCpt1ccrType) SetSwcpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldSwcptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldSwcptMask)
	}
}

const (
	RegisterCpt1ccrFieldUdpcptShift = 1
	RegisterCpt1ccrFieldUdpcptMask  = 0x2
)

// GetUdpcpt Update Capture
func (r *RegisterCpt1ccrType) GetUdpcpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldUdpcptMask) != 0
}

// SetUdpcpt Update Capture
func (r *RegisterCpt1ccrType) SetUdpcpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldUdpcptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldUdpcptMask)
	}
}

const (
	RegisterCpt1ccrFieldExev1cptShift = 2
	RegisterCpt1ccrFieldExev1cptMask  = 0x4
)

// GetExev1cpt External Event 1 Capture
func (r *RegisterCpt1ccrType) GetExev1cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldExev1cptMask) != 0
}

// SetExev1cpt External Event 1 Capture
func (r *RegisterCpt1ccrType) SetExev1cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldExev1cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldExev1cptMask)
	}
}

const (
	RegisterCpt1ccrFieldExev2cptShift = 3
	RegisterCpt1ccrFieldExev2cptMask  = 0x8
)

// GetExev2cpt External Event 2 Capture
func (r *RegisterCpt1ccrType) GetExev2cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldExev2cptMask) != 0
}

// SetExev2cpt External Event 2 Capture
func (r *RegisterCpt1ccrType) SetExev2cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldExev2cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldExev2cptMask)
	}
}

const (
	RegisterCpt1ccrFieldExev3cptShift = 4
	RegisterCpt1ccrFieldExev3cptMask  = 0x10
)

// GetExev3cpt External Event 3 Capture
func (r *RegisterCpt1ccrType) GetExev3cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldExev3cptMask) != 0
}

// SetExev3cpt External Event 3 Capture
func (r *RegisterCpt1ccrType) SetExev3cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldExev3cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldExev3cptMask)
	}
}

const (
	RegisterCpt1ccrFieldExev4cptShift = 5
	RegisterCpt1ccrFieldExev4cptMask  = 0x20
)

// GetExev4cpt External Event 4 Capture
func (r *RegisterCpt1ccrType) GetExev4cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldExev4cptMask) != 0
}

// SetExev4cpt External Event 4 Capture
func (r *RegisterCpt1ccrType) SetExev4cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldExev4cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldExev4cptMask)
	}
}

const (
	RegisterCpt1ccrFieldExev5cptShift = 6
	RegisterCpt1ccrFieldExev5cptMask  = 0x40
)

// GetExev5cpt External Event 5 Capture
func (r *RegisterCpt1ccrType) GetExev5cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldExev5cptMask) != 0
}

// SetExev5cpt External Event 5 Capture
func (r *RegisterCpt1ccrType) SetExev5cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldExev5cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldExev5cptMask)
	}
}

const (
	RegisterCpt1ccrFieldExev6cptShift = 7
	RegisterCpt1ccrFieldExev6cptMask  = 0x80
)

// GetExev6cpt External Event 6 Capture
func (r *RegisterCpt1ccrType) GetExev6cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldExev6cptMask) != 0
}

// SetExev6cpt External Event 6 Capture
func (r *RegisterCpt1ccrType) SetExev6cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldExev6cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldExev6cptMask)
	}
}

const (
	RegisterCpt1ccrFieldExev7cptShift = 8
	RegisterCpt1ccrFieldExev7cptMask  = 0x100
)

// GetExev7cpt External Event 7 Capture
func (r *RegisterCpt1ccrType) GetExev7cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldExev7cptMask) != 0
}

// SetExev7cpt External Event 7 Capture
func (r *RegisterCpt1ccrType) SetExev7cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldExev7cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldExev7cptMask)
	}
}

const (
	RegisterCpt1ccrFieldExev8cptShift = 9
	RegisterCpt1ccrFieldExev8cptMask  = 0x200
)

// GetExev8cpt External Event 8 Capture
func (r *RegisterCpt1ccrType) GetExev8cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldExev8cptMask) != 0
}

// SetExev8cpt External Event 8 Capture
func (r *RegisterCpt1ccrType) SetExev8cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldExev8cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldExev8cptMask)
	}
}

const (
	RegisterCpt1ccrFieldExev9cptShift = 10
	RegisterCpt1ccrFieldExev9cptMask  = 0x400
)

// GetExev9cpt External Event 9 Capture
func (r *RegisterCpt1ccrType) GetExev9cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldExev9cptMask) != 0
}

// SetExev9cpt External Event 9 Capture
func (r *RegisterCpt1ccrType) SetExev9cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldExev9cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldExev9cptMask)
	}
}

const (
	RegisterCpt1ccrFieldExev10cptShift = 11
	RegisterCpt1ccrFieldExev10cptMask  = 0x800
)

// GetExev10cpt External Event 10 Capture
func (r *RegisterCpt1ccrType) GetExev10cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldExev10cptMask) != 0
}

// SetExev10cpt External Event 10 Capture
func (r *RegisterCpt1ccrType) SetExev10cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldExev10cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldExev10cptMask)
	}
}

const (
	RegisterCpt1ccrFieldTa1setShift = 12
	RegisterCpt1ccrFieldTa1setMask  = 0x1000
)

// GetTa1set Timer A output 1 Set
func (r *RegisterCpt1ccrType) GetTa1set() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldTa1setMask) != 0
}

// SetTa1set Timer A output 1 Set
func (r *RegisterCpt1ccrType) SetTa1set(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldTa1setMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldTa1setMask)
	}
}

const (
	RegisterCpt1ccrFieldTa1rstShift = 13
	RegisterCpt1ccrFieldTa1rstMask  = 0x2000
)

// GetTa1rst Timer A output 1 Reset
func (r *RegisterCpt1ccrType) GetTa1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldTa1rstMask) != 0
}

// SetTa1rst Timer A output 1 Reset
func (r *RegisterCpt1ccrType) SetTa1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldTa1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldTa1rstMask)
	}
}

const (
	RegisterCpt1ccrFieldTacmp1Shift = 14
	RegisterCpt1ccrFieldTacmp1Mask  = 0x4000
)

// GetTacmp1 Timer A Compare 1
func (r *RegisterCpt1ccrType) GetTacmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldTacmp1Mask) != 0
}

// SetTacmp1 Timer A Compare 1
func (r *RegisterCpt1ccrType) SetTacmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldTacmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldTacmp1Mask)
	}
}

const (
	RegisterCpt1ccrFieldTacmp2Shift = 15
	RegisterCpt1ccrFieldTacmp2Mask  = 0x8000
)

// GetTacmp2 Timer A Compare 2
func (r *RegisterCpt1ccrType) GetTacmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldTacmp2Mask) != 0
}

// SetTacmp2 Timer A Compare 2
func (r *RegisterCpt1ccrType) SetTacmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldTacmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldTacmp2Mask)
	}
}

const (
	RegisterCpt1ccrFieldTb1setShift = 16
	RegisterCpt1ccrFieldTb1setMask  = 0x10000
)

// GetTb1set Timer B output 1 Set
func (r *RegisterCpt1ccrType) GetTb1set() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldTb1setMask) != 0
}

// SetTb1set Timer B output 1 Set
func (r *RegisterCpt1ccrType) SetTb1set(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldTb1setMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldTb1setMask)
	}
}

const (
	RegisterCpt1ccrFieldTb1rstShift = 17
	RegisterCpt1ccrFieldTb1rstMask  = 0x20000
)

// GetTb1rst Timer B output 1 Reset
func (r *RegisterCpt1ccrType) GetTb1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldTb1rstMask) != 0
}

// SetTb1rst Timer B output 1 Reset
func (r *RegisterCpt1ccrType) SetTb1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldTb1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldTb1rstMask)
	}
}

const (
	RegisterCpt1ccrFieldTbcmp1Shift = 18
	RegisterCpt1ccrFieldTbcmp1Mask  = 0x40000
)

// GetTbcmp1 Timer B Compare 1
func (r *RegisterCpt1ccrType) GetTbcmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldTbcmp1Mask) != 0
}

// SetTbcmp1 Timer B Compare 1
func (r *RegisterCpt1ccrType) SetTbcmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldTbcmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldTbcmp1Mask)
	}
}

const (
	RegisterCpt1ccrFieldTbcmp2Shift = 19
	RegisterCpt1ccrFieldTbcmp2Mask  = 0x80000
)

// GetTbcmp2 Timer B Compare 2
func (r *RegisterCpt1ccrType) GetTbcmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldTbcmp2Mask) != 0
}

// SetTbcmp2 Timer B Compare 2
func (r *RegisterCpt1ccrType) SetTbcmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldTbcmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldTbcmp2Mask)
	}
}

const (
	RegisterCpt1ccrFieldTd1setShift = 24
	RegisterCpt1ccrFieldTd1setMask  = 0x1000000
)

// GetTd1set Timer D output 1 Set
func (r *RegisterCpt1ccrType) GetTd1set() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldTd1setMask) != 0
}

// SetTd1set Timer D output 1 Set
func (r *RegisterCpt1ccrType) SetTd1set(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldTd1setMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldTd1setMask)
	}
}

const (
	RegisterCpt1ccrFieldTd1rstShift = 25
	RegisterCpt1ccrFieldTd1rstMask  = 0x2000000
)

// GetTd1rst Timer D output 1 Reset
func (r *RegisterCpt1ccrType) GetTd1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldTd1rstMask) != 0
}

// SetTd1rst Timer D output 1 Reset
func (r *RegisterCpt1ccrType) SetTd1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldTd1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldTd1rstMask)
	}
}

const (
	RegisterCpt1ccrFieldTdcmp1Shift = 26
	RegisterCpt1ccrFieldTdcmp1Mask  = 0x4000000
)

// GetTdcmp1 Timer D Compare 1
func (r *RegisterCpt1ccrType) GetTdcmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldTdcmp1Mask) != 0
}

// SetTdcmp1 Timer D Compare 1
func (r *RegisterCpt1ccrType) SetTdcmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldTdcmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldTdcmp1Mask)
	}
}

const (
	RegisterCpt1ccrFieldTdcmp2Shift = 27
	RegisterCpt1ccrFieldTdcmp2Mask  = 0x8000000
)

// GetTdcmp2 Timer D Compare 2
func (r *RegisterCpt1ccrType) GetTdcmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldTdcmp2Mask) != 0
}

// SetTdcmp2 Timer D Compare 2
func (r *RegisterCpt1ccrType) SetTdcmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldTdcmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldTdcmp2Mask)
	}
}

const (
	RegisterCpt1ccrFieldTe1setShift = 28
	RegisterCpt1ccrFieldTe1setMask  = 0x10000000
)

// GetTe1set Timer E output 1 Set
func (r *RegisterCpt1ccrType) GetTe1set() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldTe1setMask) != 0
}

// SetTe1set Timer E output 1 Set
func (r *RegisterCpt1ccrType) SetTe1set(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldTe1setMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldTe1setMask)
	}
}

const (
	RegisterCpt1ccrFieldTe1rstShift = 29
	RegisterCpt1ccrFieldTe1rstMask  = 0x20000000
)

// GetTe1rst Timer E output 1 Reset
func (r *RegisterCpt1ccrType) GetTe1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldTe1rstMask) != 0
}

// SetTe1rst Timer E output 1 Reset
func (r *RegisterCpt1ccrType) SetTe1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldTe1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldTe1rstMask)
	}
}

const (
	RegisterCpt1ccrFieldTecmp1Shift = 30
	RegisterCpt1ccrFieldTecmp1Mask  = 0x40000000
)

// GetTecmp1 Timer E Compare 1
func (r *RegisterCpt1ccrType) GetTecmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldTecmp1Mask) != 0
}

// SetTecmp1 Timer E Compare 1
func (r *RegisterCpt1ccrType) SetTecmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldTecmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldTecmp1Mask)
	}
}

const (
	RegisterCpt1ccrFieldTecmp2Shift = 31
	RegisterCpt1ccrFieldTecmp2Mask  = 0x80000000
)

// GetTecmp2 Timer E Compare 2
func (r *RegisterCpt1ccrType) GetTecmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt1ccrFieldTecmp2Mask) != 0
}

// SetTecmp2 Timer E Compare 2
func (r *RegisterCpt1ccrType) SetTecmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt1ccrFieldTecmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt1ccrFieldTecmp2Mask)
	}
}

// RegisterCpt2ccrType CPT2xCR
type RegisterCpt2ccrType uint32

func (r *RegisterCpt2ccrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCpt2ccrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCpt2ccrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCpt2ccrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCpt2ccrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCpt2ccrFieldSwcptShift = 0
	RegisterCpt2ccrFieldSwcptMask  = 0x1
)

// GetSwcpt Software Capture
func (r *RegisterCpt2ccrType) GetSwcpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldSwcptMask) != 0
}

// SetSwcpt Software Capture
func (r *RegisterCpt2ccrType) SetSwcpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldSwcptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldSwcptMask)
	}
}

const (
	RegisterCpt2ccrFieldUdpcptShift = 1
	RegisterCpt2ccrFieldUdpcptMask  = 0x2
)

// GetUdpcpt Update Capture
func (r *RegisterCpt2ccrType) GetUdpcpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldUdpcptMask) != 0
}

// SetUdpcpt Update Capture
func (r *RegisterCpt2ccrType) SetUdpcpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldUdpcptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldUdpcptMask)
	}
}

const (
	RegisterCpt2ccrFieldExev1cptShift = 2
	RegisterCpt2ccrFieldExev1cptMask  = 0x4
)

// GetExev1cpt External Event 1 Capture
func (r *RegisterCpt2ccrType) GetExev1cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldExev1cptMask) != 0
}

// SetExev1cpt External Event 1 Capture
func (r *RegisterCpt2ccrType) SetExev1cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldExev1cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldExev1cptMask)
	}
}

const (
	RegisterCpt2ccrFieldExev2cptShift = 3
	RegisterCpt2ccrFieldExev2cptMask  = 0x8
)

// GetExev2cpt External Event 2 Capture
func (r *RegisterCpt2ccrType) GetExev2cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldExev2cptMask) != 0
}

// SetExev2cpt External Event 2 Capture
func (r *RegisterCpt2ccrType) SetExev2cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldExev2cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldExev2cptMask)
	}
}

const (
	RegisterCpt2ccrFieldExev3cptShift = 4
	RegisterCpt2ccrFieldExev3cptMask  = 0x10
)

// GetExev3cpt External Event 3 Capture
func (r *RegisterCpt2ccrType) GetExev3cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldExev3cptMask) != 0
}

// SetExev3cpt External Event 3 Capture
func (r *RegisterCpt2ccrType) SetExev3cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldExev3cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldExev3cptMask)
	}
}

const (
	RegisterCpt2ccrFieldExev4cptShift = 5
	RegisterCpt2ccrFieldExev4cptMask  = 0x20
)

// GetExev4cpt External Event 4 Capture
func (r *RegisterCpt2ccrType) GetExev4cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldExev4cptMask) != 0
}

// SetExev4cpt External Event 4 Capture
func (r *RegisterCpt2ccrType) SetExev4cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldExev4cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldExev4cptMask)
	}
}

const (
	RegisterCpt2ccrFieldExev5cptShift = 6
	RegisterCpt2ccrFieldExev5cptMask  = 0x40
)

// GetExev5cpt External Event 5 Capture
func (r *RegisterCpt2ccrType) GetExev5cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldExev5cptMask) != 0
}

// SetExev5cpt External Event 5 Capture
func (r *RegisterCpt2ccrType) SetExev5cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldExev5cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldExev5cptMask)
	}
}

const (
	RegisterCpt2ccrFieldExev6cptShift = 7
	RegisterCpt2ccrFieldExev6cptMask  = 0x80
)

// GetExev6cpt External Event 6 Capture
func (r *RegisterCpt2ccrType) GetExev6cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldExev6cptMask) != 0
}

// SetExev6cpt External Event 6 Capture
func (r *RegisterCpt2ccrType) SetExev6cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldExev6cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldExev6cptMask)
	}
}

const (
	RegisterCpt2ccrFieldExev7cptShift = 8
	RegisterCpt2ccrFieldExev7cptMask  = 0x100
)

// GetExev7cpt External Event 7 Capture
func (r *RegisterCpt2ccrType) GetExev7cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldExev7cptMask) != 0
}

// SetExev7cpt External Event 7 Capture
func (r *RegisterCpt2ccrType) SetExev7cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldExev7cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldExev7cptMask)
	}
}

const (
	RegisterCpt2ccrFieldExev8cptShift = 9
	RegisterCpt2ccrFieldExev8cptMask  = 0x200
)

// GetExev8cpt External Event 8 Capture
func (r *RegisterCpt2ccrType) GetExev8cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldExev8cptMask) != 0
}

// SetExev8cpt External Event 8 Capture
func (r *RegisterCpt2ccrType) SetExev8cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldExev8cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldExev8cptMask)
	}
}

const (
	RegisterCpt2ccrFieldExev9cptShift = 10
	RegisterCpt2ccrFieldExev9cptMask  = 0x400
)

// GetExev9cpt External Event 9 Capture
func (r *RegisterCpt2ccrType) GetExev9cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldExev9cptMask) != 0
}

// SetExev9cpt External Event 9 Capture
func (r *RegisterCpt2ccrType) SetExev9cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldExev9cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldExev9cptMask)
	}
}

const (
	RegisterCpt2ccrFieldExev10cptShift = 11
	RegisterCpt2ccrFieldExev10cptMask  = 0x800
)

// GetExev10cpt External Event 10 Capture
func (r *RegisterCpt2ccrType) GetExev10cpt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldExev10cptMask) != 0
}

// SetExev10cpt External Event 10 Capture
func (r *RegisterCpt2ccrType) SetExev10cpt(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldExev10cptMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldExev10cptMask)
	}
}

const (
	RegisterCpt2ccrFieldTa1setShift = 12
	RegisterCpt2ccrFieldTa1setMask  = 0x1000
)

// GetTa1set Timer A output 1 Set
func (r *RegisterCpt2ccrType) GetTa1set() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldTa1setMask) != 0
}

// SetTa1set Timer A output 1 Set
func (r *RegisterCpt2ccrType) SetTa1set(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldTa1setMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldTa1setMask)
	}
}

const (
	RegisterCpt2ccrFieldTa1rstShift = 13
	RegisterCpt2ccrFieldTa1rstMask  = 0x2000
)

// GetTa1rst Timer A output 1 Reset
func (r *RegisterCpt2ccrType) GetTa1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldTa1rstMask) != 0
}

// SetTa1rst Timer A output 1 Reset
func (r *RegisterCpt2ccrType) SetTa1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldTa1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldTa1rstMask)
	}
}

const (
	RegisterCpt2ccrFieldTacmp1Shift = 14
	RegisterCpt2ccrFieldTacmp1Mask  = 0x4000
)

// GetTacmp1 Timer A Compare 1
func (r *RegisterCpt2ccrType) GetTacmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldTacmp1Mask) != 0
}

// SetTacmp1 Timer A Compare 1
func (r *RegisterCpt2ccrType) SetTacmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldTacmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldTacmp1Mask)
	}
}

const (
	RegisterCpt2ccrFieldTacmp2Shift = 15
	RegisterCpt2ccrFieldTacmp2Mask  = 0x8000
)

// GetTacmp2 Timer A Compare 2
func (r *RegisterCpt2ccrType) GetTacmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldTacmp2Mask) != 0
}

// SetTacmp2 Timer A Compare 2
func (r *RegisterCpt2ccrType) SetTacmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldTacmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldTacmp2Mask)
	}
}

const (
	RegisterCpt2ccrFieldTb1setShift = 16
	RegisterCpt2ccrFieldTb1setMask  = 0x10000
)

// GetTb1set Timer B output 1 Set
func (r *RegisterCpt2ccrType) GetTb1set() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldTb1setMask) != 0
}

// SetTb1set Timer B output 1 Set
func (r *RegisterCpt2ccrType) SetTb1set(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldTb1setMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldTb1setMask)
	}
}

const (
	RegisterCpt2ccrFieldTb1rstShift = 17
	RegisterCpt2ccrFieldTb1rstMask  = 0x20000
)

// GetTb1rst Timer B output 1 Reset
func (r *RegisterCpt2ccrType) GetTb1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldTb1rstMask) != 0
}

// SetTb1rst Timer B output 1 Reset
func (r *RegisterCpt2ccrType) SetTb1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldTb1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldTb1rstMask)
	}
}

const (
	RegisterCpt2ccrFieldTbcmp1Shift = 18
	RegisterCpt2ccrFieldTbcmp1Mask  = 0x40000
)

// GetTbcmp1 Timer B Compare 1
func (r *RegisterCpt2ccrType) GetTbcmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldTbcmp1Mask) != 0
}

// SetTbcmp1 Timer B Compare 1
func (r *RegisterCpt2ccrType) SetTbcmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldTbcmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldTbcmp1Mask)
	}
}

const (
	RegisterCpt2ccrFieldTbcmp2Shift = 19
	RegisterCpt2ccrFieldTbcmp2Mask  = 0x80000
)

// GetTbcmp2 Timer B Compare 2
func (r *RegisterCpt2ccrType) GetTbcmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldTbcmp2Mask) != 0
}

// SetTbcmp2 Timer B Compare 2
func (r *RegisterCpt2ccrType) SetTbcmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldTbcmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldTbcmp2Mask)
	}
}

const (
	RegisterCpt2ccrFieldTd1setShift = 24
	RegisterCpt2ccrFieldTd1setMask  = 0x1000000
)

// GetTd1set Timer D output 1 Set
func (r *RegisterCpt2ccrType) GetTd1set() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldTd1setMask) != 0
}

// SetTd1set Timer D output 1 Set
func (r *RegisterCpt2ccrType) SetTd1set(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldTd1setMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldTd1setMask)
	}
}

const (
	RegisterCpt2ccrFieldTd1rstShift = 25
	RegisterCpt2ccrFieldTd1rstMask  = 0x2000000
)

// GetTd1rst Timer D output 1 Reset
func (r *RegisterCpt2ccrType) GetTd1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldTd1rstMask) != 0
}

// SetTd1rst Timer D output 1 Reset
func (r *RegisterCpt2ccrType) SetTd1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldTd1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldTd1rstMask)
	}
}

const (
	RegisterCpt2ccrFieldTdcmp1Shift = 26
	RegisterCpt2ccrFieldTdcmp1Mask  = 0x4000000
)

// GetTdcmp1 Timer D Compare 1
func (r *RegisterCpt2ccrType) GetTdcmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldTdcmp1Mask) != 0
}

// SetTdcmp1 Timer D Compare 1
func (r *RegisterCpt2ccrType) SetTdcmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldTdcmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldTdcmp1Mask)
	}
}

const (
	RegisterCpt2ccrFieldTdcmp2Shift = 27
	RegisterCpt2ccrFieldTdcmp2Mask  = 0x8000000
)

// GetTdcmp2 Timer D Compare 2
func (r *RegisterCpt2ccrType) GetTdcmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldTdcmp2Mask) != 0
}

// SetTdcmp2 Timer D Compare 2
func (r *RegisterCpt2ccrType) SetTdcmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldTdcmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldTdcmp2Mask)
	}
}

const (
	RegisterCpt2ccrFieldTe1setShift = 28
	RegisterCpt2ccrFieldTe1setMask  = 0x10000000
)

// GetTe1set Timer E output 1 Set
func (r *RegisterCpt2ccrType) GetTe1set() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldTe1setMask) != 0
}

// SetTe1set Timer E output 1 Set
func (r *RegisterCpt2ccrType) SetTe1set(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldTe1setMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldTe1setMask)
	}
}

const (
	RegisterCpt2ccrFieldTe1rstShift = 29
	RegisterCpt2ccrFieldTe1rstMask  = 0x20000000
)

// GetTe1rst Timer E output 1 Reset
func (r *RegisterCpt2ccrType) GetTe1rst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldTe1rstMask) != 0
}

// SetTe1rst Timer E output 1 Reset
func (r *RegisterCpt2ccrType) SetTe1rst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldTe1rstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldTe1rstMask)
	}
}

const (
	RegisterCpt2ccrFieldTecmp1Shift = 30
	RegisterCpt2ccrFieldTecmp1Mask  = 0x40000000
)

// GetTecmp1 Timer E Compare 1
func (r *RegisterCpt2ccrType) GetTecmp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldTecmp1Mask) != 0
}

// SetTecmp1 Timer E Compare 1
func (r *RegisterCpt2ccrType) SetTecmp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldTecmp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldTecmp1Mask)
	}
}

const (
	RegisterCpt2ccrFieldTecmp2Shift = 31
	RegisterCpt2ccrFieldTecmp2Mask  = 0x80000000
)

// GetTecmp2 Timer E Compare 2
func (r *RegisterCpt2ccrType) GetTecmp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCpt2ccrFieldTecmp2Mask) != 0
}

// SetTecmp2 Timer E Compare 2
func (r *RegisterCpt2ccrType) SetTecmp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCpt2ccrFieldTecmp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCpt2ccrFieldTecmp2Mask)
	}
}

// RegisterOutcrType Timerx Output Register
type RegisterOutcrType uint32

func (r *RegisterOutcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterOutcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterOutcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterOutcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterOutcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterOutcrFieldPol1Shift = 1
	RegisterOutcrFieldPol1Mask  = 0x2
)

// GetPol1 Output 1 polarity
func (r *RegisterOutcrType) GetPol1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcrFieldPol1Mask) != 0
}

// SetPol1 Output 1 polarity
func (r *RegisterOutcrType) SetPol1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcrFieldPol1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcrFieldPol1Mask)
	}
}

const (
	RegisterOutcrFieldIdlem1Shift = 2
	RegisterOutcrFieldIdlem1Mask  = 0x4
)

// GetIdlem1 Output 1 Idle mode
func (r *RegisterOutcrType) GetIdlem1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcrFieldIdlem1Mask) != 0
}

// SetIdlem1 Output 1 Idle mode
func (r *RegisterOutcrType) SetIdlem1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcrFieldIdlem1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcrFieldIdlem1Mask)
	}
}

const (
	RegisterOutcrFieldIdles1Shift = 3
	RegisterOutcrFieldIdles1Mask  = 0x8
)

// GetIdles1 Output 1 Idle State
func (r *RegisterOutcrType) GetIdles1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcrFieldIdles1Mask) != 0
}

// SetIdles1 Output 1 Idle State
func (r *RegisterOutcrType) SetIdles1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcrFieldIdles1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcrFieldIdles1Mask)
	}
}

const (
	RegisterOutcrFieldFault1Shift = 4
	RegisterOutcrFieldFault1Mask  = 0x30
)

// GetFault1 Output 1 Fault state
func (r *RegisterOutcrType) GetFault1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutcrFieldFault1Mask) >> RegisterOutcrFieldFault1Shift)
}

// SetFault1 Output 1 Fault state
func (r *RegisterOutcrType) SetFault1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutcrFieldFault1Mask)|(uint32(value)<<RegisterOutcrFieldFault1Shift))
}

const (
	RegisterOutcrFieldChp1Shift = 6
	RegisterOutcrFieldChp1Mask  = 0x40
)

// GetChp1 Output 1 Chopper enable
func (r *RegisterOutcrType) GetChp1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcrFieldChp1Mask) != 0
}

// SetChp1 Output 1 Chopper enable
func (r *RegisterOutcrType) SetChp1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcrFieldChp1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcrFieldChp1Mask)
	}
}

const (
	RegisterOutcrFieldDidl1Shift = 7
	RegisterOutcrFieldDidl1Mask  = 0x80
)

// GetDidl1 Output 1 Deadtime upon burst mode Idle entry
func (r *RegisterOutcrType) GetDidl1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcrFieldDidl1Mask) != 0
}

// SetDidl1 Output 1 Deadtime upon burst mode Idle entry
func (r *RegisterOutcrType) SetDidl1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcrFieldDidl1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcrFieldDidl1Mask)
	}
}

const (
	RegisterOutcrFieldDtenShift = 8
	RegisterOutcrFieldDtenMask  = 0x100
)

// GetDten Deadtime enable
func (r *RegisterOutcrType) GetDten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcrFieldDtenMask) != 0
}

// SetDten Deadtime enable
func (r *RegisterOutcrType) SetDten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcrFieldDtenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcrFieldDtenMask)
	}
}

const (
	RegisterOutcrFieldDlyprtenShift = 9
	RegisterOutcrFieldDlyprtenMask  = 0x200
)

// GetDlyprten Delayed Protection Enable
func (r *RegisterOutcrType) GetDlyprten() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcrFieldDlyprtenMask) != 0
}

// SetDlyprten Delayed Protection Enable
func (r *RegisterOutcrType) SetDlyprten(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcrFieldDlyprtenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcrFieldDlyprtenMask)
	}
}

const (
	RegisterOutcrFieldDlyprtShift = 10
	RegisterOutcrFieldDlyprtMask  = 0x1c00
)

// GetDlyprt Delayed Protection
func (r *RegisterOutcrType) GetDlyprt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutcrFieldDlyprtMask) >> RegisterOutcrFieldDlyprtShift)
}

// SetDlyprt Delayed Protection
func (r *RegisterOutcrType) SetDlyprt(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutcrFieldDlyprtMask)|(uint32(value)<<RegisterOutcrFieldDlyprtShift))
}

const (
	RegisterOutcrFieldPol2Shift = 17
	RegisterOutcrFieldPol2Mask  = 0x20000
)

// GetPol2 Output 2 polarity
func (r *RegisterOutcrType) GetPol2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcrFieldPol2Mask) != 0
}

// SetPol2 Output 2 polarity
func (r *RegisterOutcrType) SetPol2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcrFieldPol2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcrFieldPol2Mask)
	}
}

const (
	RegisterOutcrFieldIdlem2Shift = 18
	RegisterOutcrFieldIdlem2Mask  = 0x40000
)

// GetIdlem2 Output 2 Idle mode
func (r *RegisterOutcrType) GetIdlem2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcrFieldIdlem2Mask) != 0
}

// SetIdlem2 Output 2 Idle mode
func (r *RegisterOutcrType) SetIdlem2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcrFieldIdlem2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcrFieldIdlem2Mask)
	}
}

const (
	RegisterOutcrFieldIdles2Shift = 19
	RegisterOutcrFieldIdles2Mask  = 0x80000
)

// GetIdles2 Output 2 Idle State
func (r *RegisterOutcrType) GetIdles2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcrFieldIdles2Mask) != 0
}

// SetIdles2 Output 2 Idle State
func (r *RegisterOutcrType) SetIdles2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcrFieldIdles2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcrFieldIdles2Mask)
	}
}

const (
	RegisterOutcrFieldFault2Shift = 20
	RegisterOutcrFieldFault2Mask  = 0x300000
)

// GetFault2 Output 2 Fault state
func (r *RegisterOutcrType) GetFault2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterOutcrFieldFault2Mask) >> RegisterOutcrFieldFault2Shift)
}

// SetFault2 Output 2 Fault state
func (r *RegisterOutcrType) SetFault2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterOutcrFieldFault2Mask)|(uint32(value)<<RegisterOutcrFieldFault2Shift))
}

const (
	RegisterOutcrFieldChp2Shift = 22
	RegisterOutcrFieldChp2Mask  = 0x400000
)

// GetChp2 Output 2 Chopper enable
func (r *RegisterOutcrType) GetChp2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcrFieldChp2Mask) != 0
}

// SetChp2 Output 2 Chopper enable
func (r *RegisterOutcrType) SetChp2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcrFieldChp2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcrFieldChp2Mask)
	}
}

const (
	RegisterOutcrFieldDidl2Shift = 23
	RegisterOutcrFieldDidl2Mask  = 0x800000
)

// GetDidl2 Output 2 Deadtime upon burst mode Idle entry
func (r *RegisterOutcrType) GetDidl2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterOutcrFieldDidl2Mask) != 0
}

// SetDidl2 Output 2 Deadtime upon burst mode Idle entry
func (r *RegisterOutcrType) SetDidl2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterOutcrFieldDidl2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterOutcrFieldDidl2Mask)
	}
}

// RegisterFltcrType Timerx Fault Register
type RegisterFltcrType uint32

func (r *RegisterFltcrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterFltcrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterFltcrType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterFltcrType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterFltcrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterFltcrFieldFlt1enShift = 0
	RegisterFltcrFieldFlt1enMask  = 0x1
)

// GetFlt1en Fault 1 enable
func (r *RegisterFltcrType) GetFlt1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFltcrFieldFlt1enMask) != 0
}

// SetFlt1en Fault 1 enable
func (r *RegisterFltcrType) SetFlt1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFltcrFieldFlt1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFltcrFieldFlt1enMask)
	}
}

const (
	RegisterFltcrFieldFlt2enShift = 1
	RegisterFltcrFieldFlt2enMask  = 0x2
)

// GetFlt2en Fault 2 enable
func (r *RegisterFltcrType) GetFlt2en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFltcrFieldFlt2enMask) != 0
}

// SetFlt2en Fault 2 enable
func (r *RegisterFltcrType) SetFlt2en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFltcrFieldFlt2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFltcrFieldFlt2enMask)
	}
}

const (
	RegisterFltcrFieldFlt3enShift = 2
	RegisterFltcrFieldFlt3enMask  = 0x4
)

// GetFlt3en Fault 3 enable
func (r *RegisterFltcrType) GetFlt3en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFltcrFieldFlt3enMask) != 0
}

// SetFlt3en Fault 3 enable
func (r *RegisterFltcrType) SetFlt3en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFltcrFieldFlt3enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFltcrFieldFlt3enMask)
	}
}

const (
	RegisterFltcrFieldFlt4enShift = 3
	RegisterFltcrFieldFlt4enMask  = 0x8
)

// GetFlt4en Fault 4 enable
func (r *RegisterFltcrType) GetFlt4en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFltcrFieldFlt4enMask) != 0
}

// SetFlt4en Fault 4 enable
func (r *RegisterFltcrType) SetFlt4en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFltcrFieldFlt4enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFltcrFieldFlt4enMask)
	}
}

const (
	RegisterFltcrFieldFlt5enShift = 4
	RegisterFltcrFieldFlt5enMask  = 0x10
)

// GetFlt5en Fault 5 enable
func (r *RegisterFltcrType) GetFlt5en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFltcrFieldFlt5enMask) != 0
}

// SetFlt5en Fault 5 enable
func (r *RegisterFltcrType) SetFlt5en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFltcrFieldFlt5enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFltcrFieldFlt5enMask)
	}
}

const (
	RegisterFltcrFieldFltlckShift = 31
	RegisterFltcrFieldFltlckMask  = 0x80000000
)

// GetFltlck Fault sources Lock
func (r *RegisterFltcrType) GetFltlck() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterFltcrFieldFltlckMask) != 0
}

// SetFltlck Fault sources Lock
func (r *RegisterFltcrType) SetFltlck(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterFltcrFieldFltlckMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterFltcrFieldFltlckMask)
	}
}
