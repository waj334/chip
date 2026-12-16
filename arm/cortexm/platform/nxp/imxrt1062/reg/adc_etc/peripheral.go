//go:build arm && cortexm && cortexm7 && armv7m && armv7em && thumb && imxrt1062

package adc_etc

import (
	"unsafe"
	"volatile"
)

var (
	AdcEtc = (*_adcEtc)(unsafe.Pointer(uintptr(0x403b0000)))
)

type _adcEtc struct {
	Ctrl          RegisterCtrlType
	Done01irq     RegisterDone01irqType
	Done2errirq   RegisterDone2errirqType
	Dmactrl       RegisterDmactrlType
	Trig0ctrl     RegisterTrig0ctrlType
	Trig0counter  RegisterTrig0counterType
	Trig0chain10  RegisterTrig0chain10Type
	Trig0chain32  RegisterTrig0chain32Type
	Trig0chain54  RegisterTrig0chain54Type
	Trig0chain76  RegisterTrig0chain76Type
	Trig0result10 RegisterTrig0result10Type
	Trig0result32 RegisterTrig0result32Type
	Trig0result54 RegisterTrig0result54Type
	Trig0result76 RegisterTrig0result76Type
	Trig1ctrl     RegisterTrig1ctrlType
	Trig1counter  RegisterTrig1counterType
	Trig1chain10  RegisterTrig1chain10Type
	Trig1chain32  RegisterTrig1chain32Type
	Trig1chain54  RegisterTrig1chain54Type
	Trig1chain76  RegisterTrig1chain76Type
	Trig1result10 RegisterTrig1result10Type
	Trig1result32 RegisterTrig1result32Type
	Trig1result54 RegisterTrig1result54Type
	Trig1result76 RegisterTrig1result76Type
	Trig2ctrl     RegisterTrig2ctrlType
	Trig2counter  RegisterTrig2counterType
	Trig2chain10  RegisterTrig2chain10Type
	Trig2chain32  RegisterTrig2chain32Type
	Trig2chain54  RegisterTrig2chain54Type
	Trig2chain76  RegisterTrig2chain76Type
	Trig2result10 RegisterTrig2result10Type
	Trig2result32 RegisterTrig2result32Type
	Trig2result54 RegisterTrig2result54Type
	Trig2result76 RegisterTrig2result76Type
	Trig3ctrl     RegisterTrig3ctrlType
	Trig3counter  RegisterTrig3counterType
	Trig3chain10  RegisterTrig3chain10Type
	Trig3chain32  RegisterTrig3chain32Type
	Trig3chain54  RegisterTrig3chain54Type
	Trig3chain76  RegisterTrig3chain76Type
	Trig3result10 RegisterTrig3result10Type
	Trig3result32 RegisterTrig3result32Type
	Trig3result54 RegisterTrig3result54Type
	Trig3result76 RegisterTrig3result76Type
	Trig4ctrl     RegisterTrig4ctrlType
	Trig4counter  RegisterTrig4counterType
	Trig4chain10  RegisterTrig4chain10Type
	Trig4chain32  RegisterTrig4chain32Type
	Trig4chain54  RegisterTrig4chain54Type
	Trig4chain76  RegisterTrig4chain76Type
	Trig4result10 RegisterTrig4result10Type
	Trig4result32 RegisterTrig4result32Type
	Trig4result54 RegisterTrig4result54Type
	Trig4result76 RegisterTrig4result76Type
	Trig5ctrl     RegisterTrig5ctrlType
	Trig5counter  RegisterTrig5counterType
	Trig5chain10  RegisterTrig5chain10Type
	Trig5chain32  RegisterTrig5chain32Type
	Trig5chain54  RegisterTrig5chain54Type
	Trig5chain76  RegisterTrig5chain76Type
	Trig5result10 RegisterTrig5result10Type
	Trig5result32 RegisterTrig5result32Type
	Trig5result54 RegisterTrig5result54Type
	Trig5result76 RegisterTrig5result76Type
	Trig6ctrl     RegisterTrig6ctrlType
	Trig6counter  RegisterTrig6counterType
	Trig6chain10  RegisterTrig6chain10Type
	Trig6chain32  RegisterTrig6chain32Type
	Trig6chain54  RegisterTrig6chain54Type
	Trig6chain76  RegisterTrig6chain76Type
	Trig6result10 RegisterTrig6result10Type
	Trig6result32 RegisterTrig6result32Type
	Trig6result54 RegisterTrig6result54Type
	Trig6result76 RegisterTrig6result76Type
	Trig7ctrl     RegisterTrig7ctrlType
	Trig7counter  RegisterTrig7counterType
	Trig7chain10  RegisterTrig7chain10Type
	Trig7chain32  RegisterTrig7chain32Type
	Trig7chain54  RegisterTrig7chain54Type
	Trig7chain76  RegisterTrig7chain76Type
	Trig7result10 RegisterTrig7result10Type
	Trig7result32 RegisterTrig7result32Type
	Trig7result54 RegisterTrig7result54Type
	Trig7result76 RegisterTrig7result76Type
}

// RegisterCtrlType ADC_ETC Global Control Register
type RegisterCtrlType uint32

func (r *RegisterCtrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterCtrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterCtrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterCtrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterCtrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterCtrlFieldTrigenableShift = 0
	RegisterCtrlFieldTrigenableMask  = 0xff
)

// GetTrigenable TRIG enable register
func (r *RegisterCtrlType) GetTrigenable() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldTrigenableMask) >> RegisterCtrlFieldTrigenableShift)
}

// SetTrigenable TRIG enable register
func (r *RegisterCtrlType) SetTrigenable(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldTrigenableMask)|(uint32(value)<<RegisterCtrlFieldTrigenableShift))
}

const (
	RegisterCtrlFieldExt0trigenableShift = 8
	RegisterCtrlFieldExt0trigenableMask  = 0x100
)

// GetExt0trigenable TSC0 TRIG enable register. 1'b1: enable external TSC0 trigger. 1'b0: disable external TSC0 trigger.
func (r *RegisterCtrlType) GetExt0trigenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldExt0trigenableMask) != 0
}

// SetExt0trigenable TSC0 TRIG enable register. 1'b1: enable external TSC0 trigger. 1'b0: disable external TSC0 trigger.
func (r *RegisterCtrlType) SetExt0trigenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldExt0trigenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldExt0trigenableMask)
	}
}

const (
	RegisterCtrlFieldExt0trigpriorityShift = 9
	RegisterCtrlFieldExt0trigpriorityMask  = 0xe00
)

// GetExt0trigpriority External TSC0 trigger priority, 7 is Highest, 0 is lowest .
func (r *RegisterCtrlType) GetExt0trigpriority() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldExt0trigpriorityMask) >> RegisterCtrlFieldExt0trigpriorityShift)
}

// SetExt0trigpriority External TSC0 trigger priority, 7 is Highest, 0 is lowest .
func (r *RegisterCtrlType) SetExt0trigpriority(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldExt0trigpriorityMask)|(uint32(value)<<RegisterCtrlFieldExt0trigpriorityShift))
}

const (
	RegisterCtrlFieldExt1trigenableShift = 12
	RegisterCtrlFieldExt1trigenableMask  = 0x1000
)

// GetExt1trigenable TSC1 TRIG enable register. 1'b1: enable external TSC1 trigger. 1'b0: disable external TSC1 trigger.
func (r *RegisterCtrlType) GetExt1trigenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldExt1trigenableMask) != 0
}

// SetExt1trigenable TSC1 TRIG enable register. 1'b1: enable external TSC1 trigger. 1'b0: disable external TSC1 trigger.
func (r *RegisterCtrlType) SetExt1trigenable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldExt1trigenableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldExt1trigenableMask)
	}
}

const (
	RegisterCtrlFieldExt1trigpriorityShift = 13
	RegisterCtrlFieldExt1trigpriorityMask  = 0xe000
)

// GetExt1trigpriority External TSC1 trigger priority, 7 is Highest, 0 is lowest .
func (r *RegisterCtrlType) GetExt1trigpriority() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldExt1trigpriorityMask) >> RegisterCtrlFieldExt1trigpriorityShift)
}

// SetExt1trigpriority External TSC1 trigger priority, 7 is Highest, 0 is lowest .
func (r *RegisterCtrlType) SetExt1trigpriority(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldExt1trigpriorityMask)|(uint32(value)<<RegisterCtrlFieldExt1trigpriorityShift))
}

const (
	RegisterCtrlFieldPredividerShift = 16
	RegisterCtrlFieldPredividerMask  = 0xff0000
)

// GetPredivider Pre-divider for trig delay and interval .
func (r *RegisterCtrlType) GetPredivider() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldPredividerMask) >> RegisterCtrlFieldPredividerShift)
}

// SetPredivider Pre-divider for trig delay and interval .
func (r *RegisterCtrlType) SetPredivider(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldPredividerMask)|(uint32(value)<<RegisterCtrlFieldPredividerShift))
}

const (
	RegisterCtrlFieldDmamodeselShift = 29
	RegisterCtrlFieldDmamodeselMask  = 0x20000000
)

// GetDmamodesel 1'b0: Trig DMA_REQ with latched signal, REQ will be cleared when ACK and source request cleared
func (r *RegisterCtrlType) GetDmamodesel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldDmamodeselMask) != 0
}

// SetDmamodesel 1'b0: Trig DMA_REQ with latched signal, REQ will be cleared when ACK and source request cleared
func (r *RegisterCtrlType) SetDmamodesel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldDmamodeselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldDmamodeselMask)
	}
}

const (
	RegisterCtrlFieldTscbypassShift = 30
	RegisterCtrlFieldTscbypassMask  = 0x40000000
)

// GetTscbypass 1'b1: TSC is bypassed to ADC2. 1'b0: TSC not bypassed. To use ADC2, this bit should be cleared.
func (r *RegisterCtrlType) GetTscbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldTscbypassMask) != 0
}

// SetTscbypass 1'b1: TSC is bypassed to ADC2. 1'b0: TSC not bypassed. To use ADC2, this bit should be cleared.
func (r *RegisterCtrlType) SetTscbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldTscbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldTscbypassMask)
	}
}

const (
	RegisterCtrlFieldSoftrstShift = 31
	RegisterCtrlFieldSoftrstMask  = 0x80000000
)

// GetSoftrst Software reset, high active. When write 1 ,all logical will be reset.
func (r *RegisterCtrlType) GetSoftrst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterCtrlFieldSoftrstMask) != 0
}

// SetSoftrst Software reset, high active. When write 1 ,all logical will be reset.
func (r *RegisterCtrlType) SetSoftrst(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterCtrlFieldSoftrstMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterCtrlFieldSoftrstMask)
	}
}

// RegisterDone01irqType ETC DONE0 and DONE1 IRQ State Register
type RegisterDone01irqType uint32

func (r *RegisterDone01irqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDone01irqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDone01irqType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDone01irqType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDone01irqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDone01irqFieldTrig0done0Shift = 0
	RegisterDone01irqFieldTrig0done0Mask  = 0x1
)

// GetTrig0done0 TRIG0 done0 interrupt detection
func (r *RegisterDone01irqType) GetTrig0done0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone01irqFieldTrig0done0Mask) != 0
}

// SetTrig0done0 TRIG0 done0 interrupt detection
func (r *RegisterDone01irqType) SetTrig0done0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone01irqFieldTrig0done0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone01irqFieldTrig0done0Mask)
	}
}

const (
	RegisterDone01irqFieldTrig1done0Shift = 1
	RegisterDone01irqFieldTrig1done0Mask  = 0x2
)

// GetTrig1done0 TRIG1 done0 interrupt detection
func (r *RegisterDone01irqType) GetTrig1done0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone01irqFieldTrig1done0Mask) != 0
}

// SetTrig1done0 TRIG1 done0 interrupt detection
func (r *RegisterDone01irqType) SetTrig1done0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone01irqFieldTrig1done0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone01irqFieldTrig1done0Mask)
	}
}

const (
	RegisterDone01irqFieldTrig2done0Shift = 2
	RegisterDone01irqFieldTrig2done0Mask  = 0x4
)

// GetTrig2done0 TRIG2 done0 interrupt detection
func (r *RegisterDone01irqType) GetTrig2done0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone01irqFieldTrig2done0Mask) != 0
}

// SetTrig2done0 TRIG2 done0 interrupt detection
func (r *RegisterDone01irqType) SetTrig2done0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone01irqFieldTrig2done0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone01irqFieldTrig2done0Mask)
	}
}

const (
	RegisterDone01irqFieldTrig3done0Shift = 3
	RegisterDone01irqFieldTrig3done0Mask  = 0x8
)

// GetTrig3done0 TRIG3 done0 interrupt detection
func (r *RegisterDone01irqType) GetTrig3done0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone01irqFieldTrig3done0Mask) != 0
}

// SetTrig3done0 TRIG3 done0 interrupt detection
func (r *RegisterDone01irqType) SetTrig3done0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone01irqFieldTrig3done0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone01irqFieldTrig3done0Mask)
	}
}

const (
	RegisterDone01irqFieldTrig4done0Shift = 4
	RegisterDone01irqFieldTrig4done0Mask  = 0x10
)

// GetTrig4done0 TRIG4 done0 interrupt detection
func (r *RegisterDone01irqType) GetTrig4done0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone01irqFieldTrig4done0Mask) != 0
}

// SetTrig4done0 TRIG4 done0 interrupt detection
func (r *RegisterDone01irqType) SetTrig4done0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone01irqFieldTrig4done0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone01irqFieldTrig4done0Mask)
	}
}

const (
	RegisterDone01irqFieldTrig5done0Shift = 5
	RegisterDone01irqFieldTrig5done0Mask  = 0x20
)

// GetTrig5done0 TRIG5 done0 interrupt detection
func (r *RegisterDone01irqType) GetTrig5done0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone01irqFieldTrig5done0Mask) != 0
}

// SetTrig5done0 TRIG5 done0 interrupt detection
func (r *RegisterDone01irqType) SetTrig5done0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone01irqFieldTrig5done0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone01irqFieldTrig5done0Mask)
	}
}

const (
	RegisterDone01irqFieldTrig6done0Shift = 6
	RegisterDone01irqFieldTrig6done0Mask  = 0x40
)

// GetTrig6done0 TRIG6 done0 interrupt detection
func (r *RegisterDone01irqType) GetTrig6done0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone01irqFieldTrig6done0Mask) != 0
}

// SetTrig6done0 TRIG6 done0 interrupt detection
func (r *RegisterDone01irqType) SetTrig6done0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone01irqFieldTrig6done0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone01irqFieldTrig6done0Mask)
	}
}

const (
	RegisterDone01irqFieldTrig7done0Shift = 7
	RegisterDone01irqFieldTrig7done0Mask  = 0x80
)

// GetTrig7done0 TRIG7 done0 interrupt detection
func (r *RegisterDone01irqType) GetTrig7done0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone01irqFieldTrig7done0Mask) != 0
}

// SetTrig7done0 TRIG7 done0 interrupt detection
func (r *RegisterDone01irqType) SetTrig7done0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone01irqFieldTrig7done0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone01irqFieldTrig7done0Mask)
	}
}

const (
	RegisterDone01irqFieldTrig0done1Shift = 16
	RegisterDone01irqFieldTrig0done1Mask  = 0x10000
)

// GetTrig0done1 TRIG0 done1 interrupt detection
func (r *RegisterDone01irqType) GetTrig0done1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone01irqFieldTrig0done1Mask) != 0
}

// SetTrig0done1 TRIG0 done1 interrupt detection
func (r *RegisterDone01irqType) SetTrig0done1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone01irqFieldTrig0done1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone01irqFieldTrig0done1Mask)
	}
}

const (
	RegisterDone01irqFieldTrig1done1Shift = 17
	RegisterDone01irqFieldTrig1done1Mask  = 0x20000
)

// GetTrig1done1 TRIG1 done1 interrupt detection
func (r *RegisterDone01irqType) GetTrig1done1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone01irqFieldTrig1done1Mask) != 0
}

// SetTrig1done1 TRIG1 done1 interrupt detection
func (r *RegisterDone01irqType) SetTrig1done1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone01irqFieldTrig1done1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone01irqFieldTrig1done1Mask)
	}
}

const (
	RegisterDone01irqFieldTrig2done1Shift = 18
	RegisterDone01irqFieldTrig2done1Mask  = 0x40000
)

// GetTrig2done1 TRIG2 done1 interrupt detection
func (r *RegisterDone01irqType) GetTrig2done1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone01irqFieldTrig2done1Mask) != 0
}

// SetTrig2done1 TRIG2 done1 interrupt detection
func (r *RegisterDone01irqType) SetTrig2done1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone01irqFieldTrig2done1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone01irqFieldTrig2done1Mask)
	}
}

const (
	RegisterDone01irqFieldTrig3done1Shift = 19
	RegisterDone01irqFieldTrig3done1Mask  = 0x80000
)

// GetTrig3done1 TRIG3 done1 interrupt detection
func (r *RegisterDone01irqType) GetTrig3done1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone01irqFieldTrig3done1Mask) != 0
}

// SetTrig3done1 TRIG3 done1 interrupt detection
func (r *RegisterDone01irqType) SetTrig3done1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone01irqFieldTrig3done1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone01irqFieldTrig3done1Mask)
	}
}

const (
	RegisterDone01irqFieldTrig4done1Shift = 20
	RegisterDone01irqFieldTrig4done1Mask  = 0x100000
)

// GetTrig4done1 TRIG4 done1 interrupt detection
func (r *RegisterDone01irqType) GetTrig4done1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone01irqFieldTrig4done1Mask) != 0
}

// SetTrig4done1 TRIG4 done1 interrupt detection
func (r *RegisterDone01irqType) SetTrig4done1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone01irqFieldTrig4done1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone01irqFieldTrig4done1Mask)
	}
}

const (
	RegisterDone01irqFieldTrig5done1Shift = 21
	RegisterDone01irqFieldTrig5done1Mask  = 0x200000
)

// GetTrig5done1 TRIG5 done1 interrupt detection
func (r *RegisterDone01irqType) GetTrig5done1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone01irqFieldTrig5done1Mask) != 0
}

// SetTrig5done1 TRIG5 done1 interrupt detection
func (r *RegisterDone01irqType) SetTrig5done1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone01irqFieldTrig5done1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone01irqFieldTrig5done1Mask)
	}
}

const (
	RegisterDone01irqFieldTrig6done1Shift = 22
	RegisterDone01irqFieldTrig6done1Mask  = 0x400000
)

// GetTrig6done1 TRIG6 done1 interrupt detection
func (r *RegisterDone01irqType) GetTrig6done1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone01irqFieldTrig6done1Mask) != 0
}

// SetTrig6done1 TRIG6 done1 interrupt detection
func (r *RegisterDone01irqType) SetTrig6done1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone01irqFieldTrig6done1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone01irqFieldTrig6done1Mask)
	}
}

const (
	RegisterDone01irqFieldTrig7done1Shift = 23
	RegisterDone01irqFieldTrig7done1Mask  = 0x800000
)

// GetTrig7done1 TRIG7 done1 interrupt detection
func (r *RegisterDone01irqType) GetTrig7done1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone01irqFieldTrig7done1Mask) != 0
}

// SetTrig7done1 TRIG7 done1 interrupt detection
func (r *RegisterDone01irqType) SetTrig7done1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone01irqFieldTrig7done1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone01irqFieldTrig7done1Mask)
	}
}

// RegisterDone2errirqType ETC DONE_2 and DONE_ERR IRQ State Register
type RegisterDone2errirqType uint32

func (r *RegisterDone2errirqType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDone2errirqType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDone2errirqType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDone2errirqType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDone2errirqType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDone2errirqFieldTrig0done2Shift = 0
	RegisterDone2errirqFieldTrig0done2Mask  = 0x1
)

// GetTrig0done2 TRIG0 done2 interrupt detection
func (r *RegisterDone2errirqType) GetTrig0done2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone2errirqFieldTrig0done2Mask) != 0
}

// SetTrig0done2 TRIG0 done2 interrupt detection
func (r *RegisterDone2errirqType) SetTrig0done2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone2errirqFieldTrig0done2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone2errirqFieldTrig0done2Mask)
	}
}

const (
	RegisterDone2errirqFieldTrig1done2Shift = 1
	RegisterDone2errirqFieldTrig1done2Mask  = 0x2
)

// GetTrig1done2 TRIG1 done2 interrupt detection
func (r *RegisterDone2errirqType) GetTrig1done2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone2errirqFieldTrig1done2Mask) != 0
}

// SetTrig1done2 TRIG1 done2 interrupt detection
func (r *RegisterDone2errirqType) SetTrig1done2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone2errirqFieldTrig1done2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone2errirqFieldTrig1done2Mask)
	}
}

const (
	RegisterDone2errirqFieldTrig2done2Shift = 2
	RegisterDone2errirqFieldTrig2done2Mask  = 0x4
)

// GetTrig2done2 TRIG2 done2 interrupt detection
func (r *RegisterDone2errirqType) GetTrig2done2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone2errirqFieldTrig2done2Mask) != 0
}

// SetTrig2done2 TRIG2 done2 interrupt detection
func (r *RegisterDone2errirqType) SetTrig2done2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone2errirqFieldTrig2done2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone2errirqFieldTrig2done2Mask)
	}
}

const (
	RegisterDone2errirqFieldTrig3done2Shift = 3
	RegisterDone2errirqFieldTrig3done2Mask  = 0x8
)

// GetTrig3done2 TRIG3 done2 interrupt detection
func (r *RegisterDone2errirqType) GetTrig3done2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone2errirqFieldTrig3done2Mask) != 0
}

// SetTrig3done2 TRIG3 done2 interrupt detection
func (r *RegisterDone2errirqType) SetTrig3done2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone2errirqFieldTrig3done2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone2errirqFieldTrig3done2Mask)
	}
}

const (
	RegisterDone2errirqFieldTrig4done2Shift = 4
	RegisterDone2errirqFieldTrig4done2Mask  = 0x10
)

// GetTrig4done2 TRIG4 done2 interrupt detection
func (r *RegisterDone2errirqType) GetTrig4done2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone2errirqFieldTrig4done2Mask) != 0
}

// SetTrig4done2 TRIG4 done2 interrupt detection
func (r *RegisterDone2errirqType) SetTrig4done2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone2errirqFieldTrig4done2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone2errirqFieldTrig4done2Mask)
	}
}

const (
	RegisterDone2errirqFieldTrig5done2Shift = 5
	RegisterDone2errirqFieldTrig5done2Mask  = 0x20
)

// GetTrig5done2 TRIG5 done2 interrupt detection
func (r *RegisterDone2errirqType) GetTrig5done2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone2errirqFieldTrig5done2Mask) != 0
}

// SetTrig5done2 TRIG5 done2 interrupt detection
func (r *RegisterDone2errirqType) SetTrig5done2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone2errirqFieldTrig5done2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone2errirqFieldTrig5done2Mask)
	}
}

const (
	RegisterDone2errirqFieldTrig6done2Shift = 6
	RegisterDone2errirqFieldTrig6done2Mask  = 0x40
)

// GetTrig6done2 TRIG6 done2 interrupt detection
func (r *RegisterDone2errirqType) GetTrig6done2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone2errirqFieldTrig6done2Mask) != 0
}

// SetTrig6done2 TRIG6 done2 interrupt detection
func (r *RegisterDone2errirqType) SetTrig6done2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone2errirqFieldTrig6done2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone2errirqFieldTrig6done2Mask)
	}
}

const (
	RegisterDone2errirqFieldTrig7done2Shift = 7
	RegisterDone2errirqFieldTrig7done2Mask  = 0x80
)

// GetTrig7done2 TRIG7 done2 interrupt detection
func (r *RegisterDone2errirqType) GetTrig7done2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone2errirqFieldTrig7done2Mask) != 0
}

// SetTrig7done2 TRIG7 done2 interrupt detection
func (r *RegisterDone2errirqType) SetTrig7done2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone2errirqFieldTrig7done2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone2errirqFieldTrig7done2Mask)
	}
}

const (
	RegisterDone2errirqFieldTrig0errShift = 16
	RegisterDone2errirqFieldTrig0errMask  = 0x10000
)

// GetTrig0err TRIG0 error interrupt detection
func (r *RegisterDone2errirqType) GetTrig0err() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone2errirqFieldTrig0errMask) != 0
}

// SetTrig0err TRIG0 error interrupt detection
func (r *RegisterDone2errirqType) SetTrig0err(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone2errirqFieldTrig0errMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone2errirqFieldTrig0errMask)
	}
}

const (
	RegisterDone2errirqFieldTrig1errShift = 17
	RegisterDone2errirqFieldTrig1errMask  = 0x20000
)

// GetTrig1err TRIG1 error interrupt detection
func (r *RegisterDone2errirqType) GetTrig1err() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone2errirqFieldTrig1errMask) != 0
}

// SetTrig1err TRIG1 error interrupt detection
func (r *RegisterDone2errirqType) SetTrig1err(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone2errirqFieldTrig1errMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone2errirqFieldTrig1errMask)
	}
}

const (
	RegisterDone2errirqFieldTrig2errShift = 18
	RegisterDone2errirqFieldTrig2errMask  = 0x40000
)

// GetTrig2err TRIG2 error interrupt detection
func (r *RegisterDone2errirqType) GetTrig2err() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone2errirqFieldTrig2errMask) != 0
}

// SetTrig2err TRIG2 error interrupt detection
func (r *RegisterDone2errirqType) SetTrig2err(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone2errirqFieldTrig2errMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone2errirqFieldTrig2errMask)
	}
}

const (
	RegisterDone2errirqFieldTrig3errShift = 19
	RegisterDone2errirqFieldTrig3errMask  = 0x80000
)

// GetTrig3err TRIG3 error interrupt detection
func (r *RegisterDone2errirqType) GetTrig3err() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone2errirqFieldTrig3errMask) != 0
}

// SetTrig3err TRIG3 error interrupt detection
func (r *RegisterDone2errirqType) SetTrig3err(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone2errirqFieldTrig3errMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone2errirqFieldTrig3errMask)
	}
}

const (
	RegisterDone2errirqFieldTrig4errShift = 20
	RegisterDone2errirqFieldTrig4errMask  = 0x100000
)

// GetTrig4err TRIG4 error interrupt detection
func (r *RegisterDone2errirqType) GetTrig4err() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone2errirqFieldTrig4errMask) != 0
}

// SetTrig4err TRIG4 error interrupt detection
func (r *RegisterDone2errirqType) SetTrig4err(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone2errirqFieldTrig4errMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone2errirqFieldTrig4errMask)
	}
}

const (
	RegisterDone2errirqFieldTrig5errShift = 21
	RegisterDone2errirqFieldTrig5errMask  = 0x200000
)

// GetTrig5err TRIG5 error interrupt detection
func (r *RegisterDone2errirqType) GetTrig5err() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone2errirqFieldTrig5errMask) != 0
}

// SetTrig5err TRIG5 error interrupt detection
func (r *RegisterDone2errirqType) SetTrig5err(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone2errirqFieldTrig5errMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone2errirqFieldTrig5errMask)
	}
}

const (
	RegisterDone2errirqFieldTrig6errShift = 22
	RegisterDone2errirqFieldTrig6errMask  = 0x400000
)

// GetTrig6err TRIG6 error interrupt detection
func (r *RegisterDone2errirqType) GetTrig6err() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone2errirqFieldTrig6errMask) != 0
}

// SetTrig6err TRIG6 error interrupt detection
func (r *RegisterDone2errirqType) SetTrig6err(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone2errirqFieldTrig6errMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone2errirqFieldTrig6errMask)
	}
}

const (
	RegisterDone2errirqFieldTrig7errShift = 23
	RegisterDone2errirqFieldTrig7errMask  = 0x800000
)

// GetTrig7err TRIG7 error interrupt detection
func (r *RegisterDone2errirqType) GetTrig7err() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDone2errirqFieldTrig7errMask) != 0
}

// SetTrig7err TRIG7 error interrupt detection
func (r *RegisterDone2errirqType) SetTrig7err(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDone2errirqFieldTrig7errMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDone2errirqFieldTrig7errMask)
	}
}

// RegisterDmactrlType ETC DMA control Register
type RegisterDmactrlType uint32

func (r *RegisterDmactrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterDmactrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterDmactrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterDmactrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterDmactrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterDmactrlFieldTrig0enableShift = 0
	RegisterDmactrlFieldTrig0enableMask  = 0x1
)

// GetTrig0enable When TRIG0 done enable DMA request
func (r *RegisterDmactrlType) GetTrig0enable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmactrlFieldTrig0enableMask) != 0
}

// SetTrig0enable When TRIG0 done enable DMA request
func (r *RegisterDmactrlType) SetTrig0enable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmactrlFieldTrig0enableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmactrlFieldTrig0enableMask)
	}
}

const (
	RegisterDmactrlFieldTrig1enableShift = 1
	RegisterDmactrlFieldTrig1enableMask  = 0x2
)

// GetTrig1enable When TRIG1 done enable DMA request
func (r *RegisterDmactrlType) GetTrig1enable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmactrlFieldTrig1enableMask) != 0
}

// SetTrig1enable When TRIG1 done enable DMA request
func (r *RegisterDmactrlType) SetTrig1enable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmactrlFieldTrig1enableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmactrlFieldTrig1enableMask)
	}
}

const (
	RegisterDmactrlFieldTrig2enableShift = 2
	RegisterDmactrlFieldTrig2enableMask  = 0x4
)

// GetTrig2enable When TRIG2 done enable DMA request
func (r *RegisterDmactrlType) GetTrig2enable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmactrlFieldTrig2enableMask) != 0
}

// SetTrig2enable When TRIG2 done enable DMA request
func (r *RegisterDmactrlType) SetTrig2enable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmactrlFieldTrig2enableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmactrlFieldTrig2enableMask)
	}
}

const (
	RegisterDmactrlFieldTrig3enableShift = 3
	RegisterDmactrlFieldTrig3enableMask  = 0x8
)

// GetTrig3enable When TRIG3 done enable DMA request
func (r *RegisterDmactrlType) GetTrig3enable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmactrlFieldTrig3enableMask) != 0
}

// SetTrig3enable When TRIG3 done enable DMA request
func (r *RegisterDmactrlType) SetTrig3enable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmactrlFieldTrig3enableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmactrlFieldTrig3enableMask)
	}
}

const (
	RegisterDmactrlFieldTrig4enableShift = 4
	RegisterDmactrlFieldTrig4enableMask  = 0x10
)

// GetTrig4enable When TRIG4 done enable DMA request
func (r *RegisterDmactrlType) GetTrig4enable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmactrlFieldTrig4enableMask) != 0
}

// SetTrig4enable When TRIG4 done enable DMA request
func (r *RegisterDmactrlType) SetTrig4enable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmactrlFieldTrig4enableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmactrlFieldTrig4enableMask)
	}
}

const (
	RegisterDmactrlFieldTrig5enableShift = 5
	RegisterDmactrlFieldTrig5enableMask  = 0x20
)

// GetTrig5enable When TRIG5 done enable DMA request
func (r *RegisterDmactrlType) GetTrig5enable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmactrlFieldTrig5enableMask) != 0
}

// SetTrig5enable When TRIG5 done enable DMA request
func (r *RegisterDmactrlType) SetTrig5enable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmactrlFieldTrig5enableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmactrlFieldTrig5enableMask)
	}
}

const (
	RegisterDmactrlFieldTrig6enableShift = 6
	RegisterDmactrlFieldTrig6enableMask  = 0x40
)

// GetTrig6enable When TRIG6 done enable DMA request
func (r *RegisterDmactrlType) GetTrig6enable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmactrlFieldTrig6enableMask) != 0
}

// SetTrig6enable When TRIG6 done enable DMA request
func (r *RegisterDmactrlType) SetTrig6enable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmactrlFieldTrig6enableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmactrlFieldTrig6enableMask)
	}
}

const (
	RegisterDmactrlFieldTrig7enableShift = 7
	RegisterDmactrlFieldTrig7enableMask  = 0x80
)

// GetTrig7enable When TRIG7 done enable DMA request
func (r *RegisterDmactrlType) GetTrig7enable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmactrlFieldTrig7enableMask) != 0
}

// SetTrig7enable When TRIG7 done enable DMA request
func (r *RegisterDmactrlType) SetTrig7enable(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmactrlFieldTrig7enableMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmactrlFieldTrig7enableMask)
	}
}

const (
	RegisterDmactrlFieldTrig0reqShift = 16
	RegisterDmactrlFieldTrig0reqMask  = 0x10000
)

// GetTrig0req When TRIG0 done DMA request detection
func (r *RegisterDmactrlType) GetTrig0req() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmactrlFieldTrig0reqMask) != 0
}

// SetTrig0req When TRIG0 done DMA request detection
func (r *RegisterDmactrlType) SetTrig0req(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmactrlFieldTrig0reqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmactrlFieldTrig0reqMask)
	}
}

const (
	RegisterDmactrlFieldTrig1reqShift = 17
	RegisterDmactrlFieldTrig1reqMask  = 0x20000
)

// GetTrig1req When TRIG1 done DMA request detection
func (r *RegisterDmactrlType) GetTrig1req() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmactrlFieldTrig1reqMask) != 0
}

// SetTrig1req When TRIG1 done DMA request detection
func (r *RegisterDmactrlType) SetTrig1req(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmactrlFieldTrig1reqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmactrlFieldTrig1reqMask)
	}
}

const (
	RegisterDmactrlFieldTrig2reqShift = 18
	RegisterDmactrlFieldTrig2reqMask  = 0x40000
)

// GetTrig2req When TRIG2 done DMA request detection
func (r *RegisterDmactrlType) GetTrig2req() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmactrlFieldTrig2reqMask) != 0
}

// SetTrig2req When TRIG2 done DMA request detection
func (r *RegisterDmactrlType) SetTrig2req(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmactrlFieldTrig2reqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmactrlFieldTrig2reqMask)
	}
}

const (
	RegisterDmactrlFieldTrig3reqShift = 19
	RegisterDmactrlFieldTrig3reqMask  = 0x80000
)

// GetTrig3req When TRIG3 done DMA request detection
func (r *RegisterDmactrlType) GetTrig3req() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmactrlFieldTrig3reqMask) != 0
}

// SetTrig3req When TRIG3 done DMA request detection
func (r *RegisterDmactrlType) SetTrig3req(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmactrlFieldTrig3reqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmactrlFieldTrig3reqMask)
	}
}

const (
	RegisterDmactrlFieldTrig4reqShift = 20
	RegisterDmactrlFieldTrig4reqMask  = 0x100000
)

// GetTrig4req When TRIG4 done DMA request detection
func (r *RegisterDmactrlType) GetTrig4req() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmactrlFieldTrig4reqMask) != 0
}

// SetTrig4req When TRIG4 done DMA request detection
func (r *RegisterDmactrlType) SetTrig4req(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmactrlFieldTrig4reqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmactrlFieldTrig4reqMask)
	}
}

const (
	RegisterDmactrlFieldTrig5reqShift = 21
	RegisterDmactrlFieldTrig5reqMask  = 0x200000
)

// GetTrig5req When TRIG5 done DMA request detection
func (r *RegisterDmactrlType) GetTrig5req() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmactrlFieldTrig5reqMask) != 0
}

// SetTrig5req When TRIG5 done DMA request detection
func (r *RegisterDmactrlType) SetTrig5req(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmactrlFieldTrig5reqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmactrlFieldTrig5reqMask)
	}
}

const (
	RegisterDmactrlFieldTrig6reqShift = 22
	RegisterDmactrlFieldTrig6reqMask  = 0x400000
)

// GetTrig6req When TRIG6 done DMA request detection
func (r *RegisterDmactrlType) GetTrig6req() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmactrlFieldTrig6reqMask) != 0
}

// SetTrig6req When TRIG6 done DMA request detection
func (r *RegisterDmactrlType) SetTrig6req(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmactrlFieldTrig6reqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmactrlFieldTrig6reqMask)
	}
}

const (
	RegisterDmactrlFieldTrig7reqShift = 23
	RegisterDmactrlFieldTrig7reqMask  = 0x800000
)

// GetTrig7req When TRIG7 done DMA request detection
func (r *RegisterDmactrlType) GetTrig7req() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterDmactrlFieldTrig7reqMask) != 0
}

// SetTrig7req When TRIG7 done DMA request detection
func (r *RegisterDmactrlType) SetTrig7req(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterDmactrlFieldTrig7reqMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterDmactrlFieldTrig7reqMask)
	}
}

// RegisterTrig0ctrlType ETC_TRIG0 Control Register
type RegisterTrig0ctrlType uint32

func (r *RegisterTrig0ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig0ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig0ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig0ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig0ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig0ctrlFieldSwtrigShift = 0
	RegisterTrig0ctrlFieldSwtrigMask  = 0x1
)

// GetSwtrig Software write 1 as the TRIGGER. This register is self-clearing.
func (r *RegisterTrig0ctrlType) GetSwtrig() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig0ctrlFieldSwtrigMask) != 0
}

// SetSwtrig Software write 1 as the TRIGGER. This register is self-clearing.
func (r *RegisterTrig0ctrlType) SetSwtrig(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig0ctrlFieldSwtrigMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig0ctrlFieldSwtrigMask)
	}
}

const (
	RegisterTrig0ctrlFieldTrigmodeShift = 4
	RegisterTrig0ctrlFieldTrigmodeMask  = 0x10
)

// GetTrigmode TRIG mode register. 1'b0: hardware trigger. 1'b1: software trigger.
func (r *RegisterTrig0ctrlType) GetTrigmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig0ctrlFieldTrigmodeMask) != 0
}

// SetTrigmode TRIG mode register. 1'b0: hardware trigger. 1'b1: software trigger.
func (r *RegisterTrig0ctrlType) SetTrigmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig0ctrlFieldTrigmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig0ctrlFieldTrigmodeMask)
	}
}

const (
	RegisterTrig0ctrlFieldTrigchainShift = 8
	RegisterTrig0ctrlFieldTrigchainMask  = 0x700
)

// GetTrigchain TRIG chain length to the ADC. 0: Trig length is 1; ... 7: Trig length is 8;
func (r *RegisterTrig0ctrlType) GetTrigchain() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0ctrlFieldTrigchainMask) >> RegisterTrig0ctrlFieldTrigchainShift)
}

// SetTrigchain TRIG chain length to the ADC. 0: Trig length is 1; ... 7: Trig length is 8;
func (r *RegisterTrig0ctrlType) SetTrigchain(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0ctrlFieldTrigchainMask)|(uint32(value)<<RegisterTrig0ctrlFieldTrigchainShift))
}

const (
	RegisterTrig0ctrlFieldTrigpriorityShift = 12
	RegisterTrig0ctrlFieldTrigpriorityMask  = 0x7000
)

// GetTrigpriority External trigger priority, 7 is highest, 0 is lowest .
func (r *RegisterTrig0ctrlType) GetTrigpriority() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0ctrlFieldTrigpriorityMask) >> RegisterTrig0ctrlFieldTrigpriorityShift)
}

// SetTrigpriority External trigger priority, 7 is highest, 0 is lowest .
func (r *RegisterTrig0ctrlType) SetTrigpriority(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0ctrlFieldTrigpriorityMask)|(uint32(value)<<RegisterTrig0ctrlFieldTrigpriorityShift))
}

const (
	RegisterTrig0ctrlFieldSyncmodeShift = 16
	RegisterTrig0ctrlFieldSyncmodeMask  = 0x10000
)

// GetSyncmode TRIG mode control . 1'b0: Disable sync mode; 1'b1: Enable sync mode
func (r *RegisterTrig0ctrlType) GetSyncmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig0ctrlFieldSyncmodeMask) != 0
}

// SetSyncmode TRIG mode control . 1'b0: Disable sync mode; 1'b1: Enable sync mode
func (r *RegisterTrig0ctrlType) SetSyncmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig0ctrlFieldSyncmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig0ctrlFieldSyncmodeMask)
	}
}

// RegisterTrig0counterType ETC_TRIG0 Counter Register
type RegisterTrig0counterType uint32

func (r *RegisterTrig0counterType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig0counterType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig0counterType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig0counterType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig0counterType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig0counterFieldInitdelayShift = 0
	RegisterTrig0counterFieldInitdelayMask  = 0xffff
)

// GetInitdelay TRIGGER initial delay counter
func (r *RegisterTrig0counterType) GetInitdelay() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0counterFieldInitdelayMask) >> RegisterTrig0counterFieldInitdelayShift)
}

// SetInitdelay TRIGGER initial delay counter
func (r *RegisterTrig0counterType) SetInitdelay(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0counterFieldInitdelayMask)|(uint32(value)<<RegisterTrig0counterFieldInitdelayShift))
}

const (
	RegisterTrig0counterFieldSampleintervalShift = 16
	RegisterTrig0counterFieldSampleintervalMask  = 0xffff0000
)

// GetSampleinterval TRIGGER sampling interval counter
func (r *RegisterTrig0counterType) GetSampleinterval() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0counterFieldSampleintervalMask) >> RegisterTrig0counterFieldSampleintervalShift)
}

// SetSampleinterval TRIGGER sampling interval counter
func (r *RegisterTrig0counterType) SetSampleinterval(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0counterFieldSampleintervalMask)|(uint32(value)<<RegisterTrig0counterFieldSampleintervalShift))
}

// RegisterTrig0chain10Type ETC_TRIG Chain 0/1 Register
type RegisterTrig0chain10Type uint32

func (r *RegisterTrig0chain10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig0chain10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig0chain10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig0chain10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig0chain10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig0chain10FieldCsel0Shift = 0
	RegisterTrig0chain10FieldCsel0Mask  = 0xf
)

// GetCsel0 CHAIN0 CSEL ADC channel selection
func (r *RegisterTrig0chain10Type) GetCsel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain10FieldCsel0Mask) >> RegisterTrig0chain10FieldCsel0Shift)
}

// SetCsel0 CHAIN0 CSEL ADC channel selection
func (r *RegisterTrig0chain10Type) SetCsel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain10FieldCsel0Mask)|(uint32(value)<<RegisterTrig0chain10FieldCsel0Shift))
}

const (
	RegisterTrig0chain10FieldHwts0Shift = 4
	RegisterTrig0chain10FieldHwts0Mask  = 0xff0
)

// GetHwts0 CHAIN0 HWTS ADC hardware trigger selection. For more information, see the ADC chapter.
func (r *RegisterTrig0chain10Type) GetHwts0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain10FieldHwts0Mask) >> RegisterTrig0chain10FieldHwts0Shift)
}

// SetHwts0 CHAIN0 HWTS ADC hardware trigger selection. For more information, see the ADC chapter.
func (r *RegisterTrig0chain10Type) SetHwts0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain10FieldHwts0Mask)|(uint32(value)<<RegisterTrig0chain10FieldHwts0Shift))
}

const (
	RegisterTrig0chain10FieldB2b0Shift = 12
	RegisterTrig0chain10FieldB2b0Mask  = 0x1000
)

// GetB2b0 CHAIN0 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig0chain10Type) GetB2b0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain10FieldB2b0Mask) != 0
}

// SetB2b0 CHAIN0 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig0chain10Type) SetB2b0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig0chain10FieldB2b0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain10FieldB2b0Mask)
	}
}

const (
	RegisterTrig0chain10FieldIe0Shift = 13
	RegisterTrig0chain10FieldIe0Mask  = 0x6000
)

// GetIe0 CHAIN0 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig0chain10Type) GetIe0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain10FieldIe0Mask) >> RegisterTrig0chain10FieldIe0Shift)
}

// SetIe0 CHAIN0 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig0chain10Type) SetIe0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain10FieldIe0Mask)|(uint32(value)<<RegisterTrig0chain10FieldIe0Shift))
}

const (
	RegisterTrig0chain10FieldCsel1Shift = 16
	RegisterTrig0chain10FieldCsel1Mask  = 0xf0000
)

// GetCsel1 CHAIN1 CSEL ADC channel selection
func (r *RegisterTrig0chain10Type) GetCsel1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain10FieldCsel1Mask) >> RegisterTrig0chain10FieldCsel1Shift)
}

// SetCsel1 CHAIN1 CSEL ADC channel selection
func (r *RegisterTrig0chain10Type) SetCsel1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain10FieldCsel1Mask)|(uint32(value)<<RegisterTrig0chain10FieldCsel1Shift))
}

const (
	RegisterTrig0chain10FieldHwts1Shift = 20
	RegisterTrig0chain10FieldHwts1Mask  = 0xff00000
)

// GetHwts1 CHAIN1 HWTS ADC hardware trigger selection. For more information, see the ADC chapter.
func (r *RegisterTrig0chain10Type) GetHwts1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain10FieldHwts1Mask) >> RegisterTrig0chain10FieldHwts1Shift)
}

// SetHwts1 CHAIN1 HWTS ADC hardware trigger selection. For more information, see the ADC chapter.
func (r *RegisterTrig0chain10Type) SetHwts1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain10FieldHwts1Mask)|(uint32(value)<<RegisterTrig0chain10FieldHwts1Shift))
}

const (
	RegisterTrig0chain10FieldB2b1Shift = 28
	RegisterTrig0chain10FieldB2b1Mask  = 0x10000000
)

// GetB2b1 CHAIN1 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig0chain10Type) GetB2b1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain10FieldB2b1Mask) != 0
}

// SetB2b1 CHAIN1 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig0chain10Type) SetB2b1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig0chain10FieldB2b1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain10FieldB2b1Mask)
	}
}

const (
	RegisterTrig0chain10FieldIe1Shift = 29
	RegisterTrig0chain10FieldIe1Mask  = 0x60000000
)

// GetIe1 CHAIN1 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig0chain10Type) GetIe1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain10FieldIe1Mask) >> RegisterTrig0chain10FieldIe1Shift)
}

// SetIe1 CHAIN1 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig0chain10Type) SetIe1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain10FieldIe1Mask)|(uint32(value)<<RegisterTrig0chain10FieldIe1Shift))
}

// RegisterTrig0chain32Type ETC_TRIG Chain 2/3 Register
type RegisterTrig0chain32Type uint32

func (r *RegisterTrig0chain32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig0chain32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig0chain32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig0chain32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig0chain32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig0chain32FieldCsel2Shift = 0
	RegisterTrig0chain32FieldCsel2Mask  = 0xf
)

// GetCsel2 CHAIN2 CSEL
func (r *RegisterTrig0chain32Type) GetCsel2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain32FieldCsel2Mask) >> RegisterTrig0chain32FieldCsel2Shift)
}

// SetCsel2 CHAIN2 CSEL
func (r *RegisterTrig0chain32Type) SetCsel2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain32FieldCsel2Mask)|(uint32(value)<<RegisterTrig0chain32FieldCsel2Shift))
}

const (
	RegisterTrig0chain32FieldHwts2Shift = 4
	RegisterTrig0chain32FieldHwts2Mask  = 0xff0
)

// GetHwts2 CHAIN2 HWTS
func (r *RegisterTrig0chain32Type) GetHwts2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain32FieldHwts2Mask) >> RegisterTrig0chain32FieldHwts2Shift)
}

// SetHwts2 CHAIN2 HWTS
func (r *RegisterTrig0chain32Type) SetHwts2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain32FieldHwts2Mask)|(uint32(value)<<RegisterTrig0chain32FieldHwts2Shift))
}

const (
	RegisterTrig0chain32FieldB2b2Shift = 12
	RegisterTrig0chain32FieldB2b2Mask  = 0x1000
)

// GetB2b2 CHAIN2 B2B
func (r *RegisterTrig0chain32Type) GetB2b2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain32FieldB2b2Mask) != 0
}

// SetB2b2 CHAIN2 B2B
func (r *RegisterTrig0chain32Type) SetB2b2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig0chain32FieldB2b2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain32FieldB2b2Mask)
	}
}

const (
	RegisterTrig0chain32FieldIe2Shift = 13
	RegisterTrig0chain32FieldIe2Mask  = 0x6000
)

// GetIe2 CHAIN2 IE
func (r *RegisterTrig0chain32Type) GetIe2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain32FieldIe2Mask) >> RegisterTrig0chain32FieldIe2Shift)
}

// SetIe2 CHAIN2 IE
func (r *RegisterTrig0chain32Type) SetIe2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain32FieldIe2Mask)|(uint32(value)<<RegisterTrig0chain32FieldIe2Shift))
}

const (
	RegisterTrig0chain32FieldCsel3Shift = 16
	RegisterTrig0chain32FieldCsel3Mask  = 0xf0000
)

// GetCsel3 CHAIN3 CSEL
func (r *RegisterTrig0chain32Type) GetCsel3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain32FieldCsel3Mask) >> RegisterTrig0chain32FieldCsel3Shift)
}

// SetCsel3 CHAIN3 CSEL
func (r *RegisterTrig0chain32Type) SetCsel3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain32FieldCsel3Mask)|(uint32(value)<<RegisterTrig0chain32FieldCsel3Shift))
}

const (
	RegisterTrig0chain32FieldHwts3Shift = 20
	RegisterTrig0chain32FieldHwts3Mask  = 0xff00000
)

// GetHwts3 CHAIN3 HWTS
func (r *RegisterTrig0chain32Type) GetHwts3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain32FieldHwts3Mask) >> RegisterTrig0chain32FieldHwts3Shift)
}

// SetHwts3 CHAIN3 HWTS
func (r *RegisterTrig0chain32Type) SetHwts3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain32FieldHwts3Mask)|(uint32(value)<<RegisterTrig0chain32FieldHwts3Shift))
}

const (
	RegisterTrig0chain32FieldB2b3Shift = 28
	RegisterTrig0chain32FieldB2b3Mask  = 0x10000000
)

// GetB2b3 CHAIN3 B2B
func (r *RegisterTrig0chain32Type) GetB2b3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain32FieldB2b3Mask) != 0
}

// SetB2b3 CHAIN3 B2B
func (r *RegisterTrig0chain32Type) SetB2b3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig0chain32FieldB2b3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain32FieldB2b3Mask)
	}
}

const (
	RegisterTrig0chain32FieldIe3Shift = 29
	RegisterTrig0chain32FieldIe3Mask  = 0x60000000
)

// GetIe3 CHAIN3 IE
func (r *RegisterTrig0chain32Type) GetIe3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain32FieldIe3Mask) >> RegisterTrig0chain32FieldIe3Shift)
}

// SetIe3 CHAIN3 IE
func (r *RegisterTrig0chain32Type) SetIe3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain32FieldIe3Mask)|(uint32(value)<<RegisterTrig0chain32FieldIe3Shift))
}

// RegisterTrig0chain54Type ETC_TRIG Chain 4/5 Register
type RegisterTrig0chain54Type uint32

func (r *RegisterTrig0chain54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig0chain54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig0chain54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig0chain54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig0chain54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig0chain54FieldCsel4Shift = 0
	RegisterTrig0chain54FieldCsel4Mask  = 0xf
)

// GetCsel4 CHAIN4 CSEL
func (r *RegisterTrig0chain54Type) GetCsel4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain54FieldCsel4Mask) >> RegisterTrig0chain54FieldCsel4Shift)
}

// SetCsel4 CHAIN4 CSEL
func (r *RegisterTrig0chain54Type) SetCsel4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain54FieldCsel4Mask)|(uint32(value)<<RegisterTrig0chain54FieldCsel4Shift))
}

const (
	RegisterTrig0chain54FieldHwts4Shift = 4
	RegisterTrig0chain54FieldHwts4Mask  = 0xff0
)

// GetHwts4 CHAIN4 HWTS
func (r *RegisterTrig0chain54Type) GetHwts4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain54FieldHwts4Mask) >> RegisterTrig0chain54FieldHwts4Shift)
}

// SetHwts4 CHAIN4 HWTS
func (r *RegisterTrig0chain54Type) SetHwts4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain54FieldHwts4Mask)|(uint32(value)<<RegisterTrig0chain54FieldHwts4Shift))
}

const (
	RegisterTrig0chain54FieldB2b4Shift = 12
	RegisterTrig0chain54FieldB2b4Mask  = 0x1000
)

// GetB2b4 CHAIN4 B2B
func (r *RegisterTrig0chain54Type) GetB2b4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain54FieldB2b4Mask) != 0
}

// SetB2b4 CHAIN4 B2B
func (r *RegisterTrig0chain54Type) SetB2b4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig0chain54FieldB2b4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain54FieldB2b4Mask)
	}
}

const (
	RegisterTrig0chain54FieldIe4Shift = 13
	RegisterTrig0chain54FieldIe4Mask  = 0x6000
)

// GetIe4 CHAIN4 IE
func (r *RegisterTrig0chain54Type) GetIe4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain54FieldIe4Mask) >> RegisterTrig0chain54FieldIe4Shift)
}

// SetIe4 CHAIN4 IE
func (r *RegisterTrig0chain54Type) SetIe4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain54FieldIe4Mask)|(uint32(value)<<RegisterTrig0chain54FieldIe4Shift))
}

const (
	RegisterTrig0chain54FieldCsel5Shift = 16
	RegisterTrig0chain54FieldCsel5Mask  = 0xf0000
)

// GetCsel5 CHAIN5 CSEL
func (r *RegisterTrig0chain54Type) GetCsel5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain54FieldCsel5Mask) >> RegisterTrig0chain54FieldCsel5Shift)
}

// SetCsel5 CHAIN5 CSEL
func (r *RegisterTrig0chain54Type) SetCsel5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain54FieldCsel5Mask)|(uint32(value)<<RegisterTrig0chain54FieldCsel5Shift))
}

const (
	RegisterTrig0chain54FieldHwts5Shift = 20
	RegisterTrig0chain54FieldHwts5Mask  = 0xff00000
)

// GetHwts5 CHAIN5 HWTS
func (r *RegisterTrig0chain54Type) GetHwts5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain54FieldHwts5Mask) >> RegisterTrig0chain54FieldHwts5Shift)
}

// SetHwts5 CHAIN5 HWTS
func (r *RegisterTrig0chain54Type) SetHwts5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain54FieldHwts5Mask)|(uint32(value)<<RegisterTrig0chain54FieldHwts5Shift))
}

const (
	RegisterTrig0chain54FieldB2b5Shift = 28
	RegisterTrig0chain54FieldB2b5Mask  = 0x10000000
)

// GetB2b5 CHAIN5 B2B
func (r *RegisterTrig0chain54Type) GetB2b5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain54FieldB2b5Mask) != 0
}

// SetB2b5 CHAIN5 B2B
func (r *RegisterTrig0chain54Type) SetB2b5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig0chain54FieldB2b5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain54FieldB2b5Mask)
	}
}

const (
	RegisterTrig0chain54FieldIe5Shift = 29
	RegisterTrig0chain54FieldIe5Mask  = 0x60000000
)

// GetIe5 CHAIN5 IE
func (r *RegisterTrig0chain54Type) GetIe5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain54FieldIe5Mask) >> RegisterTrig0chain54FieldIe5Shift)
}

// SetIe5 CHAIN5 IE
func (r *RegisterTrig0chain54Type) SetIe5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain54FieldIe5Mask)|(uint32(value)<<RegisterTrig0chain54FieldIe5Shift))
}

// RegisterTrig0chain76Type ETC_TRIG Chain 6/7 Register
type RegisterTrig0chain76Type uint32

func (r *RegisterTrig0chain76Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig0chain76Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig0chain76Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig0chain76Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig0chain76Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig0chain76FieldCsel6Shift = 0
	RegisterTrig0chain76FieldCsel6Mask  = 0xf
)

// GetCsel6 CHAIN6 CSEL
func (r *RegisterTrig0chain76Type) GetCsel6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain76FieldCsel6Mask) >> RegisterTrig0chain76FieldCsel6Shift)
}

// SetCsel6 CHAIN6 CSEL
func (r *RegisterTrig0chain76Type) SetCsel6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain76FieldCsel6Mask)|(uint32(value)<<RegisterTrig0chain76FieldCsel6Shift))
}

const (
	RegisterTrig0chain76FieldHwts6Shift = 4
	RegisterTrig0chain76FieldHwts6Mask  = 0xff0
)

// GetHwts6 CHAIN6 HWTS
func (r *RegisterTrig0chain76Type) GetHwts6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain76FieldHwts6Mask) >> RegisterTrig0chain76FieldHwts6Shift)
}

// SetHwts6 CHAIN6 HWTS
func (r *RegisterTrig0chain76Type) SetHwts6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain76FieldHwts6Mask)|(uint32(value)<<RegisterTrig0chain76FieldHwts6Shift))
}

const (
	RegisterTrig0chain76FieldB2b6Shift = 12
	RegisterTrig0chain76FieldB2b6Mask  = 0x1000
)

// GetB2b6 CHAIN6 B2B
func (r *RegisterTrig0chain76Type) GetB2b6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain76FieldB2b6Mask) != 0
}

// SetB2b6 CHAIN6 B2B
func (r *RegisterTrig0chain76Type) SetB2b6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig0chain76FieldB2b6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain76FieldB2b6Mask)
	}
}

const (
	RegisterTrig0chain76FieldIe6Shift = 13
	RegisterTrig0chain76FieldIe6Mask  = 0x6000
)

// GetIe6 CHAIN6 IE
func (r *RegisterTrig0chain76Type) GetIe6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain76FieldIe6Mask) >> RegisterTrig0chain76FieldIe6Shift)
}

// SetIe6 CHAIN6 IE
func (r *RegisterTrig0chain76Type) SetIe6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain76FieldIe6Mask)|(uint32(value)<<RegisterTrig0chain76FieldIe6Shift))
}

const (
	RegisterTrig0chain76FieldCsel7Shift = 16
	RegisterTrig0chain76FieldCsel7Mask  = 0xf0000
)

// GetCsel7 CHAIN7 CSEL
func (r *RegisterTrig0chain76Type) GetCsel7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain76FieldCsel7Mask) >> RegisterTrig0chain76FieldCsel7Shift)
}

// SetCsel7 CHAIN7 CSEL
func (r *RegisterTrig0chain76Type) SetCsel7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain76FieldCsel7Mask)|(uint32(value)<<RegisterTrig0chain76FieldCsel7Shift))
}

const (
	RegisterTrig0chain76FieldHwts7Shift = 20
	RegisterTrig0chain76FieldHwts7Mask  = 0xff00000
)

// GetHwts7 CHAIN7 HWTS
func (r *RegisterTrig0chain76Type) GetHwts7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain76FieldHwts7Mask) >> RegisterTrig0chain76FieldHwts7Shift)
}

// SetHwts7 CHAIN7 HWTS
func (r *RegisterTrig0chain76Type) SetHwts7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain76FieldHwts7Mask)|(uint32(value)<<RegisterTrig0chain76FieldHwts7Shift))
}

const (
	RegisterTrig0chain76FieldB2b7Shift = 28
	RegisterTrig0chain76FieldB2b7Mask  = 0x10000000
)

// GetB2b7 CHAIN7 B2B
func (r *RegisterTrig0chain76Type) GetB2b7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain76FieldB2b7Mask) != 0
}

// SetB2b7 CHAIN7 B2B
func (r *RegisterTrig0chain76Type) SetB2b7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig0chain76FieldB2b7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain76FieldB2b7Mask)
	}
}

const (
	RegisterTrig0chain76FieldIe7Shift = 29
	RegisterTrig0chain76FieldIe7Mask  = 0x60000000
)

// GetIe7 CHAIN7 IE
func (r *RegisterTrig0chain76Type) GetIe7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0chain76FieldIe7Mask) >> RegisterTrig0chain76FieldIe7Shift)
}

// SetIe7 CHAIN7 IE
func (r *RegisterTrig0chain76Type) SetIe7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig0chain76FieldIe7Mask)|(uint32(value)<<RegisterTrig0chain76FieldIe7Shift))
}

// RegisterTrig0result10Type ETC_TRIG Result Data 1/0 Register
type RegisterTrig0result10Type uint32

func (r *RegisterTrig0result10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig0result10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig0result10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig0result10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig0result10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig0result10FieldData0Shift = 0
	RegisterTrig0result10FieldData0Mask  = 0xfff
)

// GetData0 Result DATA0
func (r *RegisterTrig0result10Type) GetData0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0result10FieldData0Mask) >> RegisterTrig0result10FieldData0Shift)
}

const (
	RegisterTrig0result10FieldData1Shift = 16
	RegisterTrig0result10FieldData1Mask  = 0xfff0000
)

// GetData1 Result DATA1
func (r *RegisterTrig0result10Type) GetData1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0result10FieldData1Mask) >> RegisterTrig0result10FieldData1Shift)
}

// RegisterTrig0result32Type ETC_TRIG Result Data 3/2 Register
type RegisterTrig0result32Type uint32

func (r *RegisterTrig0result32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig0result32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig0result32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig0result32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig0result32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig0result32FieldData2Shift = 0
	RegisterTrig0result32FieldData2Mask  = 0xfff
)

// GetData2 Result DATA2
func (r *RegisterTrig0result32Type) GetData2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0result32FieldData2Mask) >> RegisterTrig0result32FieldData2Shift)
}

const (
	RegisterTrig0result32FieldData3Shift = 16
	RegisterTrig0result32FieldData3Mask  = 0xfff0000
)

// GetData3 Result DATA3
func (r *RegisterTrig0result32Type) GetData3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0result32FieldData3Mask) >> RegisterTrig0result32FieldData3Shift)
}

// RegisterTrig0result54Type ETC_TRIG Result Data 5/4 Register
type RegisterTrig0result54Type uint32

func (r *RegisterTrig0result54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig0result54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig0result54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig0result54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig0result54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig0result54FieldData4Shift = 0
	RegisterTrig0result54FieldData4Mask  = 0xfff
)

// GetData4 Result DATA4
func (r *RegisterTrig0result54Type) GetData4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0result54FieldData4Mask) >> RegisterTrig0result54FieldData4Shift)
}

const (
	RegisterTrig0result54FieldData5Shift = 16
	RegisterTrig0result54FieldData5Mask  = 0xfff0000
)

// GetData5 Result DATA5
func (r *RegisterTrig0result54Type) GetData5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0result54FieldData5Mask) >> RegisterTrig0result54FieldData5Shift)
}

// RegisterTrig0result76Type ETC_TRIG Result Data 7/6 Register
type RegisterTrig0result76Type uint32

func (r *RegisterTrig0result76Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig0result76Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig0result76Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig0result76Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig0result76Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig0result76FieldData6Shift = 0
	RegisterTrig0result76FieldData6Mask  = 0xfff
)

// GetData6 Result DATA6
func (r *RegisterTrig0result76Type) GetData6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0result76FieldData6Mask) >> RegisterTrig0result76FieldData6Shift)
}

const (
	RegisterTrig0result76FieldData7Shift = 16
	RegisterTrig0result76FieldData7Mask  = 0xfff0000
)

// GetData7 Result DATA7
func (r *RegisterTrig0result76Type) GetData7() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig0result76FieldData7Mask) >> RegisterTrig0result76FieldData7Shift)
}

// RegisterTrig1ctrlType ETC_TRIG1 Control Register
type RegisterTrig1ctrlType uint32

func (r *RegisterTrig1ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig1ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig1ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig1ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig1ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig1ctrlFieldSwtrigShift = 0
	RegisterTrig1ctrlFieldSwtrigMask  = 0x1
)

// GetSwtrig Software write 1 as the TRIGGER. This register is self-clearing.
func (r *RegisterTrig1ctrlType) GetSwtrig() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig1ctrlFieldSwtrigMask) != 0
}

// SetSwtrig Software write 1 as the TRIGGER. This register is self-clearing.
func (r *RegisterTrig1ctrlType) SetSwtrig(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig1ctrlFieldSwtrigMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig1ctrlFieldSwtrigMask)
	}
}

const (
	RegisterTrig1ctrlFieldTrigmodeShift = 4
	RegisterTrig1ctrlFieldTrigmodeMask  = 0x10
)

// GetTrigmode TRIG mode register. 1'b0: hardware trigger. 1'b1: software trigger.
func (r *RegisterTrig1ctrlType) GetTrigmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig1ctrlFieldTrigmodeMask) != 0
}

// SetTrigmode TRIG mode register. 1'b0: hardware trigger. 1'b1: software trigger.
func (r *RegisterTrig1ctrlType) SetTrigmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig1ctrlFieldTrigmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig1ctrlFieldTrigmodeMask)
	}
}

const (
	RegisterTrig1ctrlFieldTrigchainShift = 8
	RegisterTrig1ctrlFieldTrigchainMask  = 0x700
)

// GetTrigchain TRIG chain length to the ADC. 0: Trig length is 1; ... 7: Trig length is 8;
func (r *RegisterTrig1ctrlType) GetTrigchain() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1ctrlFieldTrigchainMask) >> RegisterTrig1ctrlFieldTrigchainShift)
}

// SetTrigchain TRIG chain length to the ADC. 0: Trig length is 1; ... 7: Trig length is 8;
func (r *RegisterTrig1ctrlType) SetTrigchain(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1ctrlFieldTrigchainMask)|(uint32(value)<<RegisterTrig1ctrlFieldTrigchainShift))
}

const (
	RegisterTrig1ctrlFieldTrigpriorityShift = 12
	RegisterTrig1ctrlFieldTrigpriorityMask  = 0x7000
)

// GetTrigpriority External trigger priority, 7 is highest, 0 is lowest .
func (r *RegisterTrig1ctrlType) GetTrigpriority() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1ctrlFieldTrigpriorityMask) >> RegisterTrig1ctrlFieldTrigpriorityShift)
}

// SetTrigpriority External trigger priority, 7 is highest, 0 is lowest .
func (r *RegisterTrig1ctrlType) SetTrigpriority(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1ctrlFieldTrigpriorityMask)|(uint32(value)<<RegisterTrig1ctrlFieldTrigpriorityShift))
}

const (
	RegisterTrig1ctrlFieldSyncmodeShift = 16
	RegisterTrig1ctrlFieldSyncmodeMask  = 0x10000
)

// GetSyncmode TRIG mode control . 1'b0: Disable sync mode; 1'b1: Enable sync mode
func (r *RegisterTrig1ctrlType) GetSyncmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig1ctrlFieldSyncmodeMask) != 0
}

// SetSyncmode TRIG mode control . 1'b0: Disable sync mode; 1'b1: Enable sync mode
func (r *RegisterTrig1ctrlType) SetSyncmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig1ctrlFieldSyncmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig1ctrlFieldSyncmodeMask)
	}
}

// RegisterTrig1counterType ETC_TRIG1 Counter Register
type RegisterTrig1counterType uint32

func (r *RegisterTrig1counterType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig1counterType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig1counterType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig1counterType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig1counterType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig1counterFieldInitdelayShift = 0
	RegisterTrig1counterFieldInitdelayMask  = 0xffff
)

// GetInitdelay TRIGGER initial delay counter
func (r *RegisterTrig1counterType) GetInitdelay() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1counterFieldInitdelayMask) >> RegisterTrig1counterFieldInitdelayShift)
}

// SetInitdelay TRIGGER initial delay counter
func (r *RegisterTrig1counterType) SetInitdelay(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1counterFieldInitdelayMask)|(uint32(value)<<RegisterTrig1counterFieldInitdelayShift))
}

const (
	RegisterTrig1counterFieldSampleintervalShift = 16
	RegisterTrig1counterFieldSampleintervalMask  = 0xffff0000
)

// GetSampleinterval TRIGGER sampling interval counter
func (r *RegisterTrig1counterType) GetSampleinterval() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1counterFieldSampleintervalMask) >> RegisterTrig1counterFieldSampleintervalShift)
}

// SetSampleinterval TRIGGER sampling interval counter
func (r *RegisterTrig1counterType) SetSampleinterval(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1counterFieldSampleintervalMask)|(uint32(value)<<RegisterTrig1counterFieldSampleintervalShift))
}

// RegisterTrig1chain10Type ETC_TRIG Chain 0/1 Register
type RegisterTrig1chain10Type uint32

func (r *RegisterTrig1chain10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig1chain10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig1chain10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig1chain10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig1chain10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig1chain10FieldCsel0Shift = 0
	RegisterTrig1chain10FieldCsel0Mask  = 0xf
)

// GetCsel0 CHAIN0 CSEL ADC channel selection
func (r *RegisterTrig1chain10Type) GetCsel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain10FieldCsel0Mask) >> RegisterTrig1chain10FieldCsel0Shift)
}

// SetCsel0 CHAIN0 CSEL ADC channel selection
func (r *RegisterTrig1chain10Type) SetCsel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain10FieldCsel0Mask)|(uint32(value)<<RegisterTrig1chain10FieldCsel0Shift))
}

const (
	RegisterTrig1chain10FieldHwts0Shift = 4
	RegisterTrig1chain10FieldHwts0Mask  = 0xff0
)

// GetHwts0 CHAIN0 HWTS ADC hardware trigger selection
func (r *RegisterTrig1chain10Type) GetHwts0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain10FieldHwts0Mask) >> RegisterTrig1chain10FieldHwts0Shift)
}

// SetHwts0 CHAIN0 HWTS ADC hardware trigger selection
func (r *RegisterTrig1chain10Type) SetHwts0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain10FieldHwts0Mask)|(uint32(value)<<RegisterTrig1chain10FieldHwts0Shift))
}

const (
	RegisterTrig1chain10FieldB2b0Shift = 12
	RegisterTrig1chain10FieldB2b0Mask  = 0x1000
)

// GetB2b0 CHAIN0 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig1chain10Type) GetB2b0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain10FieldB2b0Mask) != 0
}

// SetB2b0 CHAIN0 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig1chain10Type) SetB2b0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig1chain10FieldB2b0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain10FieldB2b0Mask)
	}
}

const (
	RegisterTrig1chain10FieldIe0Shift = 13
	RegisterTrig1chain10FieldIe0Mask  = 0x6000
)

// GetIe0 CHAIN0 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig1chain10Type) GetIe0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain10FieldIe0Mask) >> RegisterTrig1chain10FieldIe0Shift)
}

// SetIe0 CHAIN0 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig1chain10Type) SetIe0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain10FieldIe0Mask)|(uint32(value)<<RegisterTrig1chain10FieldIe0Shift))
}

const (
	RegisterTrig1chain10FieldCsel1Shift = 16
	RegisterTrig1chain10FieldCsel1Mask  = 0xf0000
)

// GetCsel1 CHAIN1 CSEL ADC channel selection
func (r *RegisterTrig1chain10Type) GetCsel1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain10FieldCsel1Mask) >> RegisterTrig1chain10FieldCsel1Shift)
}

// SetCsel1 CHAIN1 CSEL ADC channel selection
func (r *RegisterTrig1chain10Type) SetCsel1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain10FieldCsel1Mask)|(uint32(value)<<RegisterTrig1chain10FieldCsel1Shift))
}

const (
	RegisterTrig1chain10FieldHwts1Shift = 20
	RegisterTrig1chain10FieldHwts1Mask  = 0xff00000
)

// GetHwts1 CHAIN1 HWTS ADC hardware trigger selection
func (r *RegisterTrig1chain10Type) GetHwts1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain10FieldHwts1Mask) >> RegisterTrig1chain10FieldHwts1Shift)
}

// SetHwts1 CHAIN1 HWTS ADC hardware trigger selection
func (r *RegisterTrig1chain10Type) SetHwts1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain10FieldHwts1Mask)|(uint32(value)<<RegisterTrig1chain10FieldHwts1Shift))
}

const (
	RegisterTrig1chain10FieldB2b1Shift = 28
	RegisterTrig1chain10FieldB2b1Mask  = 0x10000000
)

// GetB2b1 CHAIN1 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig1chain10Type) GetB2b1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain10FieldB2b1Mask) != 0
}

// SetB2b1 CHAIN1 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig1chain10Type) SetB2b1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig1chain10FieldB2b1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain10FieldB2b1Mask)
	}
}

const (
	RegisterTrig1chain10FieldIe1Shift = 29
	RegisterTrig1chain10FieldIe1Mask  = 0x60000000
)

// GetIe1 CHAIN1 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig1chain10Type) GetIe1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain10FieldIe1Mask) >> RegisterTrig1chain10FieldIe1Shift)
}

// SetIe1 CHAIN1 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig1chain10Type) SetIe1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain10FieldIe1Mask)|(uint32(value)<<RegisterTrig1chain10FieldIe1Shift))
}

// RegisterTrig1chain32Type ETC_TRIG Chain 2/3 Register
type RegisterTrig1chain32Type uint32

func (r *RegisterTrig1chain32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig1chain32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig1chain32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig1chain32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig1chain32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig1chain32FieldCsel2Shift = 0
	RegisterTrig1chain32FieldCsel2Mask  = 0xf
)

// GetCsel2 CHAIN2 CSEL
func (r *RegisterTrig1chain32Type) GetCsel2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain32FieldCsel2Mask) >> RegisterTrig1chain32FieldCsel2Shift)
}

// SetCsel2 CHAIN2 CSEL
func (r *RegisterTrig1chain32Type) SetCsel2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain32FieldCsel2Mask)|(uint32(value)<<RegisterTrig1chain32FieldCsel2Shift))
}

const (
	RegisterTrig1chain32FieldHwts2Shift = 4
	RegisterTrig1chain32FieldHwts2Mask  = 0xff0
)

// GetHwts2 CHAIN2 HWTS
func (r *RegisterTrig1chain32Type) GetHwts2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain32FieldHwts2Mask) >> RegisterTrig1chain32FieldHwts2Shift)
}

// SetHwts2 CHAIN2 HWTS
func (r *RegisterTrig1chain32Type) SetHwts2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain32FieldHwts2Mask)|(uint32(value)<<RegisterTrig1chain32FieldHwts2Shift))
}

const (
	RegisterTrig1chain32FieldB2b2Shift = 12
	RegisterTrig1chain32FieldB2b2Mask  = 0x1000
)

// GetB2b2 CHAIN2 B2B
func (r *RegisterTrig1chain32Type) GetB2b2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain32FieldB2b2Mask) != 0
}

// SetB2b2 CHAIN2 B2B
func (r *RegisterTrig1chain32Type) SetB2b2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig1chain32FieldB2b2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain32FieldB2b2Mask)
	}
}

const (
	RegisterTrig1chain32FieldIe2Shift = 13
	RegisterTrig1chain32FieldIe2Mask  = 0x6000
)

// GetIe2 CHAIN2 IE
func (r *RegisterTrig1chain32Type) GetIe2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain32FieldIe2Mask) >> RegisterTrig1chain32FieldIe2Shift)
}

// SetIe2 CHAIN2 IE
func (r *RegisterTrig1chain32Type) SetIe2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain32FieldIe2Mask)|(uint32(value)<<RegisterTrig1chain32FieldIe2Shift))
}

const (
	RegisterTrig1chain32FieldCsel3Shift = 16
	RegisterTrig1chain32FieldCsel3Mask  = 0xf0000
)

// GetCsel3 CHAIN3 CSEL
func (r *RegisterTrig1chain32Type) GetCsel3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain32FieldCsel3Mask) >> RegisterTrig1chain32FieldCsel3Shift)
}

// SetCsel3 CHAIN3 CSEL
func (r *RegisterTrig1chain32Type) SetCsel3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain32FieldCsel3Mask)|(uint32(value)<<RegisterTrig1chain32FieldCsel3Shift))
}

const (
	RegisterTrig1chain32FieldHwts3Shift = 20
	RegisterTrig1chain32FieldHwts3Mask  = 0xff00000
)

// GetHwts3 CHAIN3 HWTS
func (r *RegisterTrig1chain32Type) GetHwts3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain32FieldHwts3Mask) >> RegisterTrig1chain32FieldHwts3Shift)
}

// SetHwts3 CHAIN3 HWTS
func (r *RegisterTrig1chain32Type) SetHwts3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain32FieldHwts3Mask)|(uint32(value)<<RegisterTrig1chain32FieldHwts3Shift))
}

const (
	RegisterTrig1chain32FieldB2b3Shift = 28
	RegisterTrig1chain32FieldB2b3Mask  = 0x10000000
)

// GetB2b3 CHAIN3 B2B
func (r *RegisterTrig1chain32Type) GetB2b3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain32FieldB2b3Mask) != 0
}

// SetB2b3 CHAIN3 B2B
func (r *RegisterTrig1chain32Type) SetB2b3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig1chain32FieldB2b3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain32FieldB2b3Mask)
	}
}

const (
	RegisterTrig1chain32FieldIe3Shift = 29
	RegisterTrig1chain32FieldIe3Mask  = 0x60000000
)

// GetIe3 CHAIN3 IE
func (r *RegisterTrig1chain32Type) GetIe3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain32FieldIe3Mask) >> RegisterTrig1chain32FieldIe3Shift)
}

// SetIe3 CHAIN3 IE
func (r *RegisterTrig1chain32Type) SetIe3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain32FieldIe3Mask)|(uint32(value)<<RegisterTrig1chain32FieldIe3Shift))
}

// RegisterTrig1chain54Type ETC_TRIG Chain 4/5 Register
type RegisterTrig1chain54Type uint32

func (r *RegisterTrig1chain54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig1chain54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig1chain54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig1chain54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig1chain54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig1chain54FieldCsel4Shift = 0
	RegisterTrig1chain54FieldCsel4Mask  = 0xf
)

// GetCsel4 CHAIN4 CSEL
func (r *RegisterTrig1chain54Type) GetCsel4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain54FieldCsel4Mask) >> RegisterTrig1chain54FieldCsel4Shift)
}

// SetCsel4 CHAIN4 CSEL
func (r *RegisterTrig1chain54Type) SetCsel4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain54FieldCsel4Mask)|(uint32(value)<<RegisterTrig1chain54FieldCsel4Shift))
}

const (
	RegisterTrig1chain54FieldHwts4Shift = 4
	RegisterTrig1chain54FieldHwts4Mask  = 0xff0
)

// GetHwts4 CHAIN4 HWTS
func (r *RegisterTrig1chain54Type) GetHwts4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain54FieldHwts4Mask) >> RegisterTrig1chain54FieldHwts4Shift)
}

// SetHwts4 CHAIN4 HWTS
func (r *RegisterTrig1chain54Type) SetHwts4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain54FieldHwts4Mask)|(uint32(value)<<RegisterTrig1chain54FieldHwts4Shift))
}

const (
	RegisterTrig1chain54FieldB2b4Shift = 12
	RegisterTrig1chain54FieldB2b4Mask  = 0x1000
)

// GetB2b4 CHAIN4 B2B
func (r *RegisterTrig1chain54Type) GetB2b4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain54FieldB2b4Mask) != 0
}

// SetB2b4 CHAIN4 B2B
func (r *RegisterTrig1chain54Type) SetB2b4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig1chain54FieldB2b4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain54FieldB2b4Mask)
	}
}

const (
	RegisterTrig1chain54FieldIe4Shift = 13
	RegisterTrig1chain54FieldIe4Mask  = 0x6000
)

// GetIe4 CHAIN4 IE
func (r *RegisterTrig1chain54Type) GetIe4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain54FieldIe4Mask) >> RegisterTrig1chain54FieldIe4Shift)
}

// SetIe4 CHAIN4 IE
func (r *RegisterTrig1chain54Type) SetIe4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain54FieldIe4Mask)|(uint32(value)<<RegisterTrig1chain54FieldIe4Shift))
}

const (
	RegisterTrig1chain54FieldCsel5Shift = 16
	RegisterTrig1chain54FieldCsel5Mask  = 0xf0000
)

// GetCsel5 CHAIN5 CSEL
func (r *RegisterTrig1chain54Type) GetCsel5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain54FieldCsel5Mask) >> RegisterTrig1chain54FieldCsel5Shift)
}

// SetCsel5 CHAIN5 CSEL
func (r *RegisterTrig1chain54Type) SetCsel5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain54FieldCsel5Mask)|(uint32(value)<<RegisterTrig1chain54FieldCsel5Shift))
}

const (
	RegisterTrig1chain54FieldHwts5Shift = 20
	RegisterTrig1chain54FieldHwts5Mask  = 0xff00000
)

// GetHwts5 CHAIN5 HWTS
func (r *RegisterTrig1chain54Type) GetHwts5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain54FieldHwts5Mask) >> RegisterTrig1chain54FieldHwts5Shift)
}

// SetHwts5 CHAIN5 HWTS
func (r *RegisterTrig1chain54Type) SetHwts5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain54FieldHwts5Mask)|(uint32(value)<<RegisterTrig1chain54FieldHwts5Shift))
}

const (
	RegisterTrig1chain54FieldB2b5Shift = 28
	RegisterTrig1chain54FieldB2b5Mask  = 0x10000000
)

// GetB2b5 CHAIN5 B2B
func (r *RegisterTrig1chain54Type) GetB2b5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain54FieldB2b5Mask) != 0
}

// SetB2b5 CHAIN5 B2B
func (r *RegisterTrig1chain54Type) SetB2b5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig1chain54FieldB2b5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain54FieldB2b5Mask)
	}
}

const (
	RegisterTrig1chain54FieldIe5Shift = 29
	RegisterTrig1chain54FieldIe5Mask  = 0x60000000
)

// GetIe5 CHAIN5 IE
func (r *RegisterTrig1chain54Type) GetIe5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain54FieldIe5Mask) >> RegisterTrig1chain54FieldIe5Shift)
}

// SetIe5 CHAIN5 IE
func (r *RegisterTrig1chain54Type) SetIe5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain54FieldIe5Mask)|(uint32(value)<<RegisterTrig1chain54FieldIe5Shift))
}

// RegisterTrig1chain76Type ETC_TRIG Chain 6/7 Register
type RegisterTrig1chain76Type uint32

func (r *RegisterTrig1chain76Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig1chain76Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig1chain76Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig1chain76Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig1chain76Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig1chain76FieldCsel6Shift = 0
	RegisterTrig1chain76FieldCsel6Mask  = 0xf
)

// GetCsel6 CHAIN6 CSEL
func (r *RegisterTrig1chain76Type) GetCsel6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain76FieldCsel6Mask) >> RegisterTrig1chain76FieldCsel6Shift)
}

// SetCsel6 CHAIN6 CSEL
func (r *RegisterTrig1chain76Type) SetCsel6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain76FieldCsel6Mask)|(uint32(value)<<RegisterTrig1chain76FieldCsel6Shift))
}

const (
	RegisterTrig1chain76FieldHwts6Shift = 4
	RegisterTrig1chain76FieldHwts6Mask  = 0xff0
)

// GetHwts6 CHAIN6 HWTS
func (r *RegisterTrig1chain76Type) GetHwts6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain76FieldHwts6Mask) >> RegisterTrig1chain76FieldHwts6Shift)
}

// SetHwts6 CHAIN6 HWTS
func (r *RegisterTrig1chain76Type) SetHwts6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain76FieldHwts6Mask)|(uint32(value)<<RegisterTrig1chain76FieldHwts6Shift))
}

const (
	RegisterTrig1chain76FieldB2b6Shift = 12
	RegisterTrig1chain76FieldB2b6Mask  = 0x1000
)

// GetB2b6 CHAIN6 B2B
func (r *RegisterTrig1chain76Type) GetB2b6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain76FieldB2b6Mask) != 0
}

// SetB2b6 CHAIN6 B2B
func (r *RegisterTrig1chain76Type) SetB2b6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig1chain76FieldB2b6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain76FieldB2b6Mask)
	}
}

const (
	RegisterTrig1chain76FieldIe6Shift = 13
	RegisterTrig1chain76FieldIe6Mask  = 0x6000
)

// GetIe6 CHAIN6 IE
func (r *RegisterTrig1chain76Type) GetIe6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain76FieldIe6Mask) >> RegisterTrig1chain76FieldIe6Shift)
}

// SetIe6 CHAIN6 IE
func (r *RegisterTrig1chain76Type) SetIe6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain76FieldIe6Mask)|(uint32(value)<<RegisterTrig1chain76FieldIe6Shift))
}

const (
	RegisterTrig1chain76FieldCsel7Shift = 16
	RegisterTrig1chain76FieldCsel7Mask  = 0xf0000
)

// GetCsel7 CHAIN7 CSEL
func (r *RegisterTrig1chain76Type) GetCsel7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain76FieldCsel7Mask) >> RegisterTrig1chain76FieldCsel7Shift)
}

// SetCsel7 CHAIN7 CSEL
func (r *RegisterTrig1chain76Type) SetCsel7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain76FieldCsel7Mask)|(uint32(value)<<RegisterTrig1chain76FieldCsel7Shift))
}

const (
	RegisterTrig1chain76FieldHwts7Shift = 20
	RegisterTrig1chain76FieldHwts7Mask  = 0xff00000
)

// GetHwts7 CHAIN7 HWTS
func (r *RegisterTrig1chain76Type) GetHwts7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain76FieldHwts7Mask) >> RegisterTrig1chain76FieldHwts7Shift)
}

// SetHwts7 CHAIN7 HWTS
func (r *RegisterTrig1chain76Type) SetHwts7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain76FieldHwts7Mask)|(uint32(value)<<RegisterTrig1chain76FieldHwts7Shift))
}

const (
	RegisterTrig1chain76FieldB2b7Shift = 28
	RegisterTrig1chain76FieldB2b7Mask  = 0x10000000
)

// GetB2b7 CHAIN7 B2B
func (r *RegisterTrig1chain76Type) GetB2b7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain76FieldB2b7Mask) != 0
}

// SetB2b7 CHAIN7 B2B
func (r *RegisterTrig1chain76Type) SetB2b7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig1chain76FieldB2b7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain76FieldB2b7Mask)
	}
}

const (
	RegisterTrig1chain76FieldIe7Shift = 29
	RegisterTrig1chain76FieldIe7Mask  = 0x60000000
)

// GetIe7 CHAIN7 IE
func (r *RegisterTrig1chain76Type) GetIe7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1chain76FieldIe7Mask) >> RegisterTrig1chain76FieldIe7Shift)
}

// SetIe7 CHAIN7 IE
func (r *RegisterTrig1chain76Type) SetIe7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig1chain76FieldIe7Mask)|(uint32(value)<<RegisterTrig1chain76FieldIe7Shift))
}

// RegisterTrig1result10Type ETC_TRIG Result Data 1/0 Register
type RegisterTrig1result10Type uint32

func (r *RegisterTrig1result10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig1result10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig1result10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig1result10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig1result10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig1result10FieldData0Shift = 0
	RegisterTrig1result10FieldData0Mask  = 0xfff
)

// GetData0 Result DATA0
func (r *RegisterTrig1result10Type) GetData0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1result10FieldData0Mask) >> RegisterTrig1result10FieldData0Shift)
}

const (
	RegisterTrig1result10FieldData1Shift = 16
	RegisterTrig1result10FieldData1Mask  = 0xfff0000
)

// GetData1 Result DATA1
func (r *RegisterTrig1result10Type) GetData1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1result10FieldData1Mask) >> RegisterTrig1result10FieldData1Shift)
}

// RegisterTrig1result32Type ETC_TRIG Result Data 3/2 Register
type RegisterTrig1result32Type uint32

func (r *RegisterTrig1result32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig1result32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig1result32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig1result32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig1result32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig1result32FieldData2Shift = 0
	RegisterTrig1result32FieldData2Mask  = 0xfff
)

// GetData2 Result DATA2
func (r *RegisterTrig1result32Type) GetData2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1result32FieldData2Mask) >> RegisterTrig1result32FieldData2Shift)
}

const (
	RegisterTrig1result32FieldData3Shift = 16
	RegisterTrig1result32FieldData3Mask  = 0xfff0000
)

// GetData3 Result DATA3
func (r *RegisterTrig1result32Type) GetData3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1result32FieldData3Mask) >> RegisterTrig1result32FieldData3Shift)
}

// RegisterTrig1result54Type ETC_TRIG Result Data 5/4 Register
type RegisterTrig1result54Type uint32

func (r *RegisterTrig1result54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig1result54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig1result54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig1result54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig1result54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig1result54FieldData4Shift = 0
	RegisterTrig1result54FieldData4Mask  = 0xfff
)

// GetData4 Result DATA4
func (r *RegisterTrig1result54Type) GetData4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1result54FieldData4Mask) >> RegisterTrig1result54FieldData4Shift)
}

const (
	RegisterTrig1result54FieldData5Shift = 16
	RegisterTrig1result54FieldData5Mask  = 0xfff0000
)

// GetData5 Result DATA5
func (r *RegisterTrig1result54Type) GetData5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1result54FieldData5Mask) >> RegisterTrig1result54FieldData5Shift)
}

// RegisterTrig1result76Type ETC_TRIG Result Data 7/6 Register
type RegisterTrig1result76Type uint32

func (r *RegisterTrig1result76Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig1result76Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig1result76Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig1result76Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig1result76Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig1result76FieldData6Shift = 0
	RegisterTrig1result76FieldData6Mask  = 0xfff
)

// GetData6 Result DATA6
func (r *RegisterTrig1result76Type) GetData6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1result76FieldData6Mask) >> RegisterTrig1result76FieldData6Shift)
}

const (
	RegisterTrig1result76FieldData7Shift = 16
	RegisterTrig1result76FieldData7Mask  = 0xfff0000
)

// GetData7 Result DATA7
func (r *RegisterTrig1result76Type) GetData7() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig1result76FieldData7Mask) >> RegisterTrig1result76FieldData7Shift)
}

// RegisterTrig2ctrlType ETC_TRIG2 Control Register
type RegisterTrig2ctrlType uint32

func (r *RegisterTrig2ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig2ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig2ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig2ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig2ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig2ctrlFieldSwtrigShift = 0
	RegisterTrig2ctrlFieldSwtrigMask  = 0x1
)

// GetSwtrig Software write 1 as the TRIGGER. This register is self-clearing.
func (r *RegisterTrig2ctrlType) GetSwtrig() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig2ctrlFieldSwtrigMask) != 0
}

// SetSwtrig Software write 1 as the TRIGGER. This register is self-clearing.
func (r *RegisterTrig2ctrlType) SetSwtrig(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig2ctrlFieldSwtrigMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig2ctrlFieldSwtrigMask)
	}
}

const (
	RegisterTrig2ctrlFieldTrigmodeShift = 4
	RegisterTrig2ctrlFieldTrigmodeMask  = 0x10
)

// GetTrigmode TRIG mode register. 1'b0: hardware trigger. 1'b1: software trigger.
func (r *RegisterTrig2ctrlType) GetTrigmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig2ctrlFieldTrigmodeMask) != 0
}

// SetTrigmode TRIG mode register. 1'b0: hardware trigger. 1'b1: software trigger.
func (r *RegisterTrig2ctrlType) SetTrigmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig2ctrlFieldTrigmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig2ctrlFieldTrigmodeMask)
	}
}

const (
	RegisterTrig2ctrlFieldTrigchainShift = 8
	RegisterTrig2ctrlFieldTrigchainMask  = 0x700
)

// GetTrigchain TRIG chain length to the ADC. 0: Trig length is 1; ... 7: Trig length is 8;
func (r *RegisterTrig2ctrlType) GetTrigchain() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2ctrlFieldTrigchainMask) >> RegisterTrig2ctrlFieldTrigchainShift)
}

// SetTrigchain TRIG chain length to the ADC. 0: Trig length is 1; ... 7: Trig length is 8;
func (r *RegisterTrig2ctrlType) SetTrigchain(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2ctrlFieldTrigchainMask)|(uint32(value)<<RegisterTrig2ctrlFieldTrigchainShift))
}

const (
	RegisterTrig2ctrlFieldTrigpriorityShift = 12
	RegisterTrig2ctrlFieldTrigpriorityMask  = 0x7000
)

// GetTrigpriority External trigger priority, 7 is highest, 0 is lowest .
func (r *RegisterTrig2ctrlType) GetTrigpriority() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2ctrlFieldTrigpriorityMask) >> RegisterTrig2ctrlFieldTrigpriorityShift)
}

// SetTrigpriority External trigger priority, 7 is highest, 0 is lowest .
func (r *RegisterTrig2ctrlType) SetTrigpriority(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2ctrlFieldTrigpriorityMask)|(uint32(value)<<RegisterTrig2ctrlFieldTrigpriorityShift))
}

const (
	RegisterTrig2ctrlFieldSyncmodeShift = 16
	RegisterTrig2ctrlFieldSyncmodeMask  = 0x10000
)

// GetSyncmode TRIG mode control . 1'b0: Disable sync mode; 1'b1: Enable sync mode
func (r *RegisterTrig2ctrlType) GetSyncmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig2ctrlFieldSyncmodeMask) != 0
}

// SetSyncmode TRIG mode control . 1'b0: Disable sync mode; 1'b1: Enable sync mode
func (r *RegisterTrig2ctrlType) SetSyncmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig2ctrlFieldSyncmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig2ctrlFieldSyncmodeMask)
	}
}

// RegisterTrig2counterType ETC_TRIG2 Counter Register
type RegisterTrig2counterType uint32

func (r *RegisterTrig2counterType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig2counterType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig2counterType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig2counterType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig2counterType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig2counterFieldInitdelayShift = 0
	RegisterTrig2counterFieldInitdelayMask  = 0xffff
)

// GetInitdelay TRIGGER initial delay counter
func (r *RegisterTrig2counterType) GetInitdelay() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2counterFieldInitdelayMask) >> RegisterTrig2counterFieldInitdelayShift)
}

// SetInitdelay TRIGGER initial delay counter
func (r *RegisterTrig2counterType) SetInitdelay(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2counterFieldInitdelayMask)|(uint32(value)<<RegisterTrig2counterFieldInitdelayShift))
}

const (
	RegisterTrig2counterFieldSampleintervalShift = 16
	RegisterTrig2counterFieldSampleintervalMask  = 0xffff0000
)

// GetSampleinterval TRIGGER sampling interval counter
func (r *RegisterTrig2counterType) GetSampleinterval() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2counterFieldSampleintervalMask) >> RegisterTrig2counterFieldSampleintervalShift)
}

// SetSampleinterval TRIGGER sampling interval counter
func (r *RegisterTrig2counterType) SetSampleinterval(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2counterFieldSampleintervalMask)|(uint32(value)<<RegisterTrig2counterFieldSampleintervalShift))
}

// RegisterTrig2chain10Type ETC_TRIG Chain 0/1 Register
type RegisterTrig2chain10Type uint32

func (r *RegisterTrig2chain10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig2chain10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig2chain10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig2chain10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig2chain10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig2chain10FieldCsel0Shift = 0
	RegisterTrig2chain10FieldCsel0Mask  = 0xf
)

// GetCsel0 CHAIN0 CSEL ADC channel selection
func (r *RegisterTrig2chain10Type) GetCsel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain10FieldCsel0Mask) >> RegisterTrig2chain10FieldCsel0Shift)
}

// SetCsel0 CHAIN0 CSEL ADC channel selection
func (r *RegisterTrig2chain10Type) SetCsel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain10FieldCsel0Mask)|(uint32(value)<<RegisterTrig2chain10FieldCsel0Shift))
}

const (
	RegisterTrig2chain10FieldHwts0Shift = 4
	RegisterTrig2chain10FieldHwts0Mask  = 0xff0
)

// GetHwts0 CHAIN0 HWTS ADC hardware trigger selection
func (r *RegisterTrig2chain10Type) GetHwts0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain10FieldHwts0Mask) >> RegisterTrig2chain10FieldHwts0Shift)
}

// SetHwts0 CHAIN0 HWTS ADC hardware trigger selection
func (r *RegisterTrig2chain10Type) SetHwts0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain10FieldHwts0Mask)|(uint32(value)<<RegisterTrig2chain10FieldHwts0Shift))
}

const (
	RegisterTrig2chain10FieldB2b0Shift = 12
	RegisterTrig2chain10FieldB2b0Mask  = 0x1000
)

// GetB2b0 CHAIN0 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig2chain10Type) GetB2b0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain10FieldB2b0Mask) != 0
}

// SetB2b0 CHAIN0 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig2chain10Type) SetB2b0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig2chain10FieldB2b0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain10FieldB2b0Mask)
	}
}

const (
	RegisterTrig2chain10FieldIe0Shift = 13
	RegisterTrig2chain10FieldIe0Mask  = 0x6000
)

// GetIe0 CHAIN0 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig2chain10Type) GetIe0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain10FieldIe0Mask) >> RegisterTrig2chain10FieldIe0Shift)
}

// SetIe0 CHAIN0 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig2chain10Type) SetIe0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain10FieldIe0Mask)|(uint32(value)<<RegisterTrig2chain10FieldIe0Shift))
}

const (
	RegisterTrig2chain10FieldCsel1Shift = 16
	RegisterTrig2chain10FieldCsel1Mask  = 0xf0000
)

// GetCsel1 CHAIN1 CSEL ADC channel selection
func (r *RegisterTrig2chain10Type) GetCsel1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain10FieldCsel1Mask) >> RegisterTrig2chain10FieldCsel1Shift)
}

// SetCsel1 CHAIN1 CSEL ADC channel selection
func (r *RegisterTrig2chain10Type) SetCsel1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain10FieldCsel1Mask)|(uint32(value)<<RegisterTrig2chain10FieldCsel1Shift))
}

const (
	RegisterTrig2chain10FieldHwts1Shift = 20
	RegisterTrig2chain10FieldHwts1Mask  = 0xff00000
)

// GetHwts1 CHAIN1 HWTS ADC hardware trigger selection
func (r *RegisterTrig2chain10Type) GetHwts1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain10FieldHwts1Mask) >> RegisterTrig2chain10FieldHwts1Shift)
}

// SetHwts1 CHAIN1 HWTS ADC hardware trigger selection
func (r *RegisterTrig2chain10Type) SetHwts1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain10FieldHwts1Mask)|(uint32(value)<<RegisterTrig2chain10FieldHwts1Shift))
}

const (
	RegisterTrig2chain10FieldB2b1Shift = 28
	RegisterTrig2chain10FieldB2b1Mask  = 0x10000000
)

// GetB2b1 CHAIN1 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig2chain10Type) GetB2b1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain10FieldB2b1Mask) != 0
}

// SetB2b1 CHAIN1 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig2chain10Type) SetB2b1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig2chain10FieldB2b1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain10FieldB2b1Mask)
	}
}

const (
	RegisterTrig2chain10FieldIe1Shift = 29
	RegisterTrig2chain10FieldIe1Mask  = 0x60000000
)

// GetIe1 CHAIN1 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig2chain10Type) GetIe1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain10FieldIe1Mask) >> RegisterTrig2chain10FieldIe1Shift)
}

// SetIe1 CHAIN1 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig2chain10Type) SetIe1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain10FieldIe1Mask)|(uint32(value)<<RegisterTrig2chain10FieldIe1Shift))
}

// RegisterTrig2chain32Type ETC_TRIG Chain 2/3 Register
type RegisterTrig2chain32Type uint32

func (r *RegisterTrig2chain32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig2chain32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig2chain32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig2chain32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig2chain32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig2chain32FieldCsel2Shift = 0
	RegisterTrig2chain32FieldCsel2Mask  = 0xf
)

// GetCsel2 CHAIN2 CSEL
func (r *RegisterTrig2chain32Type) GetCsel2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain32FieldCsel2Mask) >> RegisterTrig2chain32FieldCsel2Shift)
}

// SetCsel2 CHAIN2 CSEL
func (r *RegisterTrig2chain32Type) SetCsel2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain32FieldCsel2Mask)|(uint32(value)<<RegisterTrig2chain32FieldCsel2Shift))
}

const (
	RegisterTrig2chain32FieldHwts2Shift = 4
	RegisterTrig2chain32FieldHwts2Mask  = 0xff0
)

// GetHwts2 CHAIN2 HWTS
func (r *RegisterTrig2chain32Type) GetHwts2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain32FieldHwts2Mask) >> RegisterTrig2chain32FieldHwts2Shift)
}

// SetHwts2 CHAIN2 HWTS
func (r *RegisterTrig2chain32Type) SetHwts2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain32FieldHwts2Mask)|(uint32(value)<<RegisterTrig2chain32FieldHwts2Shift))
}

const (
	RegisterTrig2chain32FieldB2b2Shift = 12
	RegisterTrig2chain32FieldB2b2Mask  = 0x1000
)

// GetB2b2 CHAIN2 B2B
func (r *RegisterTrig2chain32Type) GetB2b2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain32FieldB2b2Mask) != 0
}

// SetB2b2 CHAIN2 B2B
func (r *RegisterTrig2chain32Type) SetB2b2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig2chain32FieldB2b2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain32FieldB2b2Mask)
	}
}

const (
	RegisterTrig2chain32FieldIe2Shift = 13
	RegisterTrig2chain32FieldIe2Mask  = 0x6000
)

// GetIe2 CHAIN2 IE
func (r *RegisterTrig2chain32Type) GetIe2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain32FieldIe2Mask) >> RegisterTrig2chain32FieldIe2Shift)
}

// SetIe2 CHAIN2 IE
func (r *RegisterTrig2chain32Type) SetIe2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain32FieldIe2Mask)|(uint32(value)<<RegisterTrig2chain32FieldIe2Shift))
}

const (
	RegisterTrig2chain32FieldCsel3Shift = 16
	RegisterTrig2chain32FieldCsel3Mask  = 0xf0000
)

// GetCsel3 CHAIN3 CSEL
func (r *RegisterTrig2chain32Type) GetCsel3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain32FieldCsel3Mask) >> RegisterTrig2chain32FieldCsel3Shift)
}

// SetCsel3 CHAIN3 CSEL
func (r *RegisterTrig2chain32Type) SetCsel3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain32FieldCsel3Mask)|(uint32(value)<<RegisterTrig2chain32FieldCsel3Shift))
}

const (
	RegisterTrig2chain32FieldHwts3Shift = 20
	RegisterTrig2chain32FieldHwts3Mask  = 0xff00000
)

// GetHwts3 CHAIN3 HWTS
func (r *RegisterTrig2chain32Type) GetHwts3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain32FieldHwts3Mask) >> RegisterTrig2chain32FieldHwts3Shift)
}

// SetHwts3 CHAIN3 HWTS
func (r *RegisterTrig2chain32Type) SetHwts3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain32FieldHwts3Mask)|(uint32(value)<<RegisterTrig2chain32FieldHwts3Shift))
}

const (
	RegisterTrig2chain32FieldB2b3Shift = 28
	RegisterTrig2chain32FieldB2b3Mask  = 0x10000000
)

// GetB2b3 CHAIN3 B2B
func (r *RegisterTrig2chain32Type) GetB2b3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain32FieldB2b3Mask) != 0
}

// SetB2b3 CHAIN3 B2B
func (r *RegisterTrig2chain32Type) SetB2b3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig2chain32FieldB2b3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain32FieldB2b3Mask)
	}
}

const (
	RegisterTrig2chain32FieldIe3Shift = 29
	RegisterTrig2chain32FieldIe3Mask  = 0x60000000
)

// GetIe3 CHAIN3 IE
func (r *RegisterTrig2chain32Type) GetIe3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain32FieldIe3Mask) >> RegisterTrig2chain32FieldIe3Shift)
}

// SetIe3 CHAIN3 IE
func (r *RegisterTrig2chain32Type) SetIe3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain32FieldIe3Mask)|(uint32(value)<<RegisterTrig2chain32FieldIe3Shift))
}

// RegisterTrig2chain54Type ETC_TRIG Chain 4/5 Register
type RegisterTrig2chain54Type uint32

func (r *RegisterTrig2chain54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig2chain54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig2chain54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig2chain54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig2chain54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig2chain54FieldCsel4Shift = 0
	RegisterTrig2chain54FieldCsel4Mask  = 0xf
)

// GetCsel4 CHAIN4 CSEL
func (r *RegisterTrig2chain54Type) GetCsel4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain54FieldCsel4Mask) >> RegisterTrig2chain54FieldCsel4Shift)
}

// SetCsel4 CHAIN4 CSEL
func (r *RegisterTrig2chain54Type) SetCsel4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain54FieldCsel4Mask)|(uint32(value)<<RegisterTrig2chain54FieldCsel4Shift))
}

const (
	RegisterTrig2chain54FieldHwts4Shift = 4
	RegisterTrig2chain54FieldHwts4Mask  = 0xff0
)

// GetHwts4 CHAIN4 HWTS
func (r *RegisterTrig2chain54Type) GetHwts4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain54FieldHwts4Mask) >> RegisterTrig2chain54FieldHwts4Shift)
}

// SetHwts4 CHAIN4 HWTS
func (r *RegisterTrig2chain54Type) SetHwts4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain54FieldHwts4Mask)|(uint32(value)<<RegisterTrig2chain54FieldHwts4Shift))
}

const (
	RegisterTrig2chain54FieldB2b4Shift = 12
	RegisterTrig2chain54FieldB2b4Mask  = 0x1000
)

// GetB2b4 CHAIN4 B2B
func (r *RegisterTrig2chain54Type) GetB2b4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain54FieldB2b4Mask) != 0
}

// SetB2b4 CHAIN4 B2B
func (r *RegisterTrig2chain54Type) SetB2b4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig2chain54FieldB2b4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain54FieldB2b4Mask)
	}
}

const (
	RegisterTrig2chain54FieldIe4Shift = 13
	RegisterTrig2chain54FieldIe4Mask  = 0x6000
)

// GetIe4 CHAIN4 IE
func (r *RegisterTrig2chain54Type) GetIe4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain54FieldIe4Mask) >> RegisterTrig2chain54FieldIe4Shift)
}

// SetIe4 CHAIN4 IE
func (r *RegisterTrig2chain54Type) SetIe4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain54FieldIe4Mask)|(uint32(value)<<RegisterTrig2chain54FieldIe4Shift))
}

const (
	RegisterTrig2chain54FieldCsel5Shift = 16
	RegisterTrig2chain54FieldCsel5Mask  = 0xf0000
)

// GetCsel5 CHAIN5 CSEL
func (r *RegisterTrig2chain54Type) GetCsel5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain54FieldCsel5Mask) >> RegisterTrig2chain54FieldCsel5Shift)
}

// SetCsel5 CHAIN5 CSEL
func (r *RegisterTrig2chain54Type) SetCsel5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain54FieldCsel5Mask)|(uint32(value)<<RegisterTrig2chain54FieldCsel5Shift))
}

const (
	RegisterTrig2chain54FieldHwts5Shift = 20
	RegisterTrig2chain54FieldHwts5Mask  = 0xff00000
)

// GetHwts5 CHAIN5 HWTS
func (r *RegisterTrig2chain54Type) GetHwts5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain54FieldHwts5Mask) >> RegisterTrig2chain54FieldHwts5Shift)
}

// SetHwts5 CHAIN5 HWTS
func (r *RegisterTrig2chain54Type) SetHwts5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain54FieldHwts5Mask)|(uint32(value)<<RegisterTrig2chain54FieldHwts5Shift))
}

const (
	RegisterTrig2chain54FieldB2b5Shift = 28
	RegisterTrig2chain54FieldB2b5Mask  = 0x10000000
)

// GetB2b5 CHAIN5 B2B
func (r *RegisterTrig2chain54Type) GetB2b5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain54FieldB2b5Mask) != 0
}

// SetB2b5 CHAIN5 B2B
func (r *RegisterTrig2chain54Type) SetB2b5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig2chain54FieldB2b5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain54FieldB2b5Mask)
	}
}

const (
	RegisterTrig2chain54FieldIe5Shift = 29
	RegisterTrig2chain54FieldIe5Mask  = 0x60000000
)

// GetIe5 CHAIN5 IE
func (r *RegisterTrig2chain54Type) GetIe5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain54FieldIe5Mask) >> RegisterTrig2chain54FieldIe5Shift)
}

// SetIe5 CHAIN5 IE
func (r *RegisterTrig2chain54Type) SetIe5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain54FieldIe5Mask)|(uint32(value)<<RegisterTrig2chain54FieldIe5Shift))
}

// RegisterTrig2chain76Type ETC_TRIG Chain 6/7 Register
type RegisterTrig2chain76Type uint32

func (r *RegisterTrig2chain76Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig2chain76Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig2chain76Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig2chain76Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig2chain76Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig2chain76FieldCsel6Shift = 0
	RegisterTrig2chain76FieldCsel6Mask  = 0xf
)

// GetCsel6 CHAIN6 CSEL
func (r *RegisterTrig2chain76Type) GetCsel6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain76FieldCsel6Mask) >> RegisterTrig2chain76FieldCsel6Shift)
}

// SetCsel6 CHAIN6 CSEL
func (r *RegisterTrig2chain76Type) SetCsel6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain76FieldCsel6Mask)|(uint32(value)<<RegisterTrig2chain76FieldCsel6Shift))
}

const (
	RegisterTrig2chain76FieldHwts6Shift = 4
	RegisterTrig2chain76FieldHwts6Mask  = 0xff0
)

// GetHwts6 CHAIN6 HWTS
func (r *RegisterTrig2chain76Type) GetHwts6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain76FieldHwts6Mask) >> RegisterTrig2chain76FieldHwts6Shift)
}

// SetHwts6 CHAIN6 HWTS
func (r *RegisterTrig2chain76Type) SetHwts6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain76FieldHwts6Mask)|(uint32(value)<<RegisterTrig2chain76FieldHwts6Shift))
}

const (
	RegisterTrig2chain76FieldB2b6Shift = 12
	RegisterTrig2chain76FieldB2b6Mask  = 0x1000
)

// GetB2b6 CHAIN6 B2B
func (r *RegisterTrig2chain76Type) GetB2b6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain76FieldB2b6Mask) != 0
}

// SetB2b6 CHAIN6 B2B
func (r *RegisterTrig2chain76Type) SetB2b6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig2chain76FieldB2b6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain76FieldB2b6Mask)
	}
}

const (
	RegisterTrig2chain76FieldIe6Shift = 13
	RegisterTrig2chain76FieldIe6Mask  = 0x6000
)

// GetIe6 CHAIN6 IE
func (r *RegisterTrig2chain76Type) GetIe6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain76FieldIe6Mask) >> RegisterTrig2chain76FieldIe6Shift)
}

// SetIe6 CHAIN6 IE
func (r *RegisterTrig2chain76Type) SetIe6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain76FieldIe6Mask)|(uint32(value)<<RegisterTrig2chain76FieldIe6Shift))
}

const (
	RegisterTrig2chain76FieldCsel7Shift = 16
	RegisterTrig2chain76FieldCsel7Mask  = 0xf0000
)

// GetCsel7 CHAIN7 CSEL
func (r *RegisterTrig2chain76Type) GetCsel7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain76FieldCsel7Mask) >> RegisterTrig2chain76FieldCsel7Shift)
}

// SetCsel7 CHAIN7 CSEL
func (r *RegisterTrig2chain76Type) SetCsel7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain76FieldCsel7Mask)|(uint32(value)<<RegisterTrig2chain76FieldCsel7Shift))
}

const (
	RegisterTrig2chain76FieldHwts7Shift = 20
	RegisterTrig2chain76FieldHwts7Mask  = 0xff00000
)

// GetHwts7 CHAIN7 HWTS
func (r *RegisterTrig2chain76Type) GetHwts7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain76FieldHwts7Mask) >> RegisterTrig2chain76FieldHwts7Shift)
}

// SetHwts7 CHAIN7 HWTS
func (r *RegisterTrig2chain76Type) SetHwts7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain76FieldHwts7Mask)|(uint32(value)<<RegisterTrig2chain76FieldHwts7Shift))
}

const (
	RegisterTrig2chain76FieldB2b7Shift = 28
	RegisterTrig2chain76FieldB2b7Mask  = 0x10000000
)

// GetB2b7 CHAIN7 B2B
func (r *RegisterTrig2chain76Type) GetB2b7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain76FieldB2b7Mask) != 0
}

// SetB2b7 CHAIN7 B2B
func (r *RegisterTrig2chain76Type) SetB2b7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig2chain76FieldB2b7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain76FieldB2b7Mask)
	}
}

const (
	RegisterTrig2chain76FieldIe7Shift = 29
	RegisterTrig2chain76FieldIe7Mask  = 0x60000000
)

// GetIe7 CHAIN7 IE
func (r *RegisterTrig2chain76Type) GetIe7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2chain76FieldIe7Mask) >> RegisterTrig2chain76FieldIe7Shift)
}

// SetIe7 CHAIN7 IE
func (r *RegisterTrig2chain76Type) SetIe7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig2chain76FieldIe7Mask)|(uint32(value)<<RegisterTrig2chain76FieldIe7Shift))
}

// RegisterTrig2result10Type ETC_TRIG Result Data 1/0 Register
type RegisterTrig2result10Type uint32

func (r *RegisterTrig2result10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig2result10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig2result10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig2result10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig2result10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig2result10FieldData0Shift = 0
	RegisterTrig2result10FieldData0Mask  = 0xfff
)

// GetData0 Result DATA0
func (r *RegisterTrig2result10Type) GetData0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2result10FieldData0Mask) >> RegisterTrig2result10FieldData0Shift)
}

const (
	RegisterTrig2result10FieldData1Shift = 16
	RegisterTrig2result10FieldData1Mask  = 0xfff0000
)

// GetData1 Result DATA1
func (r *RegisterTrig2result10Type) GetData1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2result10FieldData1Mask) >> RegisterTrig2result10FieldData1Shift)
}

// RegisterTrig2result32Type ETC_TRIG Result Data 3/2 Register
type RegisterTrig2result32Type uint32

func (r *RegisterTrig2result32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig2result32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig2result32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig2result32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig2result32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig2result32FieldData2Shift = 0
	RegisterTrig2result32FieldData2Mask  = 0xfff
)

// GetData2 Result DATA2
func (r *RegisterTrig2result32Type) GetData2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2result32FieldData2Mask) >> RegisterTrig2result32FieldData2Shift)
}

const (
	RegisterTrig2result32FieldData3Shift = 16
	RegisterTrig2result32FieldData3Mask  = 0xfff0000
)

// GetData3 Result DATA3
func (r *RegisterTrig2result32Type) GetData3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2result32FieldData3Mask) >> RegisterTrig2result32FieldData3Shift)
}

// RegisterTrig2result54Type ETC_TRIG Result Data 5/4 Register
type RegisterTrig2result54Type uint32

func (r *RegisterTrig2result54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig2result54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig2result54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig2result54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig2result54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig2result54FieldData4Shift = 0
	RegisterTrig2result54FieldData4Mask  = 0xfff
)

// GetData4 Result DATA4
func (r *RegisterTrig2result54Type) GetData4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2result54FieldData4Mask) >> RegisterTrig2result54FieldData4Shift)
}

const (
	RegisterTrig2result54FieldData5Shift = 16
	RegisterTrig2result54FieldData5Mask  = 0xfff0000
)

// GetData5 Result DATA5
func (r *RegisterTrig2result54Type) GetData5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2result54FieldData5Mask) >> RegisterTrig2result54FieldData5Shift)
}

// RegisterTrig2result76Type ETC_TRIG Result Data 7/6 Register
type RegisterTrig2result76Type uint32

func (r *RegisterTrig2result76Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig2result76Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig2result76Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig2result76Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig2result76Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig2result76FieldData6Shift = 0
	RegisterTrig2result76FieldData6Mask  = 0xfff
)

// GetData6 Result DATA6
func (r *RegisterTrig2result76Type) GetData6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2result76FieldData6Mask) >> RegisterTrig2result76FieldData6Shift)
}

const (
	RegisterTrig2result76FieldData7Shift = 16
	RegisterTrig2result76FieldData7Mask  = 0xfff0000
)

// GetData7 Result DATA7
func (r *RegisterTrig2result76Type) GetData7() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig2result76FieldData7Mask) >> RegisterTrig2result76FieldData7Shift)
}

// RegisterTrig3ctrlType ETC_TRIG3 Control Register
type RegisterTrig3ctrlType uint32

func (r *RegisterTrig3ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig3ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig3ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig3ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig3ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig3ctrlFieldSwtrigShift = 0
	RegisterTrig3ctrlFieldSwtrigMask  = 0x1
)

// GetSwtrig Software write 1 as the TRIGGER. This register is self-clearing.
func (r *RegisterTrig3ctrlType) GetSwtrig() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig3ctrlFieldSwtrigMask) != 0
}

// SetSwtrig Software write 1 as the TRIGGER. This register is self-clearing.
func (r *RegisterTrig3ctrlType) SetSwtrig(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig3ctrlFieldSwtrigMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig3ctrlFieldSwtrigMask)
	}
}

const (
	RegisterTrig3ctrlFieldTrigmodeShift = 4
	RegisterTrig3ctrlFieldTrigmodeMask  = 0x10
)

// GetTrigmode TRIG mode register. 1'b0: hardware trigger. 1'b1: software trigger.
func (r *RegisterTrig3ctrlType) GetTrigmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig3ctrlFieldTrigmodeMask) != 0
}

// SetTrigmode TRIG mode register. 1'b0: hardware trigger. 1'b1: software trigger.
func (r *RegisterTrig3ctrlType) SetTrigmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig3ctrlFieldTrigmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig3ctrlFieldTrigmodeMask)
	}
}

const (
	RegisterTrig3ctrlFieldTrigchainShift = 8
	RegisterTrig3ctrlFieldTrigchainMask  = 0x700
)

// GetTrigchain TRIG chain length to the ADC. 0: Trig length is 1; ... 7: Trig length is 8;
func (r *RegisterTrig3ctrlType) GetTrigchain() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3ctrlFieldTrigchainMask) >> RegisterTrig3ctrlFieldTrigchainShift)
}

// SetTrigchain TRIG chain length to the ADC. 0: Trig length is 1; ... 7: Trig length is 8;
func (r *RegisterTrig3ctrlType) SetTrigchain(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3ctrlFieldTrigchainMask)|(uint32(value)<<RegisterTrig3ctrlFieldTrigchainShift))
}

const (
	RegisterTrig3ctrlFieldTrigpriorityShift = 12
	RegisterTrig3ctrlFieldTrigpriorityMask  = 0x7000
)

// GetTrigpriority External trigger priority, 7 is highest, 0 is lowest .
func (r *RegisterTrig3ctrlType) GetTrigpriority() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3ctrlFieldTrigpriorityMask) >> RegisterTrig3ctrlFieldTrigpriorityShift)
}

// SetTrigpriority External trigger priority, 7 is highest, 0 is lowest .
func (r *RegisterTrig3ctrlType) SetTrigpriority(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3ctrlFieldTrigpriorityMask)|(uint32(value)<<RegisterTrig3ctrlFieldTrigpriorityShift))
}

const (
	RegisterTrig3ctrlFieldSyncmodeShift = 16
	RegisterTrig3ctrlFieldSyncmodeMask  = 0x10000
)

// GetSyncmode TRIG mode control . 1'b0: Disable sync mode; 1'b1: Enable sync mode
func (r *RegisterTrig3ctrlType) GetSyncmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig3ctrlFieldSyncmodeMask) != 0
}

// SetSyncmode TRIG mode control . 1'b0: Disable sync mode; 1'b1: Enable sync mode
func (r *RegisterTrig3ctrlType) SetSyncmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig3ctrlFieldSyncmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig3ctrlFieldSyncmodeMask)
	}
}

// RegisterTrig3counterType ETC_TRIG3 Counter Register
type RegisterTrig3counterType uint32

func (r *RegisterTrig3counterType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig3counterType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig3counterType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig3counterType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig3counterType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig3counterFieldInitdelayShift = 0
	RegisterTrig3counterFieldInitdelayMask  = 0xffff
)

// GetInitdelay TRIGGER initial delay counter
func (r *RegisterTrig3counterType) GetInitdelay() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3counterFieldInitdelayMask) >> RegisterTrig3counterFieldInitdelayShift)
}

// SetInitdelay TRIGGER initial delay counter
func (r *RegisterTrig3counterType) SetInitdelay(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3counterFieldInitdelayMask)|(uint32(value)<<RegisterTrig3counterFieldInitdelayShift))
}

const (
	RegisterTrig3counterFieldSampleintervalShift = 16
	RegisterTrig3counterFieldSampleintervalMask  = 0xffff0000
)

// GetSampleinterval TRIGGER sampling interval counter
func (r *RegisterTrig3counterType) GetSampleinterval() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3counterFieldSampleintervalMask) >> RegisterTrig3counterFieldSampleintervalShift)
}

// SetSampleinterval TRIGGER sampling interval counter
func (r *RegisterTrig3counterType) SetSampleinterval(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3counterFieldSampleintervalMask)|(uint32(value)<<RegisterTrig3counterFieldSampleintervalShift))
}

// RegisterTrig3chain10Type ETC_TRIG Chain 0/1 Register
type RegisterTrig3chain10Type uint32

func (r *RegisterTrig3chain10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig3chain10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig3chain10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig3chain10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig3chain10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig3chain10FieldCsel0Shift = 0
	RegisterTrig3chain10FieldCsel0Mask  = 0xf
)

// GetCsel0 CHAIN0 CSEL ADC channel selection
func (r *RegisterTrig3chain10Type) GetCsel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain10FieldCsel0Mask) >> RegisterTrig3chain10FieldCsel0Shift)
}

// SetCsel0 CHAIN0 CSEL ADC channel selection
func (r *RegisterTrig3chain10Type) SetCsel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain10FieldCsel0Mask)|(uint32(value)<<RegisterTrig3chain10FieldCsel0Shift))
}

const (
	RegisterTrig3chain10FieldHwts0Shift = 4
	RegisterTrig3chain10FieldHwts0Mask  = 0xff0
)

// GetHwts0 CHAIN0 HWTS ADC hardware trigger selection
func (r *RegisterTrig3chain10Type) GetHwts0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain10FieldHwts0Mask) >> RegisterTrig3chain10FieldHwts0Shift)
}

// SetHwts0 CHAIN0 HWTS ADC hardware trigger selection
func (r *RegisterTrig3chain10Type) SetHwts0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain10FieldHwts0Mask)|(uint32(value)<<RegisterTrig3chain10FieldHwts0Shift))
}

const (
	RegisterTrig3chain10FieldB2b0Shift = 12
	RegisterTrig3chain10FieldB2b0Mask  = 0x1000
)

// GetB2b0 CHAIN0 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig3chain10Type) GetB2b0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain10FieldB2b0Mask) != 0
}

// SetB2b0 CHAIN0 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig3chain10Type) SetB2b0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig3chain10FieldB2b0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain10FieldB2b0Mask)
	}
}

const (
	RegisterTrig3chain10FieldIe0Shift = 13
	RegisterTrig3chain10FieldIe0Mask  = 0x6000
)

// GetIe0 CHAIN0 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig3chain10Type) GetIe0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain10FieldIe0Mask) >> RegisterTrig3chain10FieldIe0Shift)
}

// SetIe0 CHAIN0 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig3chain10Type) SetIe0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain10FieldIe0Mask)|(uint32(value)<<RegisterTrig3chain10FieldIe0Shift))
}

const (
	RegisterTrig3chain10FieldCsel1Shift = 16
	RegisterTrig3chain10FieldCsel1Mask  = 0xf0000
)

// GetCsel1 CHAIN1 CSEL ADC channel selection
func (r *RegisterTrig3chain10Type) GetCsel1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain10FieldCsel1Mask) >> RegisterTrig3chain10FieldCsel1Shift)
}

// SetCsel1 CHAIN1 CSEL ADC channel selection
func (r *RegisterTrig3chain10Type) SetCsel1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain10FieldCsel1Mask)|(uint32(value)<<RegisterTrig3chain10FieldCsel1Shift))
}

const (
	RegisterTrig3chain10FieldHwts1Shift = 20
	RegisterTrig3chain10FieldHwts1Mask  = 0xff00000
)

// GetHwts1 CHAIN1 HWTS ADC hardware trigger selection
func (r *RegisterTrig3chain10Type) GetHwts1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain10FieldHwts1Mask) >> RegisterTrig3chain10FieldHwts1Shift)
}

// SetHwts1 CHAIN1 HWTS ADC hardware trigger selection
func (r *RegisterTrig3chain10Type) SetHwts1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain10FieldHwts1Mask)|(uint32(value)<<RegisterTrig3chain10FieldHwts1Shift))
}

const (
	RegisterTrig3chain10FieldB2b1Shift = 28
	RegisterTrig3chain10FieldB2b1Mask  = 0x10000000
)

// GetB2b1 CHAIN1 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig3chain10Type) GetB2b1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain10FieldB2b1Mask) != 0
}

// SetB2b1 CHAIN1 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig3chain10Type) SetB2b1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig3chain10FieldB2b1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain10FieldB2b1Mask)
	}
}

const (
	RegisterTrig3chain10FieldIe1Shift = 29
	RegisterTrig3chain10FieldIe1Mask  = 0x60000000
)

// GetIe1 CHAIN1 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig3chain10Type) GetIe1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain10FieldIe1Mask) >> RegisterTrig3chain10FieldIe1Shift)
}

// SetIe1 CHAIN1 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig3chain10Type) SetIe1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain10FieldIe1Mask)|(uint32(value)<<RegisterTrig3chain10FieldIe1Shift))
}

// RegisterTrig3chain32Type ETC_TRIG Chain 2/3 Register
type RegisterTrig3chain32Type uint32

func (r *RegisterTrig3chain32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig3chain32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig3chain32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig3chain32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig3chain32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig3chain32FieldCsel2Shift = 0
	RegisterTrig3chain32FieldCsel2Mask  = 0xf
)

// GetCsel2 CHAIN2 CSEL
func (r *RegisterTrig3chain32Type) GetCsel2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain32FieldCsel2Mask) >> RegisterTrig3chain32FieldCsel2Shift)
}

// SetCsel2 CHAIN2 CSEL
func (r *RegisterTrig3chain32Type) SetCsel2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain32FieldCsel2Mask)|(uint32(value)<<RegisterTrig3chain32FieldCsel2Shift))
}

const (
	RegisterTrig3chain32FieldHwts2Shift = 4
	RegisterTrig3chain32FieldHwts2Mask  = 0xff0
)

// GetHwts2 CHAIN2 HWTS
func (r *RegisterTrig3chain32Type) GetHwts2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain32FieldHwts2Mask) >> RegisterTrig3chain32FieldHwts2Shift)
}

// SetHwts2 CHAIN2 HWTS
func (r *RegisterTrig3chain32Type) SetHwts2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain32FieldHwts2Mask)|(uint32(value)<<RegisterTrig3chain32FieldHwts2Shift))
}

const (
	RegisterTrig3chain32FieldB2b2Shift = 12
	RegisterTrig3chain32FieldB2b2Mask  = 0x1000
)

// GetB2b2 CHAIN2 B2B
func (r *RegisterTrig3chain32Type) GetB2b2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain32FieldB2b2Mask) != 0
}

// SetB2b2 CHAIN2 B2B
func (r *RegisterTrig3chain32Type) SetB2b2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig3chain32FieldB2b2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain32FieldB2b2Mask)
	}
}

const (
	RegisterTrig3chain32FieldIe2Shift = 13
	RegisterTrig3chain32FieldIe2Mask  = 0x6000
)

// GetIe2 CHAIN2 IE
func (r *RegisterTrig3chain32Type) GetIe2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain32FieldIe2Mask) >> RegisterTrig3chain32FieldIe2Shift)
}

// SetIe2 CHAIN2 IE
func (r *RegisterTrig3chain32Type) SetIe2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain32FieldIe2Mask)|(uint32(value)<<RegisterTrig3chain32FieldIe2Shift))
}

const (
	RegisterTrig3chain32FieldCsel3Shift = 16
	RegisterTrig3chain32FieldCsel3Mask  = 0xf0000
)

// GetCsel3 CHAIN3 CSEL
func (r *RegisterTrig3chain32Type) GetCsel3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain32FieldCsel3Mask) >> RegisterTrig3chain32FieldCsel3Shift)
}

// SetCsel3 CHAIN3 CSEL
func (r *RegisterTrig3chain32Type) SetCsel3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain32FieldCsel3Mask)|(uint32(value)<<RegisterTrig3chain32FieldCsel3Shift))
}

const (
	RegisterTrig3chain32FieldHwts3Shift = 20
	RegisterTrig3chain32FieldHwts3Mask  = 0xff00000
)

// GetHwts3 CHAIN3 HWTS
func (r *RegisterTrig3chain32Type) GetHwts3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain32FieldHwts3Mask) >> RegisterTrig3chain32FieldHwts3Shift)
}

// SetHwts3 CHAIN3 HWTS
func (r *RegisterTrig3chain32Type) SetHwts3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain32FieldHwts3Mask)|(uint32(value)<<RegisterTrig3chain32FieldHwts3Shift))
}

const (
	RegisterTrig3chain32FieldB2b3Shift = 28
	RegisterTrig3chain32FieldB2b3Mask  = 0x10000000
)

// GetB2b3 CHAIN3 B2B
func (r *RegisterTrig3chain32Type) GetB2b3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain32FieldB2b3Mask) != 0
}

// SetB2b3 CHAIN3 B2B
func (r *RegisterTrig3chain32Type) SetB2b3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig3chain32FieldB2b3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain32FieldB2b3Mask)
	}
}

const (
	RegisterTrig3chain32FieldIe3Shift = 29
	RegisterTrig3chain32FieldIe3Mask  = 0x60000000
)

// GetIe3 CHAIN3 IE
func (r *RegisterTrig3chain32Type) GetIe3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain32FieldIe3Mask) >> RegisterTrig3chain32FieldIe3Shift)
}

// SetIe3 CHAIN3 IE
func (r *RegisterTrig3chain32Type) SetIe3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain32FieldIe3Mask)|(uint32(value)<<RegisterTrig3chain32FieldIe3Shift))
}

// RegisterTrig3chain54Type ETC_TRIG Chain 4/5 Register
type RegisterTrig3chain54Type uint32

func (r *RegisterTrig3chain54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig3chain54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig3chain54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig3chain54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig3chain54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig3chain54FieldCsel4Shift = 0
	RegisterTrig3chain54FieldCsel4Mask  = 0xf
)

// GetCsel4 CHAIN4 CSEL
func (r *RegisterTrig3chain54Type) GetCsel4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain54FieldCsel4Mask) >> RegisterTrig3chain54FieldCsel4Shift)
}

// SetCsel4 CHAIN4 CSEL
func (r *RegisterTrig3chain54Type) SetCsel4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain54FieldCsel4Mask)|(uint32(value)<<RegisterTrig3chain54FieldCsel4Shift))
}

const (
	RegisterTrig3chain54FieldHwts4Shift = 4
	RegisterTrig3chain54FieldHwts4Mask  = 0xff0
)

// GetHwts4 CHAIN4 HWTS
func (r *RegisterTrig3chain54Type) GetHwts4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain54FieldHwts4Mask) >> RegisterTrig3chain54FieldHwts4Shift)
}

// SetHwts4 CHAIN4 HWTS
func (r *RegisterTrig3chain54Type) SetHwts4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain54FieldHwts4Mask)|(uint32(value)<<RegisterTrig3chain54FieldHwts4Shift))
}

const (
	RegisterTrig3chain54FieldB2b4Shift = 12
	RegisterTrig3chain54FieldB2b4Mask  = 0x1000
)

// GetB2b4 CHAIN4 B2B
func (r *RegisterTrig3chain54Type) GetB2b4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain54FieldB2b4Mask) != 0
}

// SetB2b4 CHAIN4 B2B
func (r *RegisterTrig3chain54Type) SetB2b4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig3chain54FieldB2b4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain54FieldB2b4Mask)
	}
}

const (
	RegisterTrig3chain54FieldIe4Shift = 13
	RegisterTrig3chain54FieldIe4Mask  = 0x6000
)

// GetIe4 CHAIN4 IE
func (r *RegisterTrig3chain54Type) GetIe4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain54FieldIe4Mask) >> RegisterTrig3chain54FieldIe4Shift)
}

// SetIe4 CHAIN4 IE
func (r *RegisterTrig3chain54Type) SetIe4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain54FieldIe4Mask)|(uint32(value)<<RegisterTrig3chain54FieldIe4Shift))
}

const (
	RegisterTrig3chain54FieldCsel5Shift = 16
	RegisterTrig3chain54FieldCsel5Mask  = 0xf0000
)

// GetCsel5 CHAIN5 CSEL
func (r *RegisterTrig3chain54Type) GetCsel5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain54FieldCsel5Mask) >> RegisterTrig3chain54FieldCsel5Shift)
}

// SetCsel5 CHAIN5 CSEL
func (r *RegisterTrig3chain54Type) SetCsel5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain54FieldCsel5Mask)|(uint32(value)<<RegisterTrig3chain54FieldCsel5Shift))
}

const (
	RegisterTrig3chain54FieldHwts5Shift = 20
	RegisterTrig3chain54FieldHwts5Mask  = 0xff00000
)

// GetHwts5 CHAIN5 HWTS
func (r *RegisterTrig3chain54Type) GetHwts5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain54FieldHwts5Mask) >> RegisterTrig3chain54FieldHwts5Shift)
}

// SetHwts5 CHAIN5 HWTS
func (r *RegisterTrig3chain54Type) SetHwts5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain54FieldHwts5Mask)|(uint32(value)<<RegisterTrig3chain54FieldHwts5Shift))
}

const (
	RegisterTrig3chain54FieldB2b5Shift = 28
	RegisterTrig3chain54FieldB2b5Mask  = 0x10000000
)

// GetB2b5 CHAIN5 B2B
func (r *RegisterTrig3chain54Type) GetB2b5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain54FieldB2b5Mask) != 0
}

// SetB2b5 CHAIN5 B2B
func (r *RegisterTrig3chain54Type) SetB2b5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig3chain54FieldB2b5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain54FieldB2b5Mask)
	}
}

const (
	RegisterTrig3chain54FieldIe5Shift = 29
	RegisterTrig3chain54FieldIe5Mask  = 0x60000000
)

// GetIe5 CHAIN5 IE
func (r *RegisterTrig3chain54Type) GetIe5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain54FieldIe5Mask) >> RegisterTrig3chain54FieldIe5Shift)
}

// SetIe5 CHAIN5 IE
func (r *RegisterTrig3chain54Type) SetIe5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain54FieldIe5Mask)|(uint32(value)<<RegisterTrig3chain54FieldIe5Shift))
}

// RegisterTrig3chain76Type ETC_TRIG Chain 6/7 Register
type RegisterTrig3chain76Type uint32

func (r *RegisterTrig3chain76Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig3chain76Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig3chain76Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig3chain76Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig3chain76Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig3chain76FieldCsel6Shift = 0
	RegisterTrig3chain76FieldCsel6Mask  = 0xf
)

// GetCsel6 CHAIN6 CSEL
func (r *RegisterTrig3chain76Type) GetCsel6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain76FieldCsel6Mask) >> RegisterTrig3chain76FieldCsel6Shift)
}

// SetCsel6 CHAIN6 CSEL
func (r *RegisterTrig3chain76Type) SetCsel6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain76FieldCsel6Mask)|(uint32(value)<<RegisterTrig3chain76FieldCsel6Shift))
}

const (
	RegisterTrig3chain76FieldHwts6Shift = 4
	RegisterTrig3chain76FieldHwts6Mask  = 0xff0
)

// GetHwts6 CHAIN6 HWTS
func (r *RegisterTrig3chain76Type) GetHwts6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain76FieldHwts6Mask) >> RegisterTrig3chain76FieldHwts6Shift)
}

// SetHwts6 CHAIN6 HWTS
func (r *RegisterTrig3chain76Type) SetHwts6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain76FieldHwts6Mask)|(uint32(value)<<RegisterTrig3chain76FieldHwts6Shift))
}

const (
	RegisterTrig3chain76FieldB2b6Shift = 12
	RegisterTrig3chain76FieldB2b6Mask  = 0x1000
)

// GetB2b6 CHAIN6 B2B
func (r *RegisterTrig3chain76Type) GetB2b6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain76FieldB2b6Mask) != 0
}

// SetB2b6 CHAIN6 B2B
func (r *RegisterTrig3chain76Type) SetB2b6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig3chain76FieldB2b6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain76FieldB2b6Mask)
	}
}

const (
	RegisterTrig3chain76FieldIe6Shift = 13
	RegisterTrig3chain76FieldIe6Mask  = 0x6000
)

// GetIe6 CHAIN6 IE
func (r *RegisterTrig3chain76Type) GetIe6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain76FieldIe6Mask) >> RegisterTrig3chain76FieldIe6Shift)
}

// SetIe6 CHAIN6 IE
func (r *RegisterTrig3chain76Type) SetIe6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain76FieldIe6Mask)|(uint32(value)<<RegisterTrig3chain76FieldIe6Shift))
}

const (
	RegisterTrig3chain76FieldCsel7Shift = 16
	RegisterTrig3chain76FieldCsel7Mask  = 0xf0000
)

// GetCsel7 CHAIN7 CSEL
func (r *RegisterTrig3chain76Type) GetCsel7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain76FieldCsel7Mask) >> RegisterTrig3chain76FieldCsel7Shift)
}

// SetCsel7 CHAIN7 CSEL
func (r *RegisterTrig3chain76Type) SetCsel7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain76FieldCsel7Mask)|(uint32(value)<<RegisterTrig3chain76FieldCsel7Shift))
}

const (
	RegisterTrig3chain76FieldHwts7Shift = 20
	RegisterTrig3chain76FieldHwts7Mask  = 0xff00000
)

// GetHwts7 CHAIN7 HWTS
func (r *RegisterTrig3chain76Type) GetHwts7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain76FieldHwts7Mask) >> RegisterTrig3chain76FieldHwts7Shift)
}

// SetHwts7 CHAIN7 HWTS
func (r *RegisterTrig3chain76Type) SetHwts7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain76FieldHwts7Mask)|(uint32(value)<<RegisterTrig3chain76FieldHwts7Shift))
}

const (
	RegisterTrig3chain76FieldB2b7Shift = 28
	RegisterTrig3chain76FieldB2b7Mask  = 0x10000000
)

// GetB2b7 CHAIN7 B2B
func (r *RegisterTrig3chain76Type) GetB2b7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain76FieldB2b7Mask) != 0
}

// SetB2b7 CHAIN7 B2B
func (r *RegisterTrig3chain76Type) SetB2b7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig3chain76FieldB2b7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain76FieldB2b7Mask)
	}
}

const (
	RegisterTrig3chain76FieldIe7Shift = 29
	RegisterTrig3chain76FieldIe7Mask  = 0x60000000
)

// GetIe7 CHAIN7 IE
func (r *RegisterTrig3chain76Type) GetIe7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3chain76FieldIe7Mask) >> RegisterTrig3chain76FieldIe7Shift)
}

// SetIe7 CHAIN7 IE
func (r *RegisterTrig3chain76Type) SetIe7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig3chain76FieldIe7Mask)|(uint32(value)<<RegisterTrig3chain76FieldIe7Shift))
}

// RegisterTrig3result10Type ETC_TRIG Result Data 1/0 Register
type RegisterTrig3result10Type uint32

func (r *RegisterTrig3result10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig3result10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig3result10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig3result10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig3result10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig3result10FieldData0Shift = 0
	RegisterTrig3result10FieldData0Mask  = 0xfff
)

// GetData0 Result DATA0
func (r *RegisterTrig3result10Type) GetData0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3result10FieldData0Mask) >> RegisterTrig3result10FieldData0Shift)
}

const (
	RegisterTrig3result10FieldData1Shift = 16
	RegisterTrig3result10FieldData1Mask  = 0xfff0000
)

// GetData1 Result DATA1
func (r *RegisterTrig3result10Type) GetData1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3result10FieldData1Mask) >> RegisterTrig3result10FieldData1Shift)
}

// RegisterTrig3result32Type ETC_TRIG Result Data 3/2 Register
type RegisterTrig3result32Type uint32

func (r *RegisterTrig3result32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig3result32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig3result32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig3result32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig3result32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig3result32FieldData2Shift = 0
	RegisterTrig3result32FieldData2Mask  = 0xfff
)

// GetData2 Result DATA2
func (r *RegisterTrig3result32Type) GetData2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3result32FieldData2Mask) >> RegisterTrig3result32FieldData2Shift)
}

const (
	RegisterTrig3result32FieldData3Shift = 16
	RegisterTrig3result32FieldData3Mask  = 0xfff0000
)

// GetData3 Result DATA3
func (r *RegisterTrig3result32Type) GetData3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3result32FieldData3Mask) >> RegisterTrig3result32FieldData3Shift)
}

// RegisterTrig3result54Type ETC_TRIG Result Data 5/4 Register
type RegisterTrig3result54Type uint32

func (r *RegisterTrig3result54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig3result54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig3result54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig3result54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig3result54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig3result54FieldData4Shift = 0
	RegisterTrig3result54FieldData4Mask  = 0xfff
)

// GetData4 Result DATA4
func (r *RegisterTrig3result54Type) GetData4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3result54FieldData4Mask) >> RegisterTrig3result54FieldData4Shift)
}

const (
	RegisterTrig3result54FieldData5Shift = 16
	RegisterTrig3result54FieldData5Mask  = 0xfff0000
)

// GetData5 Result DATA5
func (r *RegisterTrig3result54Type) GetData5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3result54FieldData5Mask) >> RegisterTrig3result54FieldData5Shift)
}

// RegisterTrig3result76Type ETC_TRIG Result Data 7/6 Register
type RegisterTrig3result76Type uint32

func (r *RegisterTrig3result76Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig3result76Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig3result76Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig3result76Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig3result76Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig3result76FieldData6Shift = 0
	RegisterTrig3result76FieldData6Mask  = 0xfff
)

// GetData6 Result DATA6
func (r *RegisterTrig3result76Type) GetData6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3result76FieldData6Mask) >> RegisterTrig3result76FieldData6Shift)
}

const (
	RegisterTrig3result76FieldData7Shift = 16
	RegisterTrig3result76FieldData7Mask  = 0xfff0000
)

// GetData7 Result DATA7
func (r *RegisterTrig3result76Type) GetData7() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig3result76FieldData7Mask) >> RegisterTrig3result76FieldData7Shift)
}

// RegisterTrig4ctrlType ETC_TRIG4 Control Register
type RegisterTrig4ctrlType uint32

func (r *RegisterTrig4ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig4ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig4ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig4ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig4ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig4ctrlFieldSwtrigShift = 0
	RegisterTrig4ctrlFieldSwtrigMask  = 0x1
)

// GetSwtrig Software write 1 as the TRIGGER. This register is self-clearing.
func (r *RegisterTrig4ctrlType) GetSwtrig() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig4ctrlFieldSwtrigMask) != 0
}

// SetSwtrig Software write 1 as the TRIGGER. This register is self-clearing.
func (r *RegisterTrig4ctrlType) SetSwtrig(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig4ctrlFieldSwtrigMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig4ctrlFieldSwtrigMask)
	}
}

const (
	RegisterTrig4ctrlFieldTrigmodeShift = 4
	RegisterTrig4ctrlFieldTrigmodeMask  = 0x10
)

// GetTrigmode TRIG mode register. 1'b0: hardware trigger. 1'b1: software trigger.
func (r *RegisterTrig4ctrlType) GetTrigmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig4ctrlFieldTrigmodeMask) != 0
}

// SetTrigmode TRIG mode register. 1'b0: hardware trigger. 1'b1: software trigger.
func (r *RegisterTrig4ctrlType) SetTrigmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig4ctrlFieldTrigmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig4ctrlFieldTrigmodeMask)
	}
}

const (
	RegisterTrig4ctrlFieldTrigchainShift = 8
	RegisterTrig4ctrlFieldTrigchainMask  = 0x700
)

// GetTrigchain TRIG chain length to the ADC. 0: Trig length is 1; ... 7: Trig length is 8;
func (r *RegisterTrig4ctrlType) GetTrigchain() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4ctrlFieldTrigchainMask) >> RegisterTrig4ctrlFieldTrigchainShift)
}

// SetTrigchain TRIG chain length to the ADC. 0: Trig length is 1; ... 7: Trig length is 8;
func (r *RegisterTrig4ctrlType) SetTrigchain(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4ctrlFieldTrigchainMask)|(uint32(value)<<RegisterTrig4ctrlFieldTrigchainShift))
}

const (
	RegisterTrig4ctrlFieldTrigpriorityShift = 12
	RegisterTrig4ctrlFieldTrigpriorityMask  = 0x7000
)

// GetTrigpriority External trigger priority, 7 is highest, 0 is lowest .
func (r *RegisterTrig4ctrlType) GetTrigpriority() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4ctrlFieldTrigpriorityMask) >> RegisterTrig4ctrlFieldTrigpriorityShift)
}

// SetTrigpriority External trigger priority, 7 is highest, 0 is lowest .
func (r *RegisterTrig4ctrlType) SetTrigpriority(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4ctrlFieldTrigpriorityMask)|(uint32(value)<<RegisterTrig4ctrlFieldTrigpriorityShift))
}

const (
	RegisterTrig4ctrlFieldSyncmodeShift = 16
	RegisterTrig4ctrlFieldSyncmodeMask  = 0x10000
)

// GetSyncmode TRIG mode control . 1'b0: Disable sync mode; 1'b1: Enable sync mode
func (r *RegisterTrig4ctrlType) GetSyncmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig4ctrlFieldSyncmodeMask) != 0
}

// SetSyncmode TRIG mode control . 1'b0: Disable sync mode; 1'b1: Enable sync mode
func (r *RegisterTrig4ctrlType) SetSyncmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig4ctrlFieldSyncmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig4ctrlFieldSyncmodeMask)
	}
}

// RegisterTrig4counterType ETC_TRIG4 Counter Register
type RegisterTrig4counterType uint32

func (r *RegisterTrig4counterType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig4counterType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig4counterType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig4counterType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig4counterType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig4counterFieldInitdelayShift = 0
	RegisterTrig4counterFieldInitdelayMask  = 0xffff
)

// GetInitdelay TRIGGER initial delay counter
func (r *RegisterTrig4counterType) GetInitdelay() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4counterFieldInitdelayMask) >> RegisterTrig4counterFieldInitdelayShift)
}

// SetInitdelay TRIGGER initial delay counter
func (r *RegisterTrig4counterType) SetInitdelay(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4counterFieldInitdelayMask)|(uint32(value)<<RegisterTrig4counterFieldInitdelayShift))
}

const (
	RegisterTrig4counterFieldSampleintervalShift = 16
	RegisterTrig4counterFieldSampleintervalMask  = 0xffff0000
)

// GetSampleinterval TRIGGER sampling interval counter
func (r *RegisterTrig4counterType) GetSampleinterval() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4counterFieldSampleintervalMask) >> RegisterTrig4counterFieldSampleintervalShift)
}

// SetSampleinterval TRIGGER sampling interval counter
func (r *RegisterTrig4counterType) SetSampleinterval(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4counterFieldSampleintervalMask)|(uint32(value)<<RegisterTrig4counterFieldSampleintervalShift))
}

// RegisterTrig4chain10Type ETC_TRIG Chain 0/1 Register
type RegisterTrig4chain10Type uint32

func (r *RegisterTrig4chain10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig4chain10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig4chain10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig4chain10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig4chain10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig4chain10FieldCsel0Shift = 0
	RegisterTrig4chain10FieldCsel0Mask  = 0xf
)

// GetCsel0 CHAIN0 CSEL ADC channel selection
func (r *RegisterTrig4chain10Type) GetCsel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain10FieldCsel0Mask) >> RegisterTrig4chain10FieldCsel0Shift)
}

// SetCsel0 CHAIN0 CSEL ADC channel selection
func (r *RegisterTrig4chain10Type) SetCsel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain10FieldCsel0Mask)|(uint32(value)<<RegisterTrig4chain10FieldCsel0Shift))
}

const (
	RegisterTrig4chain10FieldHwts0Shift = 4
	RegisterTrig4chain10FieldHwts0Mask  = 0xff0
)

// GetHwts0 CHAIN0 HWTS ADC hardware trigger selection
func (r *RegisterTrig4chain10Type) GetHwts0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain10FieldHwts0Mask) >> RegisterTrig4chain10FieldHwts0Shift)
}

// SetHwts0 CHAIN0 HWTS ADC hardware trigger selection
func (r *RegisterTrig4chain10Type) SetHwts0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain10FieldHwts0Mask)|(uint32(value)<<RegisterTrig4chain10FieldHwts0Shift))
}

const (
	RegisterTrig4chain10FieldB2b0Shift = 12
	RegisterTrig4chain10FieldB2b0Mask  = 0x1000
)

// GetB2b0 CHAIN0 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig4chain10Type) GetB2b0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain10FieldB2b0Mask) != 0
}

// SetB2b0 CHAIN0 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig4chain10Type) SetB2b0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig4chain10FieldB2b0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain10FieldB2b0Mask)
	}
}

const (
	RegisterTrig4chain10FieldIe0Shift = 13
	RegisterTrig4chain10FieldIe0Mask  = 0x6000
)

// GetIe0 CHAIN0 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig4chain10Type) GetIe0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain10FieldIe0Mask) >> RegisterTrig4chain10FieldIe0Shift)
}

// SetIe0 CHAIN0 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig4chain10Type) SetIe0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain10FieldIe0Mask)|(uint32(value)<<RegisterTrig4chain10FieldIe0Shift))
}

const (
	RegisterTrig4chain10FieldCsel1Shift = 16
	RegisterTrig4chain10FieldCsel1Mask  = 0xf0000
)

// GetCsel1 CHAIN1 CSEL ADC channel selection
func (r *RegisterTrig4chain10Type) GetCsel1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain10FieldCsel1Mask) >> RegisterTrig4chain10FieldCsel1Shift)
}

// SetCsel1 CHAIN1 CSEL ADC channel selection
func (r *RegisterTrig4chain10Type) SetCsel1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain10FieldCsel1Mask)|(uint32(value)<<RegisterTrig4chain10FieldCsel1Shift))
}

const (
	RegisterTrig4chain10FieldHwts1Shift = 20
	RegisterTrig4chain10FieldHwts1Mask  = 0xff00000
)

// GetHwts1 CHAIN1 HWTS ADC hardware trigger selection
func (r *RegisterTrig4chain10Type) GetHwts1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain10FieldHwts1Mask) >> RegisterTrig4chain10FieldHwts1Shift)
}

// SetHwts1 CHAIN1 HWTS ADC hardware trigger selection
func (r *RegisterTrig4chain10Type) SetHwts1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain10FieldHwts1Mask)|(uint32(value)<<RegisterTrig4chain10FieldHwts1Shift))
}

const (
	RegisterTrig4chain10FieldB2b1Shift = 28
	RegisterTrig4chain10FieldB2b1Mask  = 0x10000000
)

// GetB2b1 CHAIN1 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig4chain10Type) GetB2b1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain10FieldB2b1Mask) != 0
}

// SetB2b1 CHAIN1 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig4chain10Type) SetB2b1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig4chain10FieldB2b1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain10FieldB2b1Mask)
	}
}

const (
	RegisterTrig4chain10FieldIe1Shift = 29
	RegisterTrig4chain10FieldIe1Mask  = 0x60000000
)

// GetIe1 CHAIN1 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig4chain10Type) GetIe1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain10FieldIe1Mask) >> RegisterTrig4chain10FieldIe1Shift)
}

// SetIe1 CHAIN1 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig4chain10Type) SetIe1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain10FieldIe1Mask)|(uint32(value)<<RegisterTrig4chain10FieldIe1Shift))
}

// RegisterTrig4chain32Type ETC_TRIG Chain 2/3 Register
type RegisterTrig4chain32Type uint32

func (r *RegisterTrig4chain32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig4chain32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig4chain32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig4chain32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig4chain32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig4chain32FieldCsel2Shift = 0
	RegisterTrig4chain32FieldCsel2Mask  = 0xf
)

// GetCsel2 CHAIN2 CSEL
func (r *RegisterTrig4chain32Type) GetCsel2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain32FieldCsel2Mask) >> RegisterTrig4chain32FieldCsel2Shift)
}

// SetCsel2 CHAIN2 CSEL
func (r *RegisterTrig4chain32Type) SetCsel2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain32FieldCsel2Mask)|(uint32(value)<<RegisterTrig4chain32FieldCsel2Shift))
}

const (
	RegisterTrig4chain32FieldHwts2Shift = 4
	RegisterTrig4chain32FieldHwts2Mask  = 0xff0
)

// GetHwts2 CHAIN2 HWTS
func (r *RegisterTrig4chain32Type) GetHwts2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain32FieldHwts2Mask) >> RegisterTrig4chain32FieldHwts2Shift)
}

// SetHwts2 CHAIN2 HWTS
func (r *RegisterTrig4chain32Type) SetHwts2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain32FieldHwts2Mask)|(uint32(value)<<RegisterTrig4chain32FieldHwts2Shift))
}

const (
	RegisterTrig4chain32FieldB2b2Shift = 12
	RegisterTrig4chain32FieldB2b2Mask  = 0x1000
)

// GetB2b2 CHAIN2 B2B
func (r *RegisterTrig4chain32Type) GetB2b2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain32FieldB2b2Mask) != 0
}

// SetB2b2 CHAIN2 B2B
func (r *RegisterTrig4chain32Type) SetB2b2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig4chain32FieldB2b2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain32FieldB2b2Mask)
	}
}

const (
	RegisterTrig4chain32FieldIe2Shift = 13
	RegisterTrig4chain32FieldIe2Mask  = 0x6000
)

// GetIe2 CHAIN2 IE
func (r *RegisterTrig4chain32Type) GetIe2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain32FieldIe2Mask) >> RegisterTrig4chain32FieldIe2Shift)
}

// SetIe2 CHAIN2 IE
func (r *RegisterTrig4chain32Type) SetIe2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain32FieldIe2Mask)|(uint32(value)<<RegisterTrig4chain32FieldIe2Shift))
}

const (
	RegisterTrig4chain32FieldCsel3Shift = 16
	RegisterTrig4chain32FieldCsel3Mask  = 0xf0000
)

// GetCsel3 CHAIN3 CSEL
func (r *RegisterTrig4chain32Type) GetCsel3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain32FieldCsel3Mask) >> RegisterTrig4chain32FieldCsel3Shift)
}

// SetCsel3 CHAIN3 CSEL
func (r *RegisterTrig4chain32Type) SetCsel3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain32FieldCsel3Mask)|(uint32(value)<<RegisterTrig4chain32FieldCsel3Shift))
}

const (
	RegisterTrig4chain32FieldHwts3Shift = 20
	RegisterTrig4chain32FieldHwts3Mask  = 0xff00000
)

// GetHwts3 CHAIN3 HWTS
func (r *RegisterTrig4chain32Type) GetHwts3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain32FieldHwts3Mask) >> RegisterTrig4chain32FieldHwts3Shift)
}

// SetHwts3 CHAIN3 HWTS
func (r *RegisterTrig4chain32Type) SetHwts3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain32FieldHwts3Mask)|(uint32(value)<<RegisterTrig4chain32FieldHwts3Shift))
}

const (
	RegisterTrig4chain32FieldB2b3Shift = 28
	RegisterTrig4chain32FieldB2b3Mask  = 0x10000000
)

// GetB2b3 CHAIN3 B2B
func (r *RegisterTrig4chain32Type) GetB2b3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain32FieldB2b3Mask) != 0
}

// SetB2b3 CHAIN3 B2B
func (r *RegisterTrig4chain32Type) SetB2b3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig4chain32FieldB2b3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain32FieldB2b3Mask)
	}
}

const (
	RegisterTrig4chain32FieldIe3Shift = 29
	RegisterTrig4chain32FieldIe3Mask  = 0x60000000
)

// GetIe3 CHAIN3 IE
func (r *RegisterTrig4chain32Type) GetIe3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain32FieldIe3Mask) >> RegisterTrig4chain32FieldIe3Shift)
}

// SetIe3 CHAIN3 IE
func (r *RegisterTrig4chain32Type) SetIe3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain32FieldIe3Mask)|(uint32(value)<<RegisterTrig4chain32FieldIe3Shift))
}

// RegisterTrig4chain54Type ETC_TRIG Chain 4/5 Register
type RegisterTrig4chain54Type uint32

func (r *RegisterTrig4chain54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig4chain54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig4chain54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig4chain54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig4chain54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig4chain54FieldCsel4Shift = 0
	RegisterTrig4chain54FieldCsel4Mask  = 0xf
)

// GetCsel4 CHAIN4 CSEL
func (r *RegisterTrig4chain54Type) GetCsel4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain54FieldCsel4Mask) >> RegisterTrig4chain54FieldCsel4Shift)
}

// SetCsel4 CHAIN4 CSEL
func (r *RegisterTrig4chain54Type) SetCsel4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain54FieldCsel4Mask)|(uint32(value)<<RegisterTrig4chain54FieldCsel4Shift))
}

const (
	RegisterTrig4chain54FieldHwts4Shift = 4
	RegisterTrig4chain54FieldHwts4Mask  = 0xff0
)

// GetHwts4 CHAIN4 HWTS
func (r *RegisterTrig4chain54Type) GetHwts4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain54FieldHwts4Mask) >> RegisterTrig4chain54FieldHwts4Shift)
}

// SetHwts4 CHAIN4 HWTS
func (r *RegisterTrig4chain54Type) SetHwts4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain54FieldHwts4Mask)|(uint32(value)<<RegisterTrig4chain54FieldHwts4Shift))
}

const (
	RegisterTrig4chain54FieldB2b4Shift = 12
	RegisterTrig4chain54FieldB2b4Mask  = 0x1000
)

// GetB2b4 CHAIN4 B2B
func (r *RegisterTrig4chain54Type) GetB2b4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain54FieldB2b4Mask) != 0
}

// SetB2b4 CHAIN4 B2B
func (r *RegisterTrig4chain54Type) SetB2b4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig4chain54FieldB2b4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain54FieldB2b4Mask)
	}
}

const (
	RegisterTrig4chain54FieldIe4Shift = 13
	RegisterTrig4chain54FieldIe4Mask  = 0x6000
)

// GetIe4 CHAIN4 IE
func (r *RegisterTrig4chain54Type) GetIe4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain54FieldIe4Mask) >> RegisterTrig4chain54FieldIe4Shift)
}

// SetIe4 CHAIN4 IE
func (r *RegisterTrig4chain54Type) SetIe4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain54FieldIe4Mask)|(uint32(value)<<RegisterTrig4chain54FieldIe4Shift))
}

const (
	RegisterTrig4chain54FieldCsel5Shift = 16
	RegisterTrig4chain54FieldCsel5Mask  = 0xf0000
)

// GetCsel5 CHAIN5 CSEL
func (r *RegisterTrig4chain54Type) GetCsel5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain54FieldCsel5Mask) >> RegisterTrig4chain54FieldCsel5Shift)
}

// SetCsel5 CHAIN5 CSEL
func (r *RegisterTrig4chain54Type) SetCsel5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain54FieldCsel5Mask)|(uint32(value)<<RegisterTrig4chain54FieldCsel5Shift))
}

const (
	RegisterTrig4chain54FieldHwts5Shift = 20
	RegisterTrig4chain54FieldHwts5Mask  = 0xff00000
)

// GetHwts5 CHAIN5 HWTS
func (r *RegisterTrig4chain54Type) GetHwts5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain54FieldHwts5Mask) >> RegisterTrig4chain54FieldHwts5Shift)
}

// SetHwts5 CHAIN5 HWTS
func (r *RegisterTrig4chain54Type) SetHwts5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain54FieldHwts5Mask)|(uint32(value)<<RegisterTrig4chain54FieldHwts5Shift))
}

const (
	RegisterTrig4chain54FieldB2b5Shift = 28
	RegisterTrig4chain54FieldB2b5Mask  = 0x10000000
)

// GetB2b5 CHAIN5 B2B
func (r *RegisterTrig4chain54Type) GetB2b5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain54FieldB2b5Mask) != 0
}

// SetB2b5 CHAIN5 B2B
func (r *RegisterTrig4chain54Type) SetB2b5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig4chain54FieldB2b5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain54FieldB2b5Mask)
	}
}

const (
	RegisterTrig4chain54FieldIe5Shift = 29
	RegisterTrig4chain54FieldIe5Mask  = 0x60000000
)

// GetIe5 CHAIN5 IE
func (r *RegisterTrig4chain54Type) GetIe5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain54FieldIe5Mask) >> RegisterTrig4chain54FieldIe5Shift)
}

// SetIe5 CHAIN5 IE
func (r *RegisterTrig4chain54Type) SetIe5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain54FieldIe5Mask)|(uint32(value)<<RegisterTrig4chain54FieldIe5Shift))
}

// RegisterTrig4chain76Type ETC_TRIG Chain 6/7 Register
type RegisterTrig4chain76Type uint32

func (r *RegisterTrig4chain76Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig4chain76Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig4chain76Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig4chain76Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig4chain76Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig4chain76FieldCsel6Shift = 0
	RegisterTrig4chain76FieldCsel6Mask  = 0xf
)

// GetCsel6 CHAIN6 CSEL
func (r *RegisterTrig4chain76Type) GetCsel6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain76FieldCsel6Mask) >> RegisterTrig4chain76FieldCsel6Shift)
}

// SetCsel6 CHAIN6 CSEL
func (r *RegisterTrig4chain76Type) SetCsel6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain76FieldCsel6Mask)|(uint32(value)<<RegisterTrig4chain76FieldCsel6Shift))
}

const (
	RegisterTrig4chain76FieldHwts6Shift = 4
	RegisterTrig4chain76FieldHwts6Mask  = 0xff0
)

// GetHwts6 CHAIN6 HWTS
func (r *RegisterTrig4chain76Type) GetHwts6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain76FieldHwts6Mask) >> RegisterTrig4chain76FieldHwts6Shift)
}

// SetHwts6 CHAIN6 HWTS
func (r *RegisterTrig4chain76Type) SetHwts6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain76FieldHwts6Mask)|(uint32(value)<<RegisterTrig4chain76FieldHwts6Shift))
}

const (
	RegisterTrig4chain76FieldB2b6Shift = 12
	RegisterTrig4chain76FieldB2b6Mask  = 0x1000
)

// GetB2b6 CHAIN6 B2B
func (r *RegisterTrig4chain76Type) GetB2b6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain76FieldB2b6Mask) != 0
}

// SetB2b6 CHAIN6 B2B
func (r *RegisterTrig4chain76Type) SetB2b6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig4chain76FieldB2b6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain76FieldB2b6Mask)
	}
}

const (
	RegisterTrig4chain76FieldIe6Shift = 13
	RegisterTrig4chain76FieldIe6Mask  = 0x6000
)

// GetIe6 CHAIN6 IE
func (r *RegisterTrig4chain76Type) GetIe6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain76FieldIe6Mask) >> RegisterTrig4chain76FieldIe6Shift)
}

// SetIe6 CHAIN6 IE
func (r *RegisterTrig4chain76Type) SetIe6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain76FieldIe6Mask)|(uint32(value)<<RegisterTrig4chain76FieldIe6Shift))
}

const (
	RegisterTrig4chain76FieldCsel7Shift = 16
	RegisterTrig4chain76FieldCsel7Mask  = 0xf0000
)

// GetCsel7 CHAIN7 CSEL
func (r *RegisterTrig4chain76Type) GetCsel7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain76FieldCsel7Mask) >> RegisterTrig4chain76FieldCsel7Shift)
}

// SetCsel7 CHAIN7 CSEL
func (r *RegisterTrig4chain76Type) SetCsel7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain76FieldCsel7Mask)|(uint32(value)<<RegisterTrig4chain76FieldCsel7Shift))
}

const (
	RegisterTrig4chain76FieldHwts7Shift = 20
	RegisterTrig4chain76FieldHwts7Mask  = 0xff00000
)

// GetHwts7 CHAIN7 HWTS
func (r *RegisterTrig4chain76Type) GetHwts7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain76FieldHwts7Mask) >> RegisterTrig4chain76FieldHwts7Shift)
}

// SetHwts7 CHAIN7 HWTS
func (r *RegisterTrig4chain76Type) SetHwts7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain76FieldHwts7Mask)|(uint32(value)<<RegisterTrig4chain76FieldHwts7Shift))
}

const (
	RegisterTrig4chain76FieldB2b7Shift = 28
	RegisterTrig4chain76FieldB2b7Mask  = 0x10000000
)

// GetB2b7 CHAIN7 B2B
func (r *RegisterTrig4chain76Type) GetB2b7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain76FieldB2b7Mask) != 0
}

// SetB2b7 CHAIN7 B2B
func (r *RegisterTrig4chain76Type) SetB2b7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig4chain76FieldB2b7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain76FieldB2b7Mask)
	}
}

const (
	RegisterTrig4chain76FieldIe7Shift = 29
	RegisterTrig4chain76FieldIe7Mask  = 0x60000000
)

// GetIe7 CHAIN7 IE
func (r *RegisterTrig4chain76Type) GetIe7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4chain76FieldIe7Mask) >> RegisterTrig4chain76FieldIe7Shift)
}

// SetIe7 CHAIN7 IE
func (r *RegisterTrig4chain76Type) SetIe7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig4chain76FieldIe7Mask)|(uint32(value)<<RegisterTrig4chain76FieldIe7Shift))
}

// RegisterTrig4result10Type ETC_TRIG Result Data 1/0 Register
type RegisterTrig4result10Type uint32

func (r *RegisterTrig4result10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig4result10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig4result10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig4result10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig4result10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig4result10FieldData0Shift = 0
	RegisterTrig4result10FieldData0Mask  = 0xfff
)

// GetData0 Result DATA0
func (r *RegisterTrig4result10Type) GetData0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4result10FieldData0Mask) >> RegisterTrig4result10FieldData0Shift)
}

const (
	RegisterTrig4result10FieldData1Shift = 16
	RegisterTrig4result10FieldData1Mask  = 0xfff0000
)

// GetData1 Result DATA1
func (r *RegisterTrig4result10Type) GetData1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4result10FieldData1Mask) >> RegisterTrig4result10FieldData1Shift)
}

// RegisterTrig4result32Type ETC_TRIG Result Data 3/2 Register
type RegisterTrig4result32Type uint32

func (r *RegisterTrig4result32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig4result32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig4result32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig4result32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig4result32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig4result32FieldData2Shift = 0
	RegisterTrig4result32FieldData2Mask  = 0xfff
)

// GetData2 Result DATA2
func (r *RegisterTrig4result32Type) GetData2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4result32FieldData2Mask) >> RegisterTrig4result32FieldData2Shift)
}

const (
	RegisterTrig4result32FieldData3Shift = 16
	RegisterTrig4result32FieldData3Mask  = 0xfff0000
)

// GetData3 Result DATA3
func (r *RegisterTrig4result32Type) GetData3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4result32FieldData3Mask) >> RegisterTrig4result32FieldData3Shift)
}

// RegisterTrig4result54Type ETC_TRIG Result Data 5/4 Register
type RegisterTrig4result54Type uint32

func (r *RegisterTrig4result54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig4result54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig4result54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig4result54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig4result54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig4result54FieldData4Shift = 0
	RegisterTrig4result54FieldData4Mask  = 0xfff
)

// GetData4 Result DATA4
func (r *RegisterTrig4result54Type) GetData4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4result54FieldData4Mask) >> RegisterTrig4result54FieldData4Shift)
}

const (
	RegisterTrig4result54FieldData5Shift = 16
	RegisterTrig4result54FieldData5Mask  = 0xfff0000
)

// GetData5 Result DATA5
func (r *RegisterTrig4result54Type) GetData5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4result54FieldData5Mask) >> RegisterTrig4result54FieldData5Shift)
}

// RegisterTrig4result76Type ETC_TRIG Result Data 7/6 Register
type RegisterTrig4result76Type uint32

func (r *RegisterTrig4result76Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig4result76Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig4result76Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig4result76Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig4result76Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig4result76FieldData6Shift = 0
	RegisterTrig4result76FieldData6Mask  = 0xfff
)

// GetData6 Result DATA6
func (r *RegisterTrig4result76Type) GetData6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4result76FieldData6Mask) >> RegisterTrig4result76FieldData6Shift)
}

const (
	RegisterTrig4result76FieldData7Shift = 16
	RegisterTrig4result76FieldData7Mask  = 0xfff0000
)

// GetData7 Result DATA7
func (r *RegisterTrig4result76Type) GetData7() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig4result76FieldData7Mask) >> RegisterTrig4result76FieldData7Shift)
}

// RegisterTrig5ctrlType ETC_TRIG5 Control Register
type RegisterTrig5ctrlType uint32

func (r *RegisterTrig5ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig5ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig5ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig5ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig5ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig5ctrlFieldSwtrigShift = 0
	RegisterTrig5ctrlFieldSwtrigMask  = 0x1
)

// GetSwtrig Software write 1 as the TRIGGER
func (r *RegisterTrig5ctrlType) GetSwtrig() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig5ctrlFieldSwtrigMask) != 0
}

// SetSwtrig Software write 1 as the TRIGGER
func (r *RegisterTrig5ctrlType) SetSwtrig(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig5ctrlFieldSwtrigMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig5ctrlFieldSwtrigMask)
	}
}

const (
	RegisterTrig5ctrlFieldTrigmodeShift = 4
	RegisterTrig5ctrlFieldTrigmodeMask  = 0x10
)

// GetTrigmode TRIG mode register. 1'b0: hardware trigger. 1'b1: software trigger.
func (r *RegisterTrig5ctrlType) GetTrigmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig5ctrlFieldTrigmodeMask) != 0
}

// SetTrigmode TRIG mode register. 1'b0: hardware trigger. 1'b1: software trigger.
func (r *RegisterTrig5ctrlType) SetTrigmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig5ctrlFieldTrigmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig5ctrlFieldTrigmodeMask)
	}
}

const (
	RegisterTrig5ctrlFieldTrigchainShift = 8
	RegisterTrig5ctrlFieldTrigchainMask  = 0x700
)

// GetTrigchain TRIG chain length to the ADC. 0: Trig length is 1; ... 7: Trig length is 8;
func (r *RegisterTrig5ctrlType) GetTrigchain() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5ctrlFieldTrigchainMask) >> RegisterTrig5ctrlFieldTrigchainShift)
}

// SetTrigchain TRIG chain length to the ADC. 0: Trig length is 1; ... 7: Trig length is 8;
func (r *RegisterTrig5ctrlType) SetTrigchain(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5ctrlFieldTrigchainMask)|(uint32(value)<<RegisterTrig5ctrlFieldTrigchainShift))
}

const (
	RegisterTrig5ctrlFieldTrigpriorityShift = 12
	RegisterTrig5ctrlFieldTrigpriorityMask  = 0x7000
)

// GetTrigpriority External trigger priority, 7 is highest, 0 is lowest .
func (r *RegisterTrig5ctrlType) GetTrigpriority() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5ctrlFieldTrigpriorityMask) >> RegisterTrig5ctrlFieldTrigpriorityShift)
}

// SetTrigpriority External trigger priority, 7 is highest, 0 is lowest .
func (r *RegisterTrig5ctrlType) SetTrigpriority(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5ctrlFieldTrigpriorityMask)|(uint32(value)<<RegisterTrig5ctrlFieldTrigpriorityShift))
}

const (
	RegisterTrig5ctrlFieldSyncmodeShift = 16
	RegisterTrig5ctrlFieldSyncmodeMask  = 0x10000
)

// GetSyncmode TRIG mode control . 1'b0: Disable sync mode; 1'b1: Enable sync mode
func (r *RegisterTrig5ctrlType) GetSyncmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig5ctrlFieldSyncmodeMask) != 0
}

// SetSyncmode TRIG mode control . 1'b0: Disable sync mode; 1'b1: Enable sync mode
func (r *RegisterTrig5ctrlType) SetSyncmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig5ctrlFieldSyncmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig5ctrlFieldSyncmodeMask)
	}
}

// RegisterTrig5counterType ETC_TRIG5 Counter Register
type RegisterTrig5counterType uint32

func (r *RegisterTrig5counterType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig5counterType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig5counterType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig5counterType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig5counterType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig5counterFieldInitdelayShift = 0
	RegisterTrig5counterFieldInitdelayMask  = 0xffff
)

// GetInitdelay TRIGGER initial delay counter
func (r *RegisterTrig5counterType) GetInitdelay() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5counterFieldInitdelayMask) >> RegisterTrig5counterFieldInitdelayShift)
}

// SetInitdelay TRIGGER initial delay counter
func (r *RegisterTrig5counterType) SetInitdelay(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5counterFieldInitdelayMask)|(uint32(value)<<RegisterTrig5counterFieldInitdelayShift))
}

const (
	RegisterTrig5counterFieldSampleintervalShift = 16
	RegisterTrig5counterFieldSampleintervalMask  = 0xffff0000
)

// GetSampleinterval TRIGGER sampling interval counter
func (r *RegisterTrig5counterType) GetSampleinterval() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5counterFieldSampleintervalMask) >> RegisterTrig5counterFieldSampleintervalShift)
}

// SetSampleinterval TRIGGER sampling interval counter
func (r *RegisterTrig5counterType) SetSampleinterval(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5counterFieldSampleintervalMask)|(uint32(value)<<RegisterTrig5counterFieldSampleintervalShift))
}

// RegisterTrig5chain10Type ETC_TRIG Chain 0/1 Register
type RegisterTrig5chain10Type uint32

func (r *RegisterTrig5chain10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig5chain10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig5chain10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig5chain10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig5chain10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig5chain10FieldCsel0Shift = 0
	RegisterTrig5chain10FieldCsel0Mask  = 0xf
)

// GetCsel0 CHAIN0 CSEL ADC channel selection
func (r *RegisterTrig5chain10Type) GetCsel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain10FieldCsel0Mask) >> RegisterTrig5chain10FieldCsel0Shift)
}

// SetCsel0 CHAIN0 CSEL ADC channel selection
func (r *RegisterTrig5chain10Type) SetCsel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain10FieldCsel0Mask)|(uint32(value)<<RegisterTrig5chain10FieldCsel0Shift))
}

const (
	RegisterTrig5chain10FieldHwts0Shift = 4
	RegisterTrig5chain10FieldHwts0Mask  = 0xff0
)

// GetHwts0 CHAIN0 HWTS ADC hardware trigger selection
func (r *RegisterTrig5chain10Type) GetHwts0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain10FieldHwts0Mask) >> RegisterTrig5chain10FieldHwts0Shift)
}

// SetHwts0 CHAIN0 HWTS ADC hardware trigger selection
func (r *RegisterTrig5chain10Type) SetHwts0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain10FieldHwts0Mask)|(uint32(value)<<RegisterTrig5chain10FieldHwts0Shift))
}

const (
	RegisterTrig5chain10FieldB2b0Shift = 12
	RegisterTrig5chain10FieldB2b0Mask  = 0x1000
)

// GetB2b0 CHAIN0 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig5chain10Type) GetB2b0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain10FieldB2b0Mask) != 0
}

// SetB2b0 CHAIN0 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig5chain10Type) SetB2b0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig5chain10FieldB2b0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain10FieldB2b0Mask)
	}
}

const (
	RegisterTrig5chain10FieldIe0Shift = 13
	RegisterTrig5chain10FieldIe0Mask  = 0x6000
)

// GetIe0 CHAIN0 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig5chain10Type) GetIe0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain10FieldIe0Mask) >> RegisterTrig5chain10FieldIe0Shift)
}

// SetIe0 CHAIN0 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig5chain10Type) SetIe0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain10FieldIe0Mask)|(uint32(value)<<RegisterTrig5chain10FieldIe0Shift))
}

const (
	RegisterTrig5chain10FieldCsel1Shift = 16
	RegisterTrig5chain10FieldCsel1Mask  = 0xf0000
)

// GetCsel1 CHAIN1 CSEL ADC channel selection
func (r *RegisterTrig5chain10Type) GetCsel1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain10FieldCsel1Mask) >> RegisterTrig5chain10FieldCsel1Shift)
}

// SetCsel1 CHAIN1 CSEL ADC channel selection
func (r *RegisterTrig5chain10Type) SetCsel1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain10FieldCsel1Mask)|(uint32(value)<<RegisterTrig5chain10FieldCsel1Shift))
}

const (
	RegisterTrig5chain10FieldHwts1Shift = 20
	RegisterTrig5chain10FieldHwts1Mask  = 0xff00000
)

// GetHwts1 CHAIN1 HWTS ADC hardware trigger selection
func (r *RegisterTrig5chain10Type) GetHwts1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain10FieldHwts1Mask) >> RegisterTrig5chain10FieldHwts1Shift)
}

// SetHwts1 CHAIN1 HWTS ADC hardware trigger selection
func (r *RegisterTrig5chain10Type) SetHwts1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain10FieldHwts1Mask)|(uint32(value)<<RegisterTrig5chain10FieldHwts1Shift))
}

const (
	RegisterTrig5chain10FieldB2b1Shift = 28
	RegisterTrig5chain10FieldB2b1Mask  = 0x10000000
)

// GetB2b1 CHAIN1 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig5chain10Type) GetB2b1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain10FieldB2b1Mask) != 0
}

// SetB2b1 CHAIN1 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig5chain10Type) SetB2b1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig5chain10FieldB2b1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain10FieldB2b1Mask)
	}
}

const (
	RegisterTrig5chain10FieldIe1Shift = 29
	RegisterTrig5chain10FieldIe1Mask  = 0x60000000
)

// GetIe1 CHAIN1 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig5chain10Type) GetIe1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain10FieldIe1Mask) >> RegisterTrig5chain10FieldIe1Shift)
}

// SetIe1 CHAIN1 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig5chain10Type) SetIe1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain10FieldIe1Mask)|(uint32(value)<<RegisterTrig5chain10FieldIe1Shift))
}

// RegisterTrig5chain32Type ETC_TRIG Chain 2/3 Register
type RegisterTrig5chain32Type uint32

func (r *RegisterTrig5chain32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig5chain32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig5chain32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig5chain32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig5chain32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig5chain32FieldCsel2Shift = 0
	RegisterTrig5chain32FieldCsel2Mask  = 0xf
)

// GetCsel2 CHAIN2 CSEL
func (r *RegisterTrig5chain32Type) GetCsel2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain32FieldCsel2Mask) >> RegisterTrig5chain32FieldCsel2Shift)
}

// SetCsel2 CHAIN2 CSEL
func (r *RegisterTrig5chain32Type) SetCsel2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain32FieldCsel2Mask)|(uint32(value)<<RegisterTrig5chain32FieldCsel2Shift))
}

const (
	RegisterTrig5chain32FieldHwts2Shift = 4
	RegisterTrig5chain32FieldHwts2Mask  = 0xff0
)

// GetHwts2 CHAIN2 HWTS
func (r *RegisterTrig5chain32Type) GetHwts2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain32FieldHwts2Mask) >> RegisterTrig5chain32FieldHwts2Shift)
}

// SetHwts2 CHAIN2 HWTS
func (r *RegisterTrig5chain32Type) SetHwts2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain32FieldHwts2Mask)|(uint32(value)<<RegisterTrig5chain32FieldHwts2Shift))
}

const (
	RegisterTrig5chain32FieldB2b2Shift = 12
	RegisterTrig5chain32FieldB2b2Mask  = 0x1000
)

// GetB2b2 CHAIN2 B2B
func (r *RegisterTrig5chain32Type) GetB2b2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain32FieldB2b2Mask) != 0
}

// SetB2b2 CHAIN2 B2B
func (r *RegisterTrig5chain32Type) SetB2b2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig5chain32FieldB2b2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain32FieldB2b2Mask)
	}
}

const (
	RegisterTrig5chain32FieldIe2Shift = 13
	RegisterTrig5chain32FieldIe2Mask  = 0x6000
)

// GetIe2 CHAIN2 IE
func (r *RegisterTrig5chain32Type) GetIe2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain32FieldIe2Mask) >> RegisterTrig5chain32FieldIe2Shift)
}

// SetIe2 CHAIN2 IE
func (r *RegisterTrig5chain32Type) SetIe2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain32FieldIe2Mask)|(uint32(value)<<RegisterTrig5chain32FieldIe2Shift))
}

const (
	RegisterTrig5chain32FieldCsel3Shift = 16
	RegisterTrig5chain32FieldCsel3Mask  = 0xf0000
)

// GetCsel3 CHAIN3 CSEL
func (r *RegisterTrig5chain32Type) GetCsel3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain32FieldCsel3Mask) >> RegisterTrig5chain32FieldCsel3Shift)
}

// SetCsel3 CHAIN3 CSEL
func (r *RegisterTrig5chain32Type) SetCsel3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain32FieldCsel3Mask)|(uint32(value)<<RegisterTrig5chain32FieldCsel3Shift))
}

const (
	RegisterTrig5chain32FieldHwts3Shift = 20
	RegisterTrig5chain32FieldHwts3Mask  = 0xff00000
)

// GetHwts3 CHAIN3 HWTS
func (r *RegisterTrig5chain32Type) GetHwts3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain32FieldHwts3Mask) >> RegisterTrig5chain32FieldHwts3Shift)
}

// SetHwts3 CHAIN3 HWTS
func (r *RegisterTrig5chain32Type) SetHwts3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain32FieldHwts3Mask)|(uint32(value)<<RegisterTrig5chain32FieldHwts3Shift))
}

const (
	RegisterTrig5chain32FieldB2b3Shift = 28
	RegisterTrig5chain32FieldB2b3Mask  = 0x10000000
)

// GetB2b3 CHAIN3 B2B
func (r *RegisterTrig5chain32Type) GetB2b3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain32FieldB2b3Mask) != 0
}

// SetB2b3 CHAIN3 B2B
func (r *RegisterTrig5chain32Type) SetB2b3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig5chain32FieldB2b3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain32FieldB2b3Mask)
	}
}

const (
	RegisterTrig5chain32FieldIe3Shift = 29
	RegisterTrig5chain32FieldIe3Mask  = 0x60000000
)

// GetIe3 CHAIN3 IE
func (r *RegisterTrig5chain32Type) GetIe3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain32FieldIe3Mask) >> RegisterTrig5chain32FieldIe3Shift)
}

// SetIe3 CHAIN3 IE
func (r *RegisterTrig5chain32Type) SetIe3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain32FieldIe3Mask)|(uint32(value)<<RegisterTrig5chain32FieldIe3Shift))
}

// RegisterTrig5chain54Type ETC_TRIG Chain 4/5 Register
type RegisterTrig5chain54Type uint32

func (r *RegisterTrig5chain54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig5chain54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig5chain54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig5chain54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig5chain54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig5chain54FieldCsel4Shift = 0
	RegisterTrig5chain54FieldCsel4Mask  = 0xf
)

// GetCsel4 CHAIN4 CSEL
func (r *RegisterTrig5chain54Type) GetCsel4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain54FieldCsel4Mask) >> RegisterTrig5chain54FieldCsel4Shift)
}

// SetCsel4 CHAIN4 CSEL
func (r *RegisterTrig5chain54Type) SetCsel4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain54FieldCsel4Mask)|(uint32(value)<<RegisterTrig5chain54FieldCsel4Shift))
}

const (
	RegisterTrig5chain54FieldHwts4Shift = 4
	RegisterTrig5chain54FieldHwts4Mask  = 0xff0
)

// GetHwts4 CHAIN4 HWTS
func (r *RegisterTrig5chain54Type) GetHwts4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain54FieldHwts4Mask) >> RegisterTrig5chain54FieldHwts4Shift)
}

// SetHwts4 CHAIN4 HWTS
func (r *RegisterTrig5chain54Type) SetHwts4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain54FieldHwts4Mask)|(uint32(value)<<RegisterTrig5chain54FieldHwts4Shift))
}

const (
	RegisterTrig5chain54FieldB2b4Shift = 12
	RegisterTrig5chain54FieldB2b4Mask  = 0x1000
)

// GetB2b4 CHAIN4 B2B
func (r *RegisterTrig5chain54Type) GetB2b4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain54FieldB2b4Mask) != 0
}

// SetB2b4 CHAIN4 B2B
func (r *RegisterTrig5chain54Type) SetB2b4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig5chain54FieldB2b4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain54FieldB2b4Mask)
	}
}

const (
	RegisterTrig5chain54FieldIe4Shift = 13
	RegisterTrig5chain54FieldIe4Mask  = 0x6000
)

// GetIe4 CHAIN4 IE
func (r *RegisterTrig5chain54Type) GetIe4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain54FieldIe4Mask) >> RegisterTrig5chain54FieldIe4Shift)
}

// SetIe4 CHAIN4 IE
func (r *RegisterTrig5chain54Type) SetIe4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain54FieldIe4Mask)|(uint32(value)<<RegisterTrig5chain54FieldIe4Shift))
}

const (
	RegisterTrig5chain54FieldCsel5Shift = 16
	RegisterTrig5chain54FieldCsel5Mask  = 0xf0000
)

// GetCsel5 CHAIN5 CSEL
func (r *RegisterTrig5chain54Type) GetCsel5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain54FieldCsel5Mask) >> RegisterTrig5chain54FieldCsel5Shift)
}

// SetCsel5 CHAIN5 CSEL
func (r *RegisterTrig5chain54Type) SetCsel5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain54FieldCsel5Mask)|(uint32(value)<<RegisterTrig5chain54FieldCsel5Shift))
}

const (
	RegisterTrig5chain54FieldHwts5Shift = 20
	RegisterTrig5chain54FieldHwts5Mask  = 0xff00000
)

// GetHwts5 CHAIN5 HWTS
func (r *RegisterTrig5chain54Type) GetHwts5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain54FieldHwts5Mask) >> RegisterTrig5chain54FieldHwts5Shift)
}

// SetHwts5 CHAIN5 HWTS
func (r *RegisterTrig5chain54Type) SetHwts5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain54FieldHwts5Mask)|(uint32(value)<<RegisterTrig5chain54FieldHwts5Shift))
}

const (
	RegisterTrig5chain54FieldB2b5Shift = 28
	RegisterTrig5chain54FieldB2b5Mask  = 0x10000000
)

// GetB2b5 CHAIN5 B2B
func (r *RegisterTrig5chain54Type) GetB2b5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain54FieldB2b5Mask) != 0
}

// SetB2b5 CHAIN5 B2B
func (r *RegisterTrig5chain54Type) SetB2b5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig5chain54FieldB2b5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain54FieldB2b5Mask)
	}
}

const (
	RegisterTrig5chain54FieldIe5Shift = 29
	RegisterTrig5chain54FieldIe5Mask  = 0x60000000
)

// GetIe5 CHAIN5 IE
func (r *RegisterTrig5chain54Type) GetIe5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain54FieldIe5Mask) >> RegisterTrig5chain54FieldIe5Shift)
}

// SetIe5 CHAIN5 IE
func (r *RegisterTrig5chain54Type) SetIe5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain54FieldIe5Mask)|(uint32(value)<<RegisterTrig5chain54FieldIe5Shift))
}

// RegisterTrig5chain76Type ETC_TRIG Chain 6/7 Register
type RegisterTrig5chain76Type uint32

func (r *RegisterTrig5chain76Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig5chain76Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig5chain76Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig5chain76Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig5chain76Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig5chain76FieldCsel6Shift = 0
	RegisterTrig5chain76FieldCsel6Mask  = 0xf
)

// GetCsel6 CHAIN6 CSEL
func (r *RegisterTrig5chain76Type) GetCsel6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain76FieldCsel6Mask) >> RegisterTrig5chain76FieldCsel6Shift)
}

// SetCsel6 CHAIN6 CSEL
func (r *RegisterTrig5chain76Type) SetCsel6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain76FieldCsel6Mask)|(uint32(value)<<RegisterTrig5chain76FieldCsel6Shift))
}

const (
	RegisterTrig5chain76FieldHwts6Shift = 4
	RegisterTrig5chain76FieldHwts6Mask  = 0xff0
)

// GetHwts6 CHAIN6 HWTS
func (r *RegisterTrig5chain76Type) GetHwts6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain76FieldHwts6Mask) >> RegisterTrig5chain76FieldHwts6Shift)
}

// SetHwts6 CHAIN6 HWTS
func (r *RegisterTrig5chain76Type) SetHwts6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain76FieldHwts6Mask)|(uint32(value)<<RegisterTrig5chain76FieldHwts6Shift))
}

const (
	RegisterTrig5chain76FieldB2b6Shift = 12
	RegisterTrig5chain76FieldB2b6Mask  = 0x1000
)

// GetB2b6 CHAIN6 B2B
func (r *RegisterTrig5chain76Type) GetB2b6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain76FieldB2b6Mask) != 0
}

// SetB2b6 CHAIN6 B2B
func (r *RegisterTrig5chain76Type) SetB2b6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig5chain76FieldB2b6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain76FieldB2b6Mask)
	}
}

const (
	RegisterTrig5chain76FieldIe6Shift = 13
	RegisterTrig5chain76FieldIe6Mask  = 0x6000
)

// GetIe6 CHAIN6 IE
func (r *RegisterTrig5chain76Type) GetIe6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain76FieldIe6Mask) >> RegisterTrig5chain76FieldIe6Shift)
}

// SetIe6 CHAIN6 IE
func (r *RegisterTrig5chain76Type) SetIe6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain76FieldIe6Mask)|(uint32(value)<<RegisterTrig5chain76FieldIe6Shift))
}

const (
	RegisterTrig5chain76FieldCsel7Shift = 16
	RegisterTrig5chain76FieldCsel7Mask  = 0xf0000
)

// GetCsel7 CHAIN7 CSEL
func (r *RegisterTrig5chain76Type) GetCsel7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain76FieldCsel7Mask) >> RegisterTrig5chain76FieldCsel7Shift)
}

// SetCsel7 CHAIN7 CSEL
func (r *RegisterTrig5chain76Type) SetCsel7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain76FieldCsel7Mask)|(uint32(value)<<RegisterTrig5chain76FieldCsel7Shift))
}

const (
	RegisterTrig5chain76FieldHwts7Shift = 20
	RegisterTrig5chain76FieldHwts7Mask  = 0xff00000
)

// GetHwts7 CHAIN7 HWTS
func (r *RegisterTrig5chain76Type) GetHwts7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain76FieldHwts7Mask) >> RegisterTrig5chain76FieldHwts7Shift)
}

// SetHwts7 CHAIN7 HWTS
func (r *RegisterTrig5chain76Type) SetHwts7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain76FieldHwts7Mask)|(uint32(value)<<RegisterTrig5chain76FieldHwts7Shift))
}

const (
	RegisterTrig5chain76FieldB2b7Shift = 28
	RegisterTrig5chain76FieldB2b7Mask  = 0x10000000
)

// GetB2b7 CHAIN7 B2B
func (r *RegisterTrig5chain76Type) GetB2b7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain76FieldB2b7Mask) != 0
}

// SetB2b7 CHAIN7 B2B
func (r *RegisterTrig5chain76Type) SetB2b7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig5chain76FieldB2b7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain76FieldB2b7Mask)
	}
}

const (
	RegisterTrig5chain76FieldIe7Shift = 29
	RegisterTrig5chain76FieldIe7Mask  = 0x60000000
)

// GetIe7 CHAIN7 IE
func (r *RegisterTrig5chain76Type) GetIe7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5chain76FieldIe7Mask) >> RegisterTrig5chain76FieldIe7Shift)
}

// SetIe7 CHAIN7 IE
func (r *RegisterTrig5chain76Type) SetIe7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig5chain76FieldIe7Mask)|(uint32(value)<<RegisterTrig5chain76FieldIe7Shift))
}

// RegisterTrig5result10Type ETC_TRIG Result Data 1/0 Register
type RegisterTrig5result10Type uint32

func (r *RegisterTrig5result10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig5result10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig5result10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig5result10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig5result10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig5result10FieldData0Shift = 0
	RegisterTrig5result10FieldData0Mask  = 0xfff
)

// GetData0 Result DATA0
func (r *RegisterTrig5result10Type) GetData0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5result10FieldData0Mask) >> RegisterTrig5result10FieldData0Shift)
}

const (
	RegisterTrig5result10FieldData1Shift = 16
	RegisterTrig5result10FieldData1Mask  = 0xfff0000
)

// GetData1 Result DATA1
func (r *RegisterTrig5result10Type) GetData1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5result10FieldData1Mask) >> RegisterTrig5result10FieldData1Shift)
}

// RegisterTrig5result32Type ETC_TRIG Result Data 3/2 Register
type RegisterTrig5result32Type uint32

func (r *RegisterTrig5result32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig5result32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig5result32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig5result32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig5result32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig5result32FieldData2Shift = 0
	RegisterTrig5result32FieldData2Mask  = 0xfff
)

// GetData2 Result DATA2
func (r *RegisterTrig5result32Type) GetData2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5result32FieldData2Mask) >> RegisterTrig5result32FieldData2Shift)
}

const (
	RegisterTrig5result32FieldData3Shift = 16
	RegisterTrig5result32FieldData3Mask  = 0xfff0000
)

// GetData3 Result DATA3
func (r *RegisterTrig5result32Type) GetData3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5result32FieldData3Mask) >> RegisterTrig5result32FieldData3Shift)
}

// RegisterTrig5result54Type ETC_TRIG Result Data 5/4 Register
type RegisterTrig5result54Type uint32

func (r *RegisterTrig5result54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig5result54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig5result54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig5result54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig5result54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig5result54FieldData4Shift = 0
	RegisterTrig5result54FieldData4Mask  = 0xfff
)

// GetData4 Result DATA4
func (r *RegisterTrig5result54Type) GetData4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5result54FieldData4Mask) >> RegisterTrig5result54FieldData4Shift)
}

const (
	RegisterTrig5result54FieldData5Shift = 16
	RegisterTrig5result54FieldData5Mask  = 0xfff0000
)

// GetData5 Result DATA5
func (r *RegisterTrig5result54Type) GetData5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5result54FieldData5Mask) >> RegisterTrig5result54FieldData5Shift)
}

// RegisterTrig5result76Type ETC_TRIG Result Data 7/6 Register
type RegisterTrig5result76Type uint32

func (r *RegisterTrig5result76Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig5result76Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig5result76Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig5result76Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig5result76Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig5result76FieldData6Shift = 0
	RegisterTrig5result76FieldData6Mask  = 0xfff
)

// GetData6 Result DATA6
func (r *RegisterTrig5result76Type) GetData6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5result76FieldData6Mask) >> RegisterTrig5result76FieldData6Shift)
}

const (
	RegisterTrig5result76FieldData7Shift = 16
	RegisterTrig5result76FieldData7Mask  = 0xfff0000
)

// GetData7 Result DATA7
func (r *RegisterTrig5result76Type) GetData7() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig5result76FieldData7Mask) >> RegisterTrig5result76FieldData7Shift)
}

// RegisterTrig6ctrlType ETC_TRIG6 Control Register
type RegisterTrig6ctrlType uint32

func (r *RegisterTrig6ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig6ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig6ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig6ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig6ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig6ctrlFieldSwtrigShift = 0
	RegisterTrig6ctrlFieldSwtrigMask  = 0x1
)

// GetSwtrig Software write 1 as the TRIGGER. This register is self-clearing.
func (r *RegisterTrig6ctrlType) GetSwtrig() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig6ctrlFieldSwtrigMask) != 0
}

// SetSwtrig Software write 1 as the TRIGGER. This register is self-clearing.
func (r *RegisterTrig6ctrlType) SetSwtrig(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig6ctrlFieldSwtrigMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig6ctrlFieldSwtrigMask)
	}
}

const (
	RegisterTrig6ctrlFieldTrigmodeShift = 4
	RegisterTrig6ctrlFieldTrigmodeMask  = 0x10
)

// GetTrigmode TRIG mode register. 1'b0: hardware trigger. 1'b1: software trigger.
func (r *RegisterTrig6ctrlType) GetTrigmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig6ctrlFieldTrigmodeMask) != 0
}

// SetTrigmode TRIG mode register. 1'b0: hardware trigger. 1'b1: software trigger.
func (r *RegisterTrig6ctrlType) SetTrigmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig6ctrlFieldTrigmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig6ctrlFieldTrigmodeMask)
	}
}

const (
	RegisterTrig6ctrlFieldTrigchainShift = 8
	RegisterTrig6ctrlFieldTrigchainMask  = 0x700
)

// GetTrigchain TRIG chain length to the ADC. 0: Trig length is 1; ... 7: Trig length is 8;
func (r *RegisterTrig6ctrlType) GetTrigchain() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6ctrlFieldTrigchainMask) >> RegisterTrig6ctrlFieldTrigchainShift)
}

// SetTrigchain TRIG chain length to the ADC. 0: Trig length is 1; ... 7: Trig length is 8;
func (r *RegisterTrig6ctrlType) SetTrigchain(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6ctrlFieldTrigchainMask)|(uint32(value)<<RegisterTrig6ctrlFieldTrigchainShift))
}

const (
	RegisterTrig6ctrlFieldTrigpriorityShift = 12
	RegisterTrig6ctrlFieldTrigpriorityMask  = 0x7000
)

// GetTrigpriority External trigger priority, 7 is highest, 0 is lowest .
func (r *RegisterTrig6ctrlType) GetTrigpriority() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6ctrlFieldTrigpriorityMask) >> RegisterTrig6ctrlFieldTrigpriorityShift)
}

// SetTrigpriority External trigger priority, 7 is highest, 0 is lowest .
func (r *RegisterTrig6ctrlType) SetTrigpriority(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6ctrlFieldTrigpriorityMask)|(uint32(value)<<RegisterTrig6ctrlFieldTrigpriorityShift))
}

const (
	RegisterTrig6ctrlFieldSyncmodeShift = 16
	RegisterTrig6ctrlFieldSyncmodeMask  = 0x10000
)

// GetSyncmode TRIG mode control . 1'b0: Disable sync mode; 1'b1: Enable sync mode
func (r *RegisterTrig6ctrlType) GetSyncmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig6ctrlFieldSyncmodeMask) != 0
}

// SetSyncmode TRIG mode control . 1'b0: Disable sync mode; 1'b1: Enable sync mode
func (r *RegisterTrig6ctrlType) SetSyncmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig6ctrlFieldSyncmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig6ctrlFieldSyncmodeMask)
	}
}

// RegisterTrig6counterType ETC_TRIG6 Counter Register
type RegisterTrig6counterType uint32

func (r *RegisterTrig6counterType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig6counterType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig6counterType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig6counterType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig6counterType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig6counterFieldInitdelayShift = 0
	RegisterTrig6counterFieldInitdelayMask  = 0xffff
)

// GetInitdelay TRIGGER initial delay counter
func (r *RegisterTrig6counterType) GetInitdelay() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6counterFieldInitdelayMask) >> RegisterTrig6counterFieldInitdelayShift)
}

// SetInitdelay TRIGGER initial delay counter
func (r *RegisterTrig6counterType) SetInitdelay(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6counterFieldInitdelayMask)|(uint32(value)<<RegisterTrig6counterFieldInitdelayShift))
}

const (
	RegisterTrig6counterFieldSampleintervalShift = 16
	RegisterTrig6counterFieldSampleintervalMask  = 0xffff0000
)

// GetSampleinterval TRIGGER sampling interval counter
func (r *RegisterTrig6counterType) GetSampleinterval() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6counterFieldSampleintervalMask) >> RegisterTrig6counterFieldSampleintervalShift)
}

// SetSampleinterval TRIGGER sampling interval counter
func (r *RegisterTrig6counterType) SetSampleinterval(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6counterFieldSampleintervalMask)|(uint32(value)<<RegisterTrig6counterFieldSampleintervalShift))
}

// RegisterTrig6chain10Type ETC_TRIG Chain 0/1 Register
type RegisterTrig6chain10Type uint32

func (r *RegisterTrig6chain10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig6chain10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig6chain10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig6chain10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig6chain10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig6chain10FieldCsel0Shift = 0
	RegisterTrig6chain10FieldCsel0Mask  = 0xf
)

// GetCsel0 CHAIN0 CSEL ADC channel selection
func (r *RegisterTrig6chain10Type) GetCsel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain10FieldCsel0Mask) >> RegisterTrig6chain10FieldCsel0Shift)
}

// SetCsel0 CHAIN0 CSEL ADC channel selection
func (r *RegisterTrig6chain10Type) SetCsel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain10FieldCsel0Mask)|(uint32(value)<<RegisterTrig6chain10FieldCsel0Shift))
}

const (
	RegisterTrig6chain10FieldHwts0Shift = 4
	RegisterTrig6chain10FieldHwts0Mask  = 0xff0
)

// GetHwts0 CHAIN0 HWTS ADC hardware trigger selection
func (r *RegisterTrig6chain10Type) GetHwts0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain10FieldHwts0Mask) >> RegisterTrig6chain10FieldHwts0Shift)
}

// SetHwts0 CHAIN0 HWTS ADC hardware trigger selection
func (r *RegisterTrig6chain10Type) SetHwts0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain10FieldHwts0Mask)|(uint32(value)<<RegisterTrig6chain10FieldHwts0Shift))
}

const (
	RegisterTrig6chain10FieldB2b0Shift = 12
	RegisterTrig6chain10FieldB2b0Mask  = 0x1000
)

// GetB2b0 CHAIN0 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig6chain10Type) GetB2b0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain10FieldB2b0Mask) != 0
}

// SetB2b0 CHAIN0 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig6chain10Type) SetB2b0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig6chain10FieldB2b0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain10FieldB2b0Mask)
	}
}

const (
	RegisterTrig6chain10FieldIe0Shift = 13
	RegisterTrig6chain10FieldIe0Mask  = 0x6000
)

// GetIe0 CHAIN0 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig6chain10Type) GetIe0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain10FieldIe0Mask) >> RegisterTrig6chain10FieldIe0Shift)
}

// SetIe0 CHAIN0 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig6chain10Type) SetIe0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain10FieldIe0Mask)|(uint32(value)<<RegisterTrig6chain10FieldIe0Shift))
}

const (
	RegisterTrig6chain10FieldCsel1Shift = 16
	RegisterTrig6chain10FieldCsel1Mask  = 0xf0000
)

// GetCsel1 CHAIN1 CSEL ADC channel selection
func (r *RegisterTrig6chain10Type) GetCsel1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain10FieldCsel1Mask) >> RegisterTrig6chain10FieldCsel1Shift)
}

// SetCsel1 CHAIN1 CSEL ADC channel selection
func (r *RegisterTrig6chain10Type) SetCsel1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain10FieldCsel1Mask)|(uint32(value)<<RegisterTrig6chain10FieldCsel1Shift))
}

const (
	RegisterTrig6chain10FieldHwts1Shift = 20
	RegisterTrig6chain10FieldHwts1Mask  = 0xff00000
)

// GetHwts1 CHAIN1 HWTS ADC hardware trigger selection
func (r *RegisterTrig6chain10Type) GetHwts1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain10FieldHwts1Mask) >> RegisterTrig6chain10FieldHwts1Shift)
}

// SetHwts1 CHAIN1 HWTS ADC hardware trigger selection
func (r *RegisterTrig6chain10Type) SetHwts1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain10FieldHwts1Mask)|(uint32(value)<<RegisterTrig6chain10FieldHwts1Shift))
}

const (
	RegisterTrig6chain10FieldB2b1Shift = 28
	RegisterTrig6chain10FieldB2b1Mask  = 0x10000000
)

// GetB2b1 CHAIN1 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig6chain10Type) GetB2b1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain10FieldB2b1Mask) != 0
}

// SetB2b1 CHAIN1 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig6chain10Type) SetB2b1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig6chain10FieldB2b1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain10FieldB2b1Mask)
	}
}

const (
	RegisterTrig6chain10FieldIe1Shift = 29
	RegisterTrig6chain10FieldIe1Mask  = 0x60000000
)

// GetIe1 CHAIN1 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig6chain10Type) GetIe1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain10FieldIe1Mask) >> RegisterTrig6chain10FieldIe1Shift)
}

// SetIe1 CHAIN1 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig6chain10Type) SetIe1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain10FieldIe1Mask)|(uint32(value)<<RegisterTrig6chain10FieldIe1Shift))
}

// RegisterTrig6chain32Type ETC_TRIG Chain 2/3 Register
type RegisterTrig6chain32Type uint32

func (r *RegisterTrig6chain32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig6chain32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig6chain32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig6chain32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig6chain32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig6chain32FieldCsel2Shift = 0
	RegisterTrig6chain32FieldCsel2Mask  = 0xf
)

// GetCsel2 CHAIN2 CSEL
func (r *RegisterTrig6chain32Type) GetCsel2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain32FieldCsel2Mask) >> RegisterTrig6chain32FieldCsel2Shift)
}

// SetCsel2 CHAIN2 CSEL
func (r *RegisterTrig6chain32Type) SetCsel2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain32FieldCsel2Mask)|(uint32(value)<<RegisterTrig6chain32FieldCsel2Shift))
}

const (
	RegisterTrig6chain32FieldHwts2Shift = 4
	RegisterTrig6chain32FieldHwts2Mask  = 0xff0
)

// GetHwts2 CHAIN2 HWTS
func (r *RegisterTrig6chain32Type) GetHwts2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain32FieldHwts2Mask) >> RegisterTrig6chain32FieldHwts2Shift)
}

// SetHwts2 CHAIN2 HWTS
func (r *RegisterTrig6chain32Type) SetHwts2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain32FieldHwts2Mask)|(uint32(value)<<RegisterTrig6chain32FieldHwts2Shift))
}

const (
	RegisterTrig6chain32FieldB2b2Shift = 12
	RegisterTrig6chain32FieldB2b2Mask  = 0x1000
)

// GetB2b2 CHAIN2 B2B
func (r *RegisterTrig6chain32Type) GetB2b2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain32FieldB2b2Mask) != 0
}

// SetB2b2 CHAIN2 B2B
func (r *RegisterTrig6chain32Type) SetB2b2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig6chain32FieldB2b2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain32FieldB2b2Mask)
	}
}

const (
	RegisterTrig6chain32FieldIe2Shift = 13
	RegisterTrig6chain32FieldIe2Mask  = 0x6000
)

// GetIe2 CHAIN2 IE
func (r *RegisterTrig6chain32Type) GetIe2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain32FieldIe2Mask) >> RegisterTrig6chain32FieldIe2Shift)
}

// SetIe2 CHAIN2 IE
func (r *RegisterTrig6chain32Type) SetIe2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain32FieldIe2Mask)|(uint32(value)<<RegisterTrig6chain32FieldIe2Shift))
}

const (
	RegisterTrig6chain32FieldCsel3Shift = 16
	RegisterTrig6chain32FieldCsel3Mask  = 0xf0000
)

// GetCsel3 CHAIN3 CSEL
func (r *RegisterTrig6chain32Type) GetCsel3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain32FieldCsel3Mask) >> RegisterTrig6chain32FieldCsel3Shift)
}

// SetCsel3 CHAIN3 CSEL
func (r *RegisterTrig6chain32Type) SetCsel3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain32FieldCsel3Mask)|(uint32(value)<<RegisterTrig6chain32FieldCsel3Shift))
}

const (
	RegisterTrig6chain32FieldHwts3Shift = 20
	RegisterTrig6chain32FieldHwts3Mask  = 0xff00000
)

// GetHwts3 CHAIN3 HWTS
func (r *RegisterTrig6chain32Type) GetHwts3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain32FieldHwts3Mask) >> RegisterTrig6chain32FieldHwts3Shift)
}

// SetHwts3 CHAIN3 HWTS
func (r *RegisterTrig6chain32Type) SetHwts3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain32FieldHwts3Mask)|(uint32(value)<<RegisterTrig6chain32FieldHwts3Shift))
}

const (
	RegisterTrig6chain32FieldB2b3Shift = 28
	RegisterTrig6chain32FieldB2b3Mask  = 0x10000000
)

// GetB2b3 CHAIN3 B2B
func (r *RegisterTrig6chain32Type) GetB2b3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain32FieldB2b3Mask) != 0
}

// SetB2b3 CHAIN3 B2B
func (r *RegisterTrig6chain32Type) SetB2b3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig6chain32FieldB2b3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain32FieldB2b3Mask)
	}
}

const (
	RegisterTrig6chain32FieldIe3Shift = 29
	RegisterTrig6chain32FieldIe3Mask  = 0x60000000
)

// GetIe3 CHAIN3 IE
func (r *RegisterTrig6chain32Type) GetIe3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain32FieldIe3Mask) >> RegisterTrig6chain32FieldIe3Shift)
}

// SetIe3 CHAIN3 IE
func (r *RegisterTrig6chain32Type) SetIe3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain32FieldIe3Mask)|(uint32(value)<<RegisterTrig6chain32FieldIe3Shift))
}

// RegisterTrig6chain54Type ETC_TRIG Chain 4/5 Register
type RegisterTrig6chain54Type uint32

func (r *RegisterTrig6chain54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig6chain54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig6chain54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig6chain54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig6chain54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig6chain54FieldCsel4Shift = 0
	RegisterTrig6chain54FieldCsel4Mask  = 0xf
)

// GetCsel4 CHAIN4 CSEL
func (r *RegisterTrig6chain54Type) GetCsel4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain54FieldCsel4Mask) >> RegisterTrig6chain54FieldCsel4Shift)
}

// SetCsel4 CHAIN4 CSEL
func (r *RegisterTrig6chain54Type) SetCsel4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain54FieldCsel4Mask)|(uint32(value)<<RegisterTrig6chain54FieldCsel4Shift))
}

const (
	RegisterTrig6chain54FieldHwts4Shift = 4
	RegisterTrig6chain54FieldHwts4Mask  = 0xff0
)

// GetHwts4 CHAIN4 HWTS
func (r *RegisterTrig6chain54Type) GetHwts4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain54FieldHwts4Mask) >> RegisterTrig6chain54FieldHwts4Shift)
}

// SetHwts4 CHAIN4 HWTS
func (r *RegisterTrig6chain54Type) SetHwts4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain54FieldHwts4Mask)|(uint32(value)<<RegisterTrig6chain54FieldHwts4Shift))
}

const (
	RegisterTrig6chain54FieldB2b4Shift = 12
	RegisterTrig6chain54FieldB2b4Mask  = 0x1000
)

// GetB2b4 CHAIN4 B2B
func (r *RegisterTrig6chain54Type) GetB2b4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain54FieldB2b4Mask) != 0
}

// SetB2b4 CHAIN4 B2B
func (r *RegisterTrig6chain54Type) SetB2b4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig6chain54FieldB2b4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain54FieldB2b4Mask)
	}
}

const (
	RegisterTrig6chain54FieldIe4Shift = 13
	RegisterTrig6chain54FieldIe4Mask  = 0x6000
)

// GetIe4 CHAIN4 IE
func (r *RegisterTrig6chain54Type) GetIe4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain54FieldIe4Mask) >> RegisterTrig6chain54FieldIe4Shift)
}

// SetIe4 CHAIN4 IE
func (r *RegisterTrig6chain54Type) SetIe4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain54FieldIe4Mask)|(uint32(value)<<RegisterTrig6chain54FieldIe4Shift))
}

const (
	RegisterTrig6chain54FieldCsel5Shift = 16
	RegisterTrig6chain54FieldCsel5Mask  = 0xf0000
)

// GetCsel5 CHAIN5 CSEL
func (r *RegisterTrig6chain54Type) GetCsel5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain54FieldCsel5Mask) >> RegisterTrig6chain54FieldCsel5Shift)
}

// SetCsel5 CHAIN5 CSEL
func (r *RegisterTrig6chain54Type) SetCsel5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain54FieldCsel5Mask)|(uint32(value)<<RegisterTrig6chain54FieldCsel5Shift))
}

const (
	RegisterTrig6chain54FieldHwts5Shift = 20
	RegisterTrig6chain54FieldHwts5Mask  = 0xff00000
)

// GetHwts5 CHAIN5 HWTS
func (r *RegisterTrig6chain54Type) GetHwts5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain54FieldHwts5Mask) >> RegisterTrig6chain54FieldHwts5Shift)
}

// SetHwts5 CHAIN5 HWTS
func (r *RegisterTrig6chain54Type) SetHwts5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain54FieldHwts5Mask)|(uint32(value)<<RegisterTrig6chain54FieldHwts5Shift))
}

const (
	RegisterTrig6chain54FieldB2b5Shift = 28
	RegisterTrig6chain54FieldB2b5Mask  = 0x10000000
)

// GetB2b5 CHAIN5 B2B
func (r *RegisterTrig6chain54Type) GetB2b5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain54FieldB2b5Mask) != 0
}

// SetB2b5 CHAIN5 B2B
func (r *RegisterTrig6chain54Type) SetB2b5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig6chain54FieldB2b5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain54FieldB2b5Mask)
	}
}

const (
	RegisterTrig6chain54FieldIe5Shift = 29
	RegisterTrig6chain54FieldIe5Mask  = 0x60000000
)

// GetIe5 CHAIN5 IE
func (r *RegisterTrig6chain54Type) GetIe5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain54FieldIe5Mask) >> RegisterTrig6chain54FieldIe5Shift)
}

// SetIe5 CHAIN5 IE
func (r *RegisterTrig6chain54Type) SetIe5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain54FieldIe5Mask)|(uint32(value)<<RegisterTrig6chain54FieldIe5Shift))
}

// RegisterTrig6chain76Type ETC_TRIG Chain 6/7 Register
type RegisterTrig6chain76Type uint32

func (r *RegisterTrig6chain76Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig6chain76Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig6chain76Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig6chain76Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig6chain76Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig6chain76FieldCsel6Shift = 0
	RegisterTrig6chain76FieldCsel6Mask  = 0xf
)

// GetCsel6 CHAIN6 CSEL
func (r *RegisterTrig6chain76Type) GetCsel6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain76FieldCsel6Mask) >> RegisterTrig6chain76FieldCsel6Shift)
}

// SetCsel6 CHAIN6 CSEL
func (r *RegisterTrig6chain76Type) SetCsel6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain76FieldCsel6Mask)|(uint32(value)<<RegisterTrig6chain76FieldCsel6Shift))
}

const (
	RegisterTrig6chain76FieldHwts6Shift = 4
	RegisterTrig6chain76FieldHwts6Mask  = 0xff0
)

// GetHwts6 CHAIN6 HWTS
func (r *RegisterTrig6chain76Type) GetHwts6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain76FieldHwts6Mask) >> RegisterTrig6chain76FieldHwts6Shift)
}

// SetHwts6 CHAIN6 HWTS
func (r *RegisterTrig6chain76Type) SetHwts6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain76FieldHwts6Mask)|(uint32(value)<<RegisterTrig6chain76FieldHwts6Shift))
}

const (
	RegisterTrig6chain76FieldB2b6Shift = 12
	RegisterTrig6chain76FieldB2b6Mask  = 0x1000
)

// GetB2b6 CHAIN6 B2B
func (r *RegisterTrig6chain76Type) GetB2b6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain76FieldB2b6Mask) != 0
}

// SetB2b6 CHAIN6 B2B
func (r *RegisterTrig6chain76Type) SetB2b6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig6chain76FieldB2b6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain76FieldB2b6Mask)
	}
}

const (
	RegisterTrig6chain76FieldIe6Shift = 13
	RegisterTrig6chain76FieldIe6Mask  = 0x6000
)

// GetIe6 CHAIN6 IE
func (r *RegisterTrig6chain76Type) GetIe6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain76FieldIe6Mask) >> RegisterTrig6chain76FieldIe6Shift)
}

// SetIe6 CHAIN6 IE
func (r *RegisterTrig6chain76Type) SetIe6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain76FieldIe6Mask)|(uint32(value)<<RegisterTrig6chain76FieldIe6Shift))
}

const (
	RegisterTrig6chain76FieldCsel7Shift = 16
	RegisterTrig6chain76FieldCsel7Mask  = 0xf0000
)

// GetCsel7 CHAIN7 CSEL
func (r *RegisterTrig6chain76Type) GetCsel7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain76FieldCsel7Mask) >> RegisterTrig6chain76FieldCsel7Shift)
}

// SetCsel7 CHAIN7 CSEL
func (r *RegisterTrig6chain76Type) SetCsel7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain76FieldCsel7Mask)|(uint32(value)<<RegisterTrig6chain76FieldCsel7Shift))
}

const (
	RegisterTrig6chain76FieldHwts7Shift = 20
	RegisterTrig6chain76FieldHwts7Mask  = 0xff00000
)

// GetHwts7 CHAIN7 HWTS
func (r *RegisterTrig6chain76Type) GetHwts7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain76FieldHwts7Mask) >> RegisterTrig6chain76FieldHwts7Shift)
}

// SetHwts7 CHAIN7 HWTS
func (r *RegisterTrig6chain76Type) SetHwts7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain76FieldHwts7Mask)|(uint32(value)<<RegisterTrig6chain76FieldHwts7Shift))
}

const (
	RegisterTrig6chain76FieldB2b7Shift = 28
	RegisterTrig6chain76FieldB2b7Mask  = 0x10000000
)

// GetB2b7 CHAIN7 B2B
func (r *RegisterTrig6chain76Type) GetB2b7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain76FieldB2b7Mask) != 0
}

// SetB2b7 CHAIN7 B2B
func (r *RegisterTrig6chain76Type) SetB2b7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig6chain76FieldB2b7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain76FieldB2b7Mask)
	}
}

const (
	RegisterTrig6chain76FieldIe7Shift = 29
	RegisterTrig6chain76FieldIe7Mask  = 0x60000000
)

// GetIe7 CHAIN7 IE
func (r *RegisterTrig6chain76Type) GetIe7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6chain76FieldIe7Mask) >> RegisterTrig6chain76FieldIe7Shift)
}

// SetIe7 CHAIN7 IE
func (r *RegisterTrig6chain76Type) SetIe7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig6chain76FieldIe7Mask)|(uint32(value)<<RegisterTrig6chain76FieldIe7Shift))
}

// RegisterTrig6result10Type ETC_TRIG Result Data 1/0 Register
type RegisterTrig6result10Type uint32

func (r *RegisterTrig6result10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig6result10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig6result10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig6result10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig6result10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig6result10FieldData0Shift = 0
	RegisterTrig6result10FieldData0Mask  = 0xfff
)

// GetData0 Result DATA0
func (r *RegisterTrig6result10Type) GetData0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6result10FieldData0Mask) >> RegisterTrig6result10FieldData0Shift)
}

const (
	RegisterTrig6result10FieldData1Shift = 16
	RegisterTrig6result10FieldData1Mask  = 0xfff0000
)

// GetData1 Result DATA1
func (r *RegisterTrig6result10Type) GetData1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6result10FieldData1Mask) >> RegisterTrig6result10FieldData1Shift)
}

// RegisterTrig6result32Type ETC_TRIG Result Data 3/2 Register
type RegisterTrig6result32Type uint32

func (r *RegisterTrig6result32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig6result32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig6result32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig6result32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig6result32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig6result32FieldData2Shift = 0
	RegisterTrig6result32FieldData2Mask  = 0xfff
)

// GetData2 Result DATA2
func (r *RegisterTrig6result32Type) GetData2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6result32FieldData2Mask) >> RegisterTrig6result32FieldData2Shift)
}

const (
	RegisterTrig6result32FieldData3Shift = 16
	RegisterTrig6result32FieldData3Mask  = 0xfff0000
)

// GetData3 Result DATA3
func (r *RegisterTrig6result32Type) GetData3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6result32FieldData3Mask) >> RegisterTrig6result32FieldData3Shift)
}

// RegisterTrig6result54Type ETC_TRIG Result Data 5/4 Register
type RegisterTrig6result54Type uint32

func (r *RegisterTrig6result54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig6result54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig6result54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig6result54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig6result54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig6result54FieldData4Shift = 0
	RegisterTrig6result54FieldData4Mask  = 0xfff
)

// GetData4 Result DATA4
func (r *RegisterTrig6result54Type) GetData4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6result54FieldData4Mask) >> RegisterTrig6result54FieldData4Shift)
}

const (
	RegisterTrig6result54FieldData5Shift = 16
	RegisterTrig6result54FieldData5Mask  = 0xfff0000
)

// GetData5 Result DATA5
func (r *RegisterTrig6result54Type) GetData5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6result54FieldData5Mask) >> RegisterTrig6result54FieldData5Shift)
}

// RegisterTrig6result76Type ETC_TRIG Result Data 7/6 Register
type RegisterTrig6result76Type uint32

func (r *RegisterTrig6result76Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig6result76Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig6result76Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig6result76Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig6result76Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig6result76FieldData6Shift = 0
	RegisterTrig6result76FieldData6Mask  = 0xfff
)

// GetData6 Result DATA6
func (r *RegisterTrig6result76Type) GetData6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6result76FieldData6Mask) >> RegisterTrig6result76FieldData6Shift)
}

const (
	RegisterTrig6result76FieldData7Shift = 16
	RegisterTrig6result76FieldData7Mask  = 0xfff0000
)

// GetData7 Result DATA7
func (r *RegisterTrig6result76Type) GetData7() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig6result76FieldData7Mask) >> RegisterTrig6result76FieldData7Shift)
}

// RegisterTrig7ctrlType ETC_TRIG7 Control Register
type RegisterTrig7ctrlType uint32

func (r *RegisterTrig7ctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig7ctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig7ctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig7ctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig7ctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig7ctrlFieldSwtrigShift = 0
	RegisterTrig7ctrlFieldSwtrigMask  = 0x1
)

// GetSwtrig Software write 1 as the TRIGGER. This register is self-clearing.
func (r *RegisterTrig7ctrlType) GetSwtrig() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig7ctrlFieldSwtrigMask) != 0
}

// SetSwtrig Software write 1 as the TRIGGER. This register is self-clearing.
func (r *RegisterTrig7ctrlType) SetSwtrig(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig7ctrlFieldSwtrigMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig7ctrlFieldSwtrigMask)
	}
}

const (
	RegisterTrig7ctrlFieldTrigmodeShift = 4
	RegisterTrig7ctrlFieldTrigmodeMask  = 0x10
)

// GetTrigmode TRIG mode register. 1'b0: hardware trigger. 1'b1: software trigger.
func (r *RegisterTrig7ctrlType) GetTrigmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig7ctrlFieldTrigmodeMask) != 0
}

// SetTrigmode TRIG mode register. 1'b0: hardware trigger. 1'b1: software trigger.
func (r *RegisterTrig7ctrlType) SetTrigmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig7ctrlFieldTrigmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig7ctrlFieldTrigmodeMask)
	}
}

const (
	RegisterTrig7ctrlFieldTrigchainShift = 8
	RegisterTrig7ctrlFieldTrigchainMask  = 0x700
)

// GetTrigchain TRIG chain length to the ADC. 0: Trig length is 1; ... 7: Trig length is 8;
func (r *RegisterTrig7ctrlType) GetTrigchain() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7ctrlFieldTrigchainMask) >> RegisterTrig7ctrlFieldTrigchainShift)
}

// SetTrigchain TRIG chain length to the ADC. 0: Trig length is 1; ... 7: Trig length is 8;
func (r *RegisterTrig7ctrlType) SetTrigchain(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7ctrlFieldTrigchainMask)|(uint32(value)<<RegisterTrig7ctrlFieldTrigchainShift))
}

const (
	RegisterTrig7ctrlFieldTrigpriorityShift = 12
	RegisterTrig7ctrlFieldTrigpriorityMask  = 0x7000
)

// GetTrigpriority External trigger priority, 7 is highest, 0 is lowest .
func (r *RegisterTrig7ctrlType) GetTrigpriority() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7ctrlFieldTrigpriorityMask) >> RegisterTrig7ctrlFieldTrigpriorityShift)
}

// SetTrigpriority External trigger priority, 7 is highest, 0 is lowest .
func (r *RegisterTrig7ctrlType) SetTrigpriority(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7ctrlFieldTrigpriorityMask)|(uint32(value)<<RegisterTrig7ctrlFieldTrigpriorityShift))
}

const (
	RegisterTrig7ctrlFieldSyncmodeShift = 16
	RegisterTrig7ctrlFieldSyncmodeMask  = 0x10000
)

// GetSyncmode TRIG mode control . 1'b0: Disable sync mode; 1'b1: Enable sync mode
func (r *RegisterTrig7ctrlType) GetSyncmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig7ctrlFieldSyncmodeMask) != 0
}

// SetSyncmode TRIG mode control . 1'b0: Disable sync mode; 1'b1: Enable sync mode
func (r *RegisterTrig7ctrlType) SetSyncmode(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig7ctrlFieldSyncmodeMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig7ctrlFieldSyncmodeMask)
	}
}

// RegisterTrig7counterType ETC_TRIG7 Counter Register
type RegisterTrig7counterType uint32

func (r *RegisterTrig7counterType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig7counterType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig7counterType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig7counterType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig7counterType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig7counterFieldInitdelayShift = 0
	RegisterTrig7counterFieldInitdelayMask  = 0xffff
)

// GetInitdelay TRIGGER initial delay counter
func (r *RegisterTrig7counterType) GetInitdelay() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7counterFieldInitdelayMask) >> RegisterTrig7counterFieldInitdelayShift)
}

// SetInitdelay TRIGGER initial delay counter
func (r *RegisterTrig7counterType) SetInitdelay(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7counterFieldInitdelayMask)|(uint32(value)<<RegisterTrig7counterFieldInitdelayShift))
}

const (
	RegisterTrig7counterFieldSampleintervalShift = 16
	RegisterTrig7counterFieldSampleintervalMask  = 0xffff0000
)

// GetSampleinterval TRIGGER sampling interval counter
func (r *RegisterTrig7counterType) GetSampleinterval() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7counterFieldSampleintervalMask) >> RegisterTrig7counterFieldSampleintervalShift)
}

// SetSampleinterval TRIGGER sampling interval counter
func (r *RegisterTrig7counterType) SetSampleinterval(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7counterFieldSampleintervalMask)|(uint32(value)<<RegisterTrig7counterFieldSampleintervalShift))
}

// RegisterTrig7chain10Type ETC_TRIG Chain 0/1 Register
type RegisterTrig7chain10Type uint32

func (r *RegisterTrig7chain10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig7chain10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig7chain10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig7chain10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig7chain10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig7chain10FieldCsel0Shift = 0
	RegisterTrig7chain10FieldCsel0Mask  = 0xf
)

// GetCsel0 CHAIN0 CSEL ADC channel selection
func (r *RegisterTrig7chain10Type) GetCsel0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain10FieldCsel0Mask) >> RegisterTrig7chain10FieldCsel0Shift)
}

// SetCsel0 CHAIN0 CSEL ADC channel selection
func (r *RegisterTrig7chain10Type) SetCsel0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain10FieldCsel0Mask)|(uint32(value)<<RegisterTrig7chain10FieldCsel0Shift))
}

const (
	RegisterTrig7chain10FieldHwts0Shift = 4
	RegisterTrig7chain10FieldHwts0Mask  = 0xff0
)

// GetHwts0 CHAIN0 HWTS ADC hardware trigger selection
func (r *RegisterTrig7chain10Type) GetHwts0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain10FieldHwts0Mask) >> RegisterTrig7chain10FieldHwts0Shift)
}

// SetHwts0 CHAIN0 HWTS ADC hardware trigger selection
func (r *RegisterTrig7chain10Type) SetHwts0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain10FieldHwts0Mask)|(uint32(value)<<RegisterTrig7chain10FieldHwts0Shift))
}

const (
	RegisterTrig7chain10FieldB2b0Shift = 12
	RegisterTrig7chain10FieldB2b0Mask  = 0x1000
)

// GetB2b0 CHAIN0 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig7chain10Type) GetB2b0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain10FieldB2b0Mask) != 0
}

// SetB2b0 CHAIN0 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig7chain10Type) SetB2b0(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig7chain10FieldB2b0Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain10FieldB2b0Mask)
	}
}

const (
	RegisterTrig7chain10FieldIe0Shift = 13
	RegisterTrig7chain10FieldIe0Mask  = 0x6000
)

// GetIe0 CHAIN0 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig7chain10Type) GetIe0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain10FieldIe0Mask) >> RegisterTrig7chain10FieldIe0Shift)
}

// SetIe0 CHAIN0 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig7chain10Type) SetIe0(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain10FieldIe0Mask)|(uint32(value)<<RegisterTrig7chain10FieldIe0Shift))
}

const (
	RegisterTrig7chain10FieldCsel1Shift = 16
	RegisterTrig7chain10FieldCsel1Mask  = 0xf0000
)

// GetCsel1 CHAIN1 CSEL ADC channel selection
func (r *RegisterTrig7chain10Type) GetCsel1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain10FieldCsel1Mask) >> RegisterTrig7chain10FieldCsel1Shift)
}

// SetCsel1 CHAIN1 CSEL ADC channel selection
func (r *RegisterTrig7chain10Type) SetCsel1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain10FieldCsel1Mask)|(uint32(value)<<RegisterTrig7chain10FieldCsel1Shift))
}

const (
	RegisterTrig7chain10FieldHwts1Shift = 20
	RegisterTrig7chain10FieldHwts1Mask  = 0xff00000
)

// GetHwts1 CHAIN1 HWTS ADC hardware trigger selection
func (r *RegisterTrig7chain10Type) GetHwts1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain10FieldHwts1Mask) >> RegisterTrig7chain10FieldHwts1Shift)
}

// SetHwts1 CHAIN1 HWTS ADC hardware trigger selection
func (r *RegisterTrig7chain10Type) SetHwts1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain10FieldHwts1Mask)|(uint32(value)<<RegisterTrig7chain10FieldHwts1Shift))
}

const (
	RegisterTrig7chain10FieldB2b1Shift = 28
	RegisterTrig7chain10FieldB2b1Mask  = 0x10000000
)

// GetB2b1 CHAIN1 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig7chain10Type) GetB2b1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain10FieldB2b1Mask) != 0
}

// SetB2b1 CHAIN1 B2B 1'b0: Disable B2B, wait until interval is reached 1'b1: Enable B2B, back to back ADC trigger
func (r *RegisterTrig7chain10Type) SetB2b1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig7chain10FieldB2b1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain10FieldB2b1Mask)
	}
}

const (
	RegisterTrig7chain10FieldIe1Shift = 29
	RegisterTrig7chain10FieldIe1Mask  = 0x60000000
)

// GetIe1 CHAIN1 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig7chain10Type) GetIe1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain10FieldIe1Mask) >> RegisterTrig7chain10FieldIe1Shift)
}

// SetIe1 CHAIN1 IE 2'b00: No interrupt when finished 2'b01: Finished Interrupt on Done0 2'b10: Finished Interrupt on Done1 2'b11: Finished Interrupt on Done2
func (r *RegisterTrig7chain10Type) SetIe1(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain10FieldIe1Mask)|(uint32(value)<<RegisterTrig7chain10FieldIe1Shift))
}

// RegisterTrig7chain32Type ETC_TRIG Chain 2/3 Register
type RegisterTrig7chain32Type uint32

func (r *RegisterTrig7chain32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig7chain32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig7chain32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig7chain32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig7chain32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig7chain32FieldCsel2Shift = 0
	RegisterTrig7chain32FieldCsel2Mask  = 0xf
)

// GetCsel2 CHAIN2 CSEL
func (r *RegisterTrig7chain32Type) GetCsel2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain32FieldCsel2Mask) >> RegisterTrig7chain32FieldCsel2Shift)
}

// SetCsel2 CHAIN2 CSEL
func (r *RegisterTrig7chain32Type) SetCsel2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain32FieldCsel2Mask)|(uint32(value)<<RegisterTrig7chain32FieldCsel2Shift))
}

const (
	RegisterTrig7chain32FieldHwts2Shift = 4
	RegisterTrig7chain32FieldHwts2Mask  = 0xff0
)

// GetHwts2 CHAIN2 HWTS
func (r *RegisterTrig7chain32Type) GetHwts2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain32FieldHwts2Mask) >> RegisterTrig7chain32FieldHwts2Shift)
}

// SetHwts2 CHAIN2 HWTS
func (r *RegisterTrig7chain32Type) SetHwts2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain32FieldHwts2Mask)|(uint32(value)<<RegisterTrig7chain32FieldHwts2Shift))
}

const (
	RegisterTrig7chain32FieldB2b2Shift = 12
	RegisterTrig7chain32FieldB2b2Mask  = 0x1000
)

// GetB2b2 CHAIN2 B2B
func (r *RegisterTrig7chain32Type) GetB2b2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain32FieldB2b2Mask) != 0
}

// SetB2b2 CHAIN2 B2B
func (r *RegisterTrig7chain32Type) SetB2b2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig7chain32FieldB2b2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain32FieldB2b2Mask)
	}
}

const (
	RegisterTrig7chain32FieldIe2Shift = 13
	RegisterTrig7chain32FieldIe2Mask  = 0x6000
)

// GetIe2 CHAIN2 IE
func (r *RegisterTrig7chain32Type) GetIe2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain32FieldIe2Mask) >> RegisterTrig7chain32FieldIe2Shift)
}

// SetIe2 CHAIN2 IE
func (r *RegisterTrig7chain32Type) SetIe2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain32FieldIe2Mask)|(uint32(value)<<RegisterTrig7chain32FieldIe2Shift))
}

const (
	RegisterTrig7chain32FieldCsel3Shift = 16
	RegisterTrig7chain32FieldCsel3Mask  = 0xf0000
)

// GetCsel3 CHAIN3 CSEL
func (r *RegisterTrig7chain32Type) GetCsel3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain32FieldCsel3Mask) >> RegisterTrig7chain32FieldCsel3Shift)
}

// SetCsel3 CHAIN3 CSEL
func (r *RegisterTrig7chain32Type) SetCsel3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain32FieldCsel3Mask)|(uint32(value)<<RegisterTrig7chain32FieldCsel3Shift))
}

const (
	RegisterTrig7chain32FieldHwts3Shift = 20
	RegisterTrig7chain32FieldHwts3Mask  = 0xff00000
)

// GetHwts3 CHAIN3 HWTS
func (r *RegisterTrig7chain32Type) GetHwts3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain32FieldHwts3Mask) >> RegisterTrig7chain32FieldHwts3Shift)
}

// SetHwts3 CHAIN3 HWTS
func (r *RegisterTrig7chain32Type) SetHwts3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain32FieldHwts3Mask)|(uint32(value)<<RegisterTrig7chain32FieldHwts3Shift))
}

const (
	RegisterTrig7chain32FieldB2b3Shift = 28
	RegisterTrig7chain32FieldB2b3Mask  = 0x10000000
)

// GetB2b3 CHAIN3 B2B
func (r *RegisterTrig7chain32Type) GetB2b3() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain32FieldB2b3Mask) != 0
}

// SetB2b3 CHAIN3 B2B
func (r *RegisterTrig7chain32Type) SetB2b3(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig7chain32FieldB2b3Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain32FieldB2b3Mask)
	}
}

const (
	RegisterTrig7chain32FieldIe3Shift = 29
	RegisterTrig7chain32FieldIe3Mask  = 0x60000000
)

// GetIe3 CHAIN3 IE
func (r *RegisterTrig7chain32Type) GetIe3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain32FieldIe3Mask) >> RegisterTrig7chain32FieldIe3Shift)
}

// SetIe3 CHAIN3 IE
func (r *RegisterTrig7chain32Type) SetIe3(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain32FieldIe3Mask)|(uint32(value)<<RegisterTrig7chain32FieldIe3Shift))
}

// RegisterTrig7chain54Type ETC_TRIG Chain 4/5 Register
type RegisterTrig7chain54Type uint32

func (r *RegisterTrig7chain54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig7chain54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig7chain54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig7chain54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig7chain54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig7chain54FieldCsel4Shift = 0
	RegisterTrig7chain54FieldCsel4Mask  = 0xf
)

// GetCsel4 CHAIN4 CSEL
func (r *RegisterTrig7chain54Type) GetCsel4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain54FieldCsel4Mask) >> RegisterTrig7chain54FieldCsel4Shift)
}

// SetCsel4 CHAIN4 CSEL
func (r *RegisterTrig7chain54Type) SetCsel4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain54FieldCsel4Mask)|(uint32(value)<<RegisterTrig7chain54FieldCsel4Shift))
}

const (
	RegisterTrig7chain54FieldHwts4Shift = 4
	RegisterTrig7chain54FieldHwts4Mask  = 0xff0
)

// GetHwts4 CHAIN4 HWTS
func (r *RegisterTrig7chain54Type) GetHwts4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain54FieldHwts4Mask) >> RegisterTrig7chain54FieldHwts4Shift)
}

// SetHwts4 CHAIN4 HWTS
func (r *RegisterTrig7chain54Type) SetHwts4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain54FieldHwts4Mask)|(uint32(value)<<RegisterTrig7chain54FieldHwts4Shift))
}

const (
	RegisterTrig7chain54FieldB2b4Shift = 12
	RegisterTrig7chain54FieldB2b4Mask  = 0x1000
)

// GetB2b4 CHAIN4 B2B
func (r *RegisterTrig7chain54Type) GetB2b4() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain54FieldB2b4Mask) != 0
}

// SetB2b4 CHAIN4 B2B
func (r *RegisterTrig7chain54Type) SetB2b4(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig7chain54FieldB2b4Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain54FieldB2b4Mask)
	}
}

const (
	RegisterTrig7chain54FieldIe4Shift = 13
	RegisterTrig7chain54FieldIe4Mask  = 0x6000
)

// GetIe4 CHAIN4 IE
func (r *RegisterTrig7chain54Type) GetIe4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain54FieldIe4Mask) >> RegisterTrig7chain54FieldIe4Shift)
}

// SetIe4 CHAIN4 IE
func (r *RegisterTrig7chain54Type) SetIe4(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain54FieldIe4Mask)|(uint32(value)<<RegisterTrig7chain54FieldIe4Shift))
}

const (
	RegisterTrig7chain54FieldCsel5Shift = 16
	RegisterTrig7chain54FieldCsel5Mask  = 0xf0000
)

// GetCsel5 CHAIN5 CSEL
func (r *RegisterTrig7chain54Type) GetCsel5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain54FieldCsel5Mask) >> RegisterTrig7chain54FieldCsel5Shift)
}

// SetCsel5 CHAIN5 CSEL
func (r *RegisterTrig7chain54Type) SetCsel5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain54FieldCsel5Mask)|(uint32(value)<<RegisterTrig7chain54FieldCsel5Shift))
}

const (
	RegisterTrig7chain54FieldHwts5Shift = 20
	RegisterTrig7chain54FieldHwts5Mask  = 0xff00000
)

// GetHwts5 CHAIN5 HWTS
func (r *RegisterTrig7chain54Type) GetHwts5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain54FieldHwts5Mask) >> RegisterTrig7chain54FieldHwts5Shift)
}

// SetHwts5 CHAIN5 HWTS
func (r *RegisterTrig7chain54Type) SetHwts5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain54FieldHwts5Mask)|(uint32(value)<<RegisterTrig7chain54FieldHwts5Shift))
}

const (
	RegisterTrig7chain54FieldB2b5Shift = 28
	RegisterTrig7chain54FieldB2b5Mask  = 0x10000000
)

// GetB2b5 CHAIN5 B2B
func (r *RegisterTrig7chain54Type) GetB2b5() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain54FieldB2b5Mask) != 0
}

// SetB2b5 CHAIN5 B2B
func (r *RegisterTrig7chain54Type) SetB2b5(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig7chain54FieldB2b5Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain54FieldB2b5Mask)
	}
}

const (
	RegisterTrig7chain54FieldIe5Shift = 29
	RegisterTrig7chain54FieldIe5Mask  = 0x60000000
)

// GetIe5 CHAIN5 IE
func (r *RegisterTrig7chain54Type) GetIe5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain54FieldIe5Mask) >> RegisterTrig7chain54FieldIe5Shift)
}

// SetIe5 CHAIN5 IE
func (r *RegisterTrig7chain54Type) SetIe5(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain54FieldIe5Mask)|(uint32(value)<<RegisterTrig7chain54FieldIe5Shift))
}

// RegisterTrig7chain76Type ETC_TRIG Chain 6/7 Register
type RegisterTrig7chain76Type uint32

func (r *RegisterTrig7chain76Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig7chain76Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig7chain76Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig7chain76Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig7chain76Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig7chain76FieldCsel6Shift = 0
	RegisterTrig7chain76FieldCsel6Mask  = 0xf
)

// GetCsel6 CHAIN6 CSEL
func (r *RegisterTrig7chain76Type) GetCsel6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain76FieldCsel6Mask) >> RegisterTrig7chain76FieldCsel6Shift)
}

// SetCsel6 CHAIN6 CSEL
func (r *RegisterTrig7chain76Type) SetCsel6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain76FieldCsel6Mask)|(uint32(value)<<RegisterTrig7chain76FieldCsel6Shift))
}

const (
	RegisterTrig7chain76FieldHwts6Shift = 4
	RegisterTrig7chain76FieldHwts6Mask  = 0xff0
)

// GetHwts6 CHAIN6 HWTS
func (r *RegisterTrig7chain76Type) GetHwts6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain76FieldHwts6Mask) >> RegisterTrig7chain76FieldHwts6Shift)
}

// SetHwts6 CHAIN6 HWTS
func (r *RegisterTrig7chain76Type) SetHwts6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain76FieldHwts6Mask)|(uint32(value)<<RegisterTrig7chain76FieldHwts6Shift))
}

const (
	RegisterTrig7chain76FieldB2b6Shift = 12
	RegisterTrig7chain76FieldB2b6Mask  = 0x1000
)

// GetB2b6 CHAIN6 B2B
func (r *RegisterTrig7chain76Type) GetB2b6() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain76FieldB2b6Mask) != 0
}

// SetB2b6 CHAIN6 B2B
func (r *RegisterTrig7chain76Type) SetB2b6(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig7chain76FieldB2b6Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain76FieldB2b6Mask)
	}
}

const (
	RegisterTrig7chain76FieldIe6Shift = 13
	RegisterTrig7chain76FieldIe6Mask  = 0x6000
)

// GetIe6 CHAIN6 IE
func (r *RegisterTrig7chain76Type) GetIe6() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain76FieldIe6Mask) >> RegisterTrig7chain76FieldIe6Shift)
}

// SetIe6 CHAIN6 IE
func (r *RegisterTrig7chain76Type) SetIe6(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain76FieldIe6Mask)|(uint32(value)<<RegisterTrig7chain76FieldIe6Shift))
}

const (
	RegisterTrig7chain76FieldCsel7Shift = 16
	RegisterTrig7chain76FieldCsel7Mask  = 0xf0000
)

// GetCsel7 CHAIN7 CSEL
func (r *RegisterTrig7chain76Type) GetCsel7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain76FieldCsel7Mask) >> RegisterTrig7chain76FieldCsel7Shift)
}

// SetCsel7 CHAIN7 CSEL
func (r *RegisterTrig7chain76Type) SetCsel7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain76FieldCsel7Mask)|(uint32(value)<<RegisterTrig7chain76FieldCsel7Shift))
}

const (
	RegisterTrig7chain76FieldHwts7Shift = 20
	RegisterTrig7chain76FieldHwts7Mask  = 0xff00000
)

// GetHwts7 CHAIN7 HWTS
func (r *RegisterTrig7chain76Type) GetHwts7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain76FieldHwts7Mask) >> RegisterTrig7chain76FieldHwts7Shift)
}

// SetHwts7 CHAIN7 HWTS
func (r *RegisterTrig7chain76Type) SetHwts7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain76FieldHwts7Mask)|(uint32(value)<<RegisterTrig7chain76FieldHwts7Shift))
}

const (
	RegisterTrig7chain76FieldB2b7Shift = 28
	RegisterTrig7chain76FieldB2b7Mask  = 0x10000000
)

// GetB2b7 CHAIN7 B2B
func (r *RegisterTrig7chain76Type) GetB2b7() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain76FieldB2b7Mask) != 0
}

// SetB2b7 CHAIN7 B2B
func (r *RegisterTrig7chain76Type) SetB2b7(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTrig7chain76FieldB2b7Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain76FieldB2b7Mask)
	}
}

const (
	RegisterTrig7chain76FieldIe7Shift = 29
	RegisterTrig7chain76FieldIe7Mask  = 0x60000000
)

// GetIe7 CHAIN7 IE
func (r *RegisterTrig7chain76Type) GetIe7() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7chain76FieldIe7Mask) >> RegisterTrig7chain76FieldIe7Shift)
}

// SetIe7 CHAIN7 IE
func (r *RegisterTrig7chain76Type) SetIe7(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTrig7chain76FieldIe7Mask)|(uint32(value)<<RegisterTrig7chain76FieldIe7Shift))
}

// RegisterTrig7result10Type ETC_TRIG Result Data 1/0 Register
type RegisterTrig7result10Type uint32

func (r *RegisterTrig7result10Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig7result10Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig7result10Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig7result10Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig7result10Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig7result10FieldData0Shift = 0
	RegisterTrig7result10FieldData0Mask  = 0xfff
)

// GetData0 Result DATA0
func (r *RegisterTrig7result10Type) GetData0() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7result10FieldData0Mask) >> RegisterTrig7result10FieldData0Shift)
}

const (
	RegisterTrig7result10FieldData1Shift = 16
	RegisterTrig7result10FieldData1Mask  = 0xfff0000
)

// GetData1 Result DATA1
func (r *RegisterTrig7result10Type) GetData1() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7result10FieldData1Mask) >> RegisterTrig7result10FieldData1Shift)
}

// RegisterTrig7result32Type ETC_TRIG Result Data 3/2 Register
type RegisterTrig7result32Type uint32

func (r *RegisterTrig7result32Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig7result32Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig7result32Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig7result32Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig7result32Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig7result32FieldData2Shift = 0
	RegisterTrig7result32FieldData2Mask  = 0xfff
)

// GetData2 Result DATA2
func (r *RegisterTrig7result32Type) GetData2() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7result32FieldData2Mask) >> RegisterTrig7result32FieldData2Shift)
}

const (
	RegisterTrig7result32FieldData3Shift = 16
	RegisterTrig7result32FieldData3Mask  = 0xfff0000
)

// GetData3 Result DATA3
func (r *RegisterTrig7result32Type) GetData3() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7result32FieldData3Mask) >> RegisterTrig7result32FieldData3Shift)
}

// RegisterTrig7result54Type ETC_TRIG Result Data 5/4 Register
type RegisterTrig7result54Type uint32

func (r *RegisterTrig7result54Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig7result54Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig7result54Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig7result54Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig7result54Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig7result54FieldData4Shift = 0
	RegisterTrig7result54FieldData4Mask  = 0xfff
)

// GetData4 Result DATA4
func (r *RegisterTrig7result54Type) GetData4() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7result54FieldData4Mask) >> RegisterTrig7result54FieldData4Shift)
}

const (
	RegisterTrig7result54FieldData5Shift = 16
	RegisterTrig7result54FieldData5Mask  = 0xfff0000
)

// GetData5 Result DATA5
func (r *RegisterTrig7result54Type) GetData5() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7result54FieldData5Mask) >> RegisterTrig7result54FieldData5Shift)
}

// RegisterTrig7result76Type ETC_TRIG Result Data 7/6 Register
type RegisterTrig7result76Type uint32

func (r *RegisterTrig7result76Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTrig7result76Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTrig7result76Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTrig7result76Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTrig7result76Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTrig7result76FieldData6Shift = 0
	RegisterTrig7result76FieldData6Mask  = 0xfff
)

// GetData6 Result DATA6
func (r *RegisterTrig7result76Type) GetData6() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7result76FieldData6Mask) >> RegisterTrig7result76FieldData6Shift)
}

const (
	RegisterTrig7result76FieldData7Shift = 16
	RegisterTrig7result76FieldData7Mask  = 0xfff0000
)

// GetData7 Result DATA7
func (r *RegisterTrig7result76Type) GetData7() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTrig7result76FieldData7Mask) >> RegisterTrig7result76FieldData7Shift)
}
