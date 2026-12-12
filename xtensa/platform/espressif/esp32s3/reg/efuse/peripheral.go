//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package efuse

import (
	"unsafe"
	"volatile"
)

var (
	Efuse = (*_efuse)(unsafe.Pointer(uintptr(0x60007000)))
)

type _efuse struct {
	Pgmdata0        RegisterPgmdata0Type
	Pgmdata1        RegisterPgmdata1Type
	Pgmdata2        RegisterPgmdata2Type
	Pgmdata3        RegisterPgmdata3Type
	Pgmdata4        RegisterPgmdata4Type
	Pgmdata5        RegisterPgmdata5Type
	Pgmdata6        RegisterPgmdata6Type
	Pgmdata7        RegisterPgmdata7Type
	Pgmcheckvalue0  RegisterPgmcheckvalue0Type
	Pgmcheckvalue1  RegisterPgmcheckvalue1Type
	Pgmcheckvalue2  RegisterPgmcheckvalue2Type
	Rdwrdis         RegisterRdwrdisType
	Rdrepeatdata0   RegisterRdrepeatdata0Type
	Rdrepeatdata1   RegisterRdrepeatdata1Type
	Rdrepeatdata2   RegisterRdrepeatdata2Type
	Rdrepeatdata3   RegisterRdrepeatdata3Type
	Rdrepeatdata4   RegisterRdrepeatdata4Type
	Rdmacspisys0    RegisterRdmacspisys0Type
	Rdmacspisys1    RegisterRdmacspisys1Type
	Rdmacspisys2    RegisterRdmacspisys2Type
	Rdmacspisys3    RegisterRdmacspisys3Type
	Rdmacspisys4    RegisterRdmacspisys4Type
	Rdmacspisys5    RegisterRdmacspisys5Type
	Rdsyspart1data0 RegisterRdsyspart1data0Type
	Rdsyspart1data1 RegisterRdsyspart1data1Type
	Rdsyspart1data2 RegisterRdsyspart1data2Type
	Rdsyspart1data3 RegisterRdsyspart1data3Type
	Rdsyspart1data4 RegisterRdsyspart1data4Type
	Rdsyspart1data5 RegisterRdsyspart1data5Type
	Rdsyspart1data6 RegisterRdsyspart1data6Type
	Rdsyspart1data7 RegisterRdsyspart1data7Type
	Rdusrdata0      RegisterRdusrdata0Type
	Rdusrdata1      RegisterRdusrdata1Type
	Rdusrdata2      RegisterRdusrdata2Type
	Rdusrdata3      RegisterRdusrdata3Type
	Rdusrdata4      RegisterRdusrdata4Type
	Rdusrdata5      RegisterRdusrdata5Type
	Rdusrdata6      RegisterRdusrdata6Type
	Rdusrdata7      RegisterRdusrdata7Type
	Rdkey0data0     RegisterRdkey0data0Type
	Rdkey0data1     RegisterRdkey0data1Type
	Rdkey0data2     RegisterRdkey0data2Type
	Rdkey0data3     RegisterRdkey0data3Type
	Rdkey0data4     RegisterRdkey0data4Type
	Rdkey0data5     RegisterRdkey0data5Type
	Rdkey0data6     RegisterRdkey0data6Type
	Rdkey0data7     RegisterRdkey0data7Type
	Rdkey1data0     RegisterRdkey1data0Type
	Rdkey1data1     RegisterRdkey1data1Type
	Rdkey1data2     RegisterRdkey1data2Type
	Rdkey1data3     RegisterRdkey1data3Type
	Rdkey1data4     RegisterRdkey1data4Type
	Rdkey1data5     RegisterRdkey1data5Type
	Rdkey1data6     RegisterRdkey1data6Type
	Rdkey1data7     RegisterRdkey1data7Type
	Rdkey2data0     RegisterRdkey2data0Type
	Rdkey2data1     RegisterRdkey2data1Type
	Rdkey2data2     RegisterRdkey2data2Type
	Rdkey2data3     RegisterRdkey2data3Type
	Rdkey2data4     RegisterRdkey2data4Type
	Rdkey2data5     RegisterRdkey2data5Type
	Rdkey2data6     RegisterRdkey2data6Type
	Rdkey2data7     RegisterRdkey2data7Type
	Rdkey3data0     RegisterRdkey3data0Type
	Rdkey3data1     RegisterRdkey3data1Type
	Rdkey3data2     RegisterRdkey3data2Type
	Rdkey3data3     RegisterRdkey3data3Type
	Rdkey3data4     RegisterRdkey3data4Type
	Rdkey3data5     RegisterRdkey3data5Type
	Rdkey3data6     RegisterRdkey3data6Type
	Rdkey3data7     RegisterRdkey3data7Type
	Rdkey4data0     RegisterRdkey4data0Type
	Rdkey4data1     RegisterRdkey4data1Type
	Rdkey4data2     RegisterRdkey4data2Type
	Rdkey4data3     RegisterRdkey4data3Type
	Rdkey4data4     RegisterRdkey4data4Type
	Rdkey4data5     RegisterRdkey4data5Type
	Rdkey4data6     RegisterRdkey4data6Type
	Rdkey4data7     RegisterRdkey4data7Type
	Rdkey5data0     RegisterRdkey5data0Type
	Rdkey5data1     RegisterRdkey5data1Type
	Rdkey5data2     RegisterRdkey5data2Type
	Rdkey5data3     RegisterRdkey5data3Type
	Rdkey5data4     RegisterRdkey5data4Type
	Rdkey5data5     RegisterRdkey5data5Type
	Rdkey5data6     RegisterRdkey5data6Type
	Rdkey5data7     RegisterRdkey5data7Type
	Rdsyspart2data0 RegisterRdsyspart2data0Type
	Rdsyspart2data1 RegisterRdsyspart2data1Type
	Rdsyspart2data2 RegisterRdsyspart2data2Type
	Rdsyspart2data3 RegisterRdsyspart2data3Type
	Rdsyspart2data4 RegisterRdsyspart2data4Type
	Rdsyspart2data5 RegisterRdsyspart2data5Type
	Rdsyspart2data6 RegisterRdsyspart2data6Type
	Rdsyspart2data7 RegisterRdsyspart2data7Type
	Rdrepeaterr0    RegisterRdrepeaterr0Type
	Rdrepeaterr1    RegisterRdrepeaterr1Type
	Rdrepeaterr2    RegisterRdrepeaterr2Type
	Rdrepeaterr3    RegisterRdrepeaterr3Type
	_               [4]byte
	Rdrepeaterr4    RegisterRdrepeaterr4Type
	_               [44]byte
	Rdrserr0        RegisterRdrserr0Type
	Rdrserr1        RegisterRdrserr1Type
	Clk             RegisterClkType
	Conf            RegisterConfType
	Status          RegisterStatusType
	Cmd             RegisterCmdType
	Intraw          RegisterIntrawType
	Intst           RegisterIntstType
	Intena          RegisterIntenaType
	Intclr          RegisterIntclrType
	Dacconf         RegisterDacconfType
	Rdtimconf       RegisterRdtimconfType
	_               [4]byte
	Wrtimconf1      RegisterWrtimconf1Type
	Wrtimconf2      RegisterWrtimconf2Type
	Date            RegisterDateType
}

// RegisterPgmdata0Type Register 0 that stores data to be programmed.
type RegisterPgmdata0Type uint32

func (r *RegisterPgmdata0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPgmdata0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPgmdata0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPgmdata0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPgmdata0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPgmdata0FieldPgmdata0Shift = 0
	RegisterPgmdata0FieldPgmdata0Mask  = 0xffffffff
)

// GetPgmdata0 The content of the 0th 32-bit data to be programmed.
func (r *RegisterPgmdata0Type) GetPgmdata0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPgmdata0FieldPgmdata0Mask) >> RegisterPgmdata0FieldPgmdata0Shift)
}

// SetPgmdata0 The content of the 0th 32-bit data to be programmed.
func (r *RegisterPgmdata0Type) SetPgmdata0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPgmdata0FieldPgmdata0Mask)|(uint32(value)<<RegisterPgmdata0FieldPgmdata0Shift))
}

// RegisterPgmdata1Type Register 1 that stores data to be programmed.
type RegisterPgmdata1Type uint32

func (r *RegisterPgmdata1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPgmdata1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPgmdata1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPgmdata1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPgmdata1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPgmdata1FieldPgmdata1Shift = 0
	RegisterPgmdata1FieldPgmdata1Mask  = 0xffffffff
)

// GetPgmdata1 The content of the 1st 32-bit data to be programmed.
func (r *RegisterPgmdata1Type) GetPgmdata1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPgmdata1FieldPgmdata1Mask) >> RegisterPgmdata1FieldPgmdata1Shift)
}

// SetPgmdata1 The content of the 1st 32-bit data to be programmed.
func (r *RegisterPgmdata1Type) SetPgmdata1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPgmdata1FieldPgmdata1Mask)|(uint32(value)<<RegisterPgmdata1FieldPgmdata1Shift))
}

// RegisterPgmdata2Type Register 2 that stores data to be programmed.
type RegisterPgmdata2Type uint32

func (r *RegisterPgmdata2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPgmdata2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPgmdata2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPgmdata2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPgmdata2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPgmdata2FieldPgmdata2Shift = 0
	RegisterPgmdata2FieldPgmdata2Mask  = 0xffffffff
)

// GetPgmdata2 The content of the 2nd 32-bit data to be programmed.
func (r *RegisterPgmdata2Type) GetPgmdata2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPgmdata2FieldPgmdata2Mask) >> RegisterPgmdata2FieldPgmdata2Shift)
}

// SetPgmdata2 The content of the 2nd 32-bit data to be programmed.
func (r *RegisterPgmdata2Type) SetPgmdata2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPgmdata2FieldPgmdata2Mask)|(uint32(value)<<RegisterPgmdata2FieldPgmdata2Shift))
}

// RegisterPgmdata3Type Register 3 that stores data to be programmed.
type RegisterPgmdata3Type uint32

func (r *RegisterPgmdata3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPgmdata3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPgmdata3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPgmdata3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPgmdata3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPgmdata3FieldPgmdata3Shift = 0
	RegisterPgmdata3FieldPgmdata3Mask  = 0xffffffff
)

// GetPgmdata3 The content of the 3rd 32-bit data to be programmed.
func (r *RegisterPgmdata3Type) GetPgmdata3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPgmdata3FieldPgmdata3Mask) >> RegisterPgmdata3FieldPgmdata3Shift)
}

// SetPgmdata3 The content of the 3rd 32-bit data to be programmed.
func (r *RegisterPgmdata3Type) SetPgmdata3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPgmdata3FieldPgmdata3Mask)|(uint32(value)<<RegisterPgmdata3FieldPgmdata3Shift))
}

// RegisterPgmdata4Type Register 4 that stores data to be programmed.
type RegisterPgmdata4Type uint32

func (r *RegisterPgmdata4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPgmdata4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPgmdata4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPgmdata4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPgmdata4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPgmdata4FieldPgmdata4Shift = 0
	RegisterPgmdata4FieldPgmdata4Mask  = 0xffffffff
)

// GetPgmdata4 The content of the 4th 32-bit data to be programmed.
func (r *RegisterPgmdata4Type) GetPgmdata4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPgmdata4FieldPgmdata4Mask) >> RegisterPgmdata4FieldPgmdata4Shift)
}

// SetPgmdata4 The content of the 4th 32-bit data to be programmed.
func (r *RegisterPgmdata4Type) SetPgmdata4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPgmdata4FieldPgmdata4Mask)|(uint32(value)<<RegisterPgmdata4FieldPgmdata4Shift))
}

// RegisterPgmdata5Type Register 5 that stores data to be programmed.
type RegisterPgmdata5Type uint32

func (r *RegisterPgmdata5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPgmdata5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPgmdata5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPgmdata5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPgmdata5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPgmdata5FieldPgmdata5Shift = 0
	RegisterPgmdata5FieldPgmdata5Mask  = 0xffffffff
)

// GetPgmdata5 The content of the 5th 32-bit data to be programmed.
func (r *RegisterPgmdata5Type) GetPgmdata5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPgmdata5FieldPgmdata5Mask) >> RegisterPgmdata5FieldPgmdata5Shift)
}

// SetPgmdata5 The content of the 5th 32-bit data to be programmed.
func (r *RegisterPgmdata5Type) SetPgmdata5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPgmdata5FieldPgmdata5Mask)|(uint32(value)<<RegisterPgmdata5FieldPgmdata5Shift))
}

// RegisterPgmdata6Type Register 6 that stores data to be programmed.
type RegisterPgmdata6Type uint32

func (r *RegisterPgmdata6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPgmdata6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPgmdata6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPgmdata6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPgmdata6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPgmdata6FieldPgmdata6Shift = 0
	RegisterPgmdata6FieldPgmdata6Mask  = 0xffffffff
)

// GetPgmdata6 The content of the 6th 32-bit data to be programmed.
func (r *RegisterPgmdata6Type) GetPgmdata6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPgmdata6FieldPgmdata6Mask) >> RegisterPgmdata6FieldPgmdata6Shift)
}

// SetPgmdata6 The content of the 6th 32-bit data to be programmed.
func (r *RegisterPgmdata6Type) SetPgmdata6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPgmdata6FieldPgmdata6Mask)|(uint32(value)<<RegisterPgmdata6FieldPgmdata6Shift))
}

// RegisterPgmdata7Type Register 7 that stores data to be programmed.
type RegisterPgmdata7Type uint32

func (r *RegisterPgmdata7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPgmdata7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPgmdata7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPgmdata7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPgmdata7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPgmdata7FieldPgmdata7Shift = 0
	RegisterPgmdata7FieldPgmdata7Mask  = 0xffffffff
)

// GetPgmdata7 The content of the 7th 32-bit data to be programmed.
func (r *RegisterPgmdata7Type) GetPgmdata7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPgmdata7FieldPgmdata7Mask) >> RegisterPgmdata7FieldPgmdata7Shift)
}

// SetPgmdata7 The content of the 7th 32-bit data to be programmed.
func (r *RegisterPgmdata7Type) SetPgmdata7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPgmdata7FieldPgmdata7Mask)|(uint32(value)<<RegisterPgmdata7FieldPgmdata7Shift))
}

// RegisterPgmcheckvalue0Type Register 0 that stores the RS code to be programmed.
type RegisterPgmcheckvalue0Type uint32

func (r *RegisterPgmcheckvalue0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPgmcheckvalue0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPgmcheckvalue0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPgmcheckvalue0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPgmcheckvalue0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPgmcheckvalue0FieldPgmrsdata0Shift = 0
	RegisterPgmcheckvalue0FieldPgmrsdata0Mask  = 0xffffffff
)

// GetPgmrsdata0 The content of the 0th 32-bit RS code to be programmed.
func (r *RegisterPgmcheckvalue0Type) GetPgmrsdata0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPgmcheckvalue0FieldPgmrsdata0Mask) >> RegisterPgmcheckvalue0FieldPgmrsdata0Shift)
}

// SetPgmrsdata0 The content of the 0th 32-bit RS code to be programmed.
func (r *RegisterPgmcheckvalue0Type) SetPgmrsdata0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPgmcheckvalue0FieldPgmrsdata0Mask)|(uint32(value)<<RegisterPgmcheckvalue0FieldPgmrsdata0Shift))
}

// RegisterPgmcheckvalue1Type Register 1 that stores the RS code to be programmed.
type RegisterPgmcheckvalue1Type uint32

func (r *RegisterPgmcheckvalue1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPgmcheckvalue1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPgmcheckvalue1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPgmcheckvalue1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPgmcheckvalue1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPgmcheckvalue1FieldPgmrsdata1Shift = 0
	RegisterPgmcheckvalue1FieldPgmrsdata1Mask  = 0xffffffff
)

// GetPgmrsdata1 The content of the 1st 32-bit RS code to be programmed.
func (r *RegisterPgmcheckvalue1Type) GetPgmrsdata1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPgmcheckvalue1FieldPgmrsdata1Mask) >> RegisterPgmcheckvalue1FieldPgmrsdata1Shift)
}

// SetPgmrsdata1 The content of the 1st 32-bit RS code to be programmed.
func (r *RegisterPgmcheckvalue1Type) SetPgmrsdata1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPgmcheckvalue1FieldPgmrsdata1Mask)|(uint32(value)<<RegisterPgmcheckvalue1FieldPgmrsdata1Shift))
}

// RegisterPgmcheckvalue2Type Register 2 that stores the RS code to be programmed.
type RegisterPgmcheckvalue2Type uint32

func (r *RegisterPgmcheckvalue2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPgmcheckvalue2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPgmcheckvalue2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPgmcheckvalue2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPgmcheckvalue2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPgmcheckvalue2FieldPgmrsdata2Shift = 0
	RegisterPgmcheckvalue2FieldPgmrsdata2Mask  = 0xffffffff
)

// GetPgmrsdata2 The content of the 2nd 32-bit RS code to be programmed.
func (r *RegisterPgmcheckvalue2Type) GetPgmrsdata2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterPgmcheckvalue2FieldPgmrsdata2Mask) >> RegisterPgmcheckvalue2FieldPgmrsdata2Shift)
}

// SetPgmrsdata2 The content of the 2nd 32-bit RS code to be programmed.
func (r *RegisterPgmcheckvalue2Type) SetPgmrsdata2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterPgmcheckvalue2FieldPgmrsdata2Mask)|(uint32(value)<<RegisterPgmcheckvalue2FieldPgmrsdata2Shift))
}

// RegisterRdwrdisType BLOCK0 data register 0.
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

// GetWrdis Disable programming of individual eFuses.
func (r *RegisterRdwrdisType) GetWrdis() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdwrdisFieldWrdisMask) >> RegisterRdwrdisFieldWrdisShift)
}

// RegisterRdrepeatdata0Type BLOCK0 data register 1.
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

// GetRddis Set this bit to disable reading from BlOCK4-10.
func (r *RegisterRdrepeatdata0Type) GetRddis() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldRddisMask) >> RegisterRdrepeatdata0FieldRddisShift)
}

const (
	RegisterRdrepeatdata0FieldDisrtcrambootShift = 7
	RegisterRdrepeatdata0FieldDisrtcrambootMask  = 0x80
)

// GetDisrtcramboot Set this bit to disable boot from RTC RAM.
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

// GetDisdownloadicache Set this bit to disable Icache in download mode (boot_mode[3:0] is 0, 1, 2, 3, 6, 7).
func (r *RegisterRdrepeatdata0Type) GetDisdownloadicache() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldDisdownloadicacheMask) != 0
}

const (
	RegisterRdrepeatdata0FieldDisdownloaddcacheShift = 11
	RegisterRdrepeatdata0FieldDisdownloaddcacheMask  = 0x800
)

// GetDisdownloaddcache Set this bit to disable Dcache in download mode ( boot_mode[3:0] is 0, 1, 2, 3, 6, 7).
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

// GetDisusb Set this bit to disable USB function.
func (r *RegisterRdrepeatdata0Type) GetDisusb() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldDisusbMask) != 0
}

const (
	RegisterRdrepeatdata0FieldDiscanShift = 14
	RegisterRdrepeatdata0FieldDiscanMask  = 0x4000
)

// GetDiscan Set this bit to disable CAN function.
func (r *RegisterRdrepeatdata0Type) GetDiscan() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldDiscanMask) != 0
}

const (
	RegisterRdrepeatdata0FieldDisappcpuShift = 15
	RegisterRdrepeatdata0FieldDisappcpuMask  = 0x8000
)

// GetDisappcpu Disable app cpu.
func (r *RegisterRdrepeatdata0Type) GetDisappcpu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldDisappcpuMask) != 0
}

const (
	RegisterRdrepeatdata0FieldSoftdisjtagShift = 16
	RegisterRdrepeatdata0FieldSoftdisjtagMask  = 0x70000
)

// GetSoftdisjtag Set these bits to disable JTAG in the soft way (odd number 1 means disable ). JTAG can be enabled in HMAC module.
func (r *RegisterRdrepeatdata0Type) GetSoftdisjtag() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldSoftdisjtagMask) >> RegisterRdrepeatdata0FieldSoftdisjtagShift)
}

const (
	RegisterRdrepeatdata0FieldDispadjtagShift = 19
	RegisterRdrepeatdata0FieldDispadjtagMask  = 0x80000
)

// GetDispadjtag Set this bit to disable JTAG in the hard way. JTAG is disabled permanently.
func (r *RegisterRdrepeatdata0Type) GetDispadjtag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldDispadjtagMask) != 0
}

const (
	RegisterRdrepeatdata0FieldDisdownloadmanualencryptShift = 20
	RegisterRdrepeatdata0FieldDisdownloadmanualencryptMask  = 0x100000
)

// GetDisdownloadmanualencrypt Set this bit to disable flash encryption when in download boot modes.
func (r *RegisterRdrepeatdata0Type) GetDisdownloadmanualencrypt() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldDisdownloadmanualencryptMask) != 0
}

const (
	RegisterRdrepeatdata0FieldUsbdrefhShift = 21
	RegisterRdrepeatdata0FieldUsbdrefhMask  = 0x600000
)

// GetUsbdrefh Controls single-end input threshold vrefh, 1.76 V to 2 V with step of 80 mV, stored in eFuse.
func (r *RegisterRdrepeatdata0Type) GetUsbdrefh() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldUsbdrefhMask) >> RegisterRdrepeatdata0FieldUsbdrefhShift)
}

const (
	RegisterRdrepeatdata0FieldUsbdreflShift = 23
	RegisterRdrepeatdata0FieldUsbdreflMask  = 0x1800000
)

// GetUsbdrefl Controls single-end input threshold vrefl, 0.8 V to 1.04 V with step of 80 mV, stored in eFuse.
func (r *RegisterRdrepeatdata0Type) GetUsbdrefl() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldUsbdreflMask) >> RegisterRdrepeatdata0FieldUsbdreflShift)
}

const (
	RegisterRdrepeatdata0FieldUsbexchgpinsShift = 25
	RegisterRdrepeatdata0FieldUsbexchgpinsMask  = 0x2000000
)

// GetUsbexchgpins Set this bit to exchange USB D+ and D- pins.
func (r *RegisterRdrepeatdata0Type) GetUsbexchgpins() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldUsbexchgpinsMask) != 0
}

const (
	RegisterRdrepeatdata0FieldExtphyenableShift = 26
	RegisterRdrepeatdata0FieldExtphyenableMask  = 0x4000000
)

// GetExtphyenable Set this bit to enable external PHY.
func (r *RegisterRdrepeatdata0Type) GetExtphyenable() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldExtphyenableMask) != 0
}

const (
	RegisterRdrepeatdata0FieldBtlcgpioenableShift = 27
	RegisterRdrepeatdata0FieldBtlcgpioenableMask  = 0x18000000
)

// GetBtlcgpioenable Bluetooth GPIO signal output security level control.
func (r *RegisterRdrepeatdata0Type) GetBtlcgpioenable() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata0FieldBtlcgpioenableMask) >> RegisterRdrepeatdata0FieldBtlcgpioenableShift)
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

// RegisterRdrepeatdata1Type BLOCK0 data register 2.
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

// GetVddspixpd SPI regulator power up signal.
func (r *RegisterRdrepeatdata1Type) GetVddspixpd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldVddspixpdMask) != 0
}

const (
	RegisterRdrepeatdata1FieldVddspitiehShift = 5
	RegisterRdrepeatdata1FieldVddspitiehMask  = 0x20
)

// GetVddspitieh SPI regulator output is short connected to VDD3P3_RTC_IO.
func (r *RegisterRdrepeatdata1Type) GetVddspitieh() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldVddspitiehMask) != 0
}

const (
	RegisterRdrepeatdata1FieldVddspiforceShift = 6
	RegisterRdrepeatdata1FieldVddspiforceMask  = 0x40
)

// GetVddspiforce Set this bit and force to use the configuration of eFuse to configure VDD_SPI.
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

// GetVddspiinit Adds resistor from LDO output to ground. 0: no resistance 1: 6 K 2: 4 K 3: 2 K.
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

// GetWdtdelaysel Selects RTC watchdog timeout threshold, in unit of slow clock cycle. 0: 40000. 1: 80000. 2: 160000. 3:320000.
func (r *RegisterRdrepeatdata1Type) GetWdtdelaysel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldWdtdelayselMask) >> RegisterRdrepeatdata1FieldWdtdelayselShift)
}

const (
	RegisterRdrepeatdata1FieldSpibootcryptcntShift = 18
	RegisterRdrepeatdata1FieldSpibootcryptcntMask  = 0x1c0000
)

// GetSpibootcryptcnt Set this bit to enable SPI boot encrypt/decrypt. Odd number of 1: enable. even number of 1: disable.
func (r *RegisterRdrepeatdata1Type) GetSpibootcryptcnt() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldSpibootcryptcntMask) >> RegisterRdrepeatdata1FieldSpibootcryptcntShift)
}

const (
	RegisterRdrepeatdata1FieldSecurebootkeyrevoke0Shift = 21
	RegisterRdrepeatdata1FieldSecurebootkeyrevoke0Mask  = 0x200000
)

// GetSecurebootkeyrevoke0 Set this bit to enable revoking first secure boot key.
func (r *RegisterRdrepeatdata1Type) GetSecurebootkeyrevoke0() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldSecurebootkeyrevoke0Mask) != 0
}

const (
	RegisterRdrepeatdata1FieldSecurebootkeyrevoke1Shift = 22
	RegisterRdrepeatdata1FieldSecurebootkeyrevoke1Mask  = 0x400000
)

// GetSecurebootkeyrevoke1 Set this bit to enable revoking second secure boot key.
func (r *RegisterRdrepeatdata1Type) GetSecurebootkeyrevoke1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldSecurebootkeyrevoke1Mask) != 0
}

const (
	RegisterRdrepeatdata1FieldSecurebootkeyrevoke2Shift = 23
	RegisterRdrepeatdata1FieldSecurebootkeyrevoke2Mask  = 0x800000
)

// GetSecurebootkeyrevoke2 Set this bit to enable revoking third secure boot key.
func (r *RegisterRdrepeatdata1Type) GetSecurebootkeyrevoke2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldSecurebootkeyrevoke2Mask) != 0
}

const (
	RegisterRdrepeatdata1FieldKeypurpose0Shift = 24
	RegisterRdrepeatdata1FieldKeypurpose0Mask  = 0xf000000
)

// GetKeypurpose0 Purpose of Key0.
func (r *RegisterRdrepeatdata1Type) GetKeypurpose0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldKeypurpose0Mask) >> RegisterRdrepeatdata1FieldKeypurpose0Shift)
}

const (
	RegisterRdrepeatdata1FieldKeypurpose1Shift = 28
	RegisterRdrepeatdata1FieldKeypurpose1Mask  = 0xf0000000
)

// GetKeypurpose1 Purpose of Key1.
func (r *RegisterRdrepeatdata1Type) GetKeypurpose1() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata1FieldKeypurpose1Mask) >> RegisterRdrepeatdata1FieldKeypurpose1Shift)
}

// RegisterRdrepeatdata2Type BLOCK0 data register 3.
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

// GetKeypurpose2 Purpose of Key2.
func (r *RegisterRdrepeatdata2Type) GetKeypurpose2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldKeypurpose2Mask) >> RegisterRdrepeatdata2FieldKeypurpose2Shift)
}

const (
	RegisterRdrepeatdata2FieldKeypurpose3Shift = 4
	RegisterRdrepeatdata2FieldKeypurpose3Mask  = 0xf0
)

// GetKeypurpose3 Purpose of Key3.
func (r *RegisterRdrepeatdata2Type) GetKeypurpose3() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldKeypurpose3Mask) >> RegisterRdrepeatdata2FieldKeypurpose3Shift)
}

const (
	RegisterRdrepeatdata2FieldKeypurpose4Shift = 8
	RegisterRdrepeatdata2FieldKeypurpose4Mask  = 0xf00
)

// GetKeypurpose4 Purpose of Key4.
func (r *RegisterRdrepeatdata2Type) GetKeypurpose4() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldKeypurpose4Mask) >> RegisterRdrepeatdata2FieldKeypurpose4Shift)
}

const (
	RegisterRdrepeatdata2FieldKeypurpose5Shift = 12
	RegisterRdrepeatdata2FieldKeypurpose5Mask  = 0xf000
)

// GetKeypurpose5 Purpose of Key5.
func (r *RegisterRdrepeatdata2Type) GetKeypurpose5() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldKeypurpose5Mask) >> RegisterRdrepeatdata2FieldKeypurpose5Shift)
}

const (
	RegisterRdrepeatdata2FieldRpt4reserved0Shift = 16
	RegisterRdrepeatdata2FieldRpt4reserved0Mask  = 0xf0000
)

// GetRpt4reserved0 Reserved (used for four backups method).
func (r *RegisterRdrepeatdata2Type) GetRpt4reserved0() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldRpt4reserved0Mask) >> RegisterRdrepeatdata2FieldRpt4reserved0Shift)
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

// GetSecurebootaggressiverevoke Set this bit to enable revoking aggressive secure boot.
func (r *RegisterRdrepeatdata2Type) GetSecurebootaggressiverevoke() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldSecurebootaggressiverevokeMask) != 0
}

const (
	RegisterRdrepeatdata2FieldDisusbjtagShift = 22
	RegisterRdrepeatdata2FieldDisusbjtagMask  = 0x400000
)

// GetDisusbjtag Set this bit to disable function of usb switch to jtag in module of usb device.
func (r *RegisterRdrepeatdata2Type) GetDisusbjtag() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldDisusbjtagMask) != 0
}

const (
	RegisterRdrepeatdata2FieldDisusbdeviceShift = 23
	RegisterRdrepeatdata2FieldDisusbdeviceMask  = 0x800000
)

// GetDisusbdevice Set this bit to disable usb device.
func (r *RegisterRdrepeatdata2Type) GetDisusbdevice() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldDisusbdeviceMask) != 0
}

const (
	RegisterRdrepeatdata2FieldStrapjtagselShift = 24
	RegisterRdrepeatdata2FieldStrapjtagselMask  = 0x1000000
)

// GetStrapjtagsel Set this bit to enable selection between usb_to_jtag and pad_to_jtag through strapping gpio10 when both reg_dis_usb_jtag and reg_dis_pad_jtag are equal to 0.
func (r *RegisterRdrepeatdata2Type) GetStrapjtagsel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldStrapjtagselMask) != 0
}

const (
	RegisterRdrepeatdata2FieldUsbphyselShift = 25
	RegisterRdrepeatdata2FieldUsbphyselMask  = 0x2000000
)

// GetUsbphysel This bit is used to switch internal PHY and external PHY for USB OTG and USB Device. 0: internal PHY is assigned to USB Device while external PHY is assigned to USB OTG. 1: internal PHY is assigned to USB OTG while external PHY is assigned to USB Device.
func (r *RegisterRdrepeatdata2Type) GetUsbphysel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldUsbphyselMask) != 0
}

const (
	RegisterRdrepeatdata2FieldPowerglitchdsenseShift = 26
	RegisterRdrepeatdata2FieldPowerglitchdsenseMask  = 0xc000000
)

// GetPowerglitchdsense Sample delay configuration of power glitch.
func (r *RegisterRdrepeatdata2Type) GetPowerglitchdsense() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldPowerglitchdsenseMask) >> RegisterRdrepeatdata2FieldPowerglitchdsenseShift)
}

const (
	RegisterRdrepeatdata2FieldFlashtpuwShift = 28
	RegisterRdrepeatdata2FieldFlashtpuwMask  = 0xf0000000
)

// GetFlashtpuw Configures flash waiting time after power-up, in unit of ms. If the value is less than 15, the waiting time is the configurable value. Otherwise, the waiting time is twice the configurable value.
func (r *RegisterRdrepeatdata2Type) GetFlashtpuw() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata2FieldFlashtpuwMask) >> RegisterRdrepeatdata2FieldFlashtpuwShift)
}

// RegisterRdrepeatdata3Type BLOCK0 data register 4.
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

// GetDisdownloadmode Set this bit to disable download mode (boot_mode[3:0] = 0, 1, 2, 3, 6, 7).
func (r *RegisterRdrepeatdata3Type) GetDisdownloadmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldDisdownloadmodeMask) != 0
}

const (
	RegisterRdrepeatdata3FieldDislegacyspibootShift = 1
	RegisterRdrepeatdata3FieldDislegacyspibootMask  = 0x2
)

// GetDislegacyspiboot Set this bit to disable Legacy SPI boot mode (boot_mode[3:0] = 4).
func (r *RegisterRdrepeatdata3Type) GetDislegacyspiboot() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldDislegacyspibootMask) != 0
}

const (
	RegisterRdrepeatdata3FieldUartprintchannelShift = 2
	RegisterRdrepeatdata3FieldUartprintchannelMask  = 0x4
)

// GetUartprintchannel Selectes the default UART print channel. 0: UART0. 1: UART1.
func (r *RegisterRdrepeatdata3Type) GetUartprintchannel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldUartprintchannelMask) != 0
}

const (
	RegisterRdrepeatdata3FieldFlasheccmodeShift = 3
	RegisterRdrepeatdata3FieldFlasheccmodeMask  = 0x8
)

// GetFlasheccmode Set ECC mode in ROM, 0: ROM would Enable Flash ECC 16to18 byte mode. 1:ROM would use 16to17 byte mode.
func (r *RegisterRdrepeatdata3Type) GetFlasheccmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldFlasheccmodeMask) != 0
}

const (
	RegisterRdrepeatdata3FieldDisusbdownloadmodeShift = 4
	RegisterRdrepeatdata3FieldDisusbdownloadmodeMask  = 0x10
)

// GetDisusbdownloadmode Set this bit to disable UART download mode through USB.
func (r *RegisterRdrepeatdata3Type) GetDisusbdownloadmode() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldDisusbdownloadmodeMask) != 0
}

const (
	RegisterRdrepeatdata3FieldEnablesecuritydownloadShift = 5
	RegisterRdrepeatdata3FieldEnablesecuritydownloadMask  = 0x20
)

// GetEnablesecuritydownload Set this bit to enable secure UART download mode.
func (r *RegisterRdrepeatdata3Type) GetEnablesecuritydownload() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldEnablesecuritydownloadMask) != 0
}

const (
	RegisterRdrepeatdata3FieldUartprintcontrolShift = 6
	RegisterRdrepeatdata3FieldUartprintcontrolMask  = 0xc0
)

// GetUartprintcontrol Set the default UARTboot message output mode. 00: Enabled. 01: Enabled when GPIO8 is low at reset. 10: Enabled when GPIO8 is high at reset. 11:disabled.
func (r *RegisterRdrepeatdata3Type) GetUartprintcontrol() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldUartprintcontrolMask) >> RegisterRdrepeatdata3FieldUartprintcontrolShift)
}

const (
	RegisterRdrepeatdata3FieldPinpowerselectionShift = 8
	RegisterRdrepeatdata3FieldPinpowerselectionMask  = 0x100
)

// GetPinpowerselection GPIO33-GPIO37 power supply selection in ROM code. 0: VDD3P3_CPU. 1: VDD_SPI.
func (r *RegisterRdrepeatdata3Type) GetPinpowerselection() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldPinpowerselectionMask) != 0
}

const (
	RegisterRdrepeatdata3FieldFlashtypeShift = 9
	RegisterRdrepeatdata3FieldFlashtypeMask  = 0x200
)

// GetFlashtype Set the maximum lines of SPI flash. 0: four lines. 1: eight lines.
func (r *RegisterRdrepeatdata3Type) GetFlashtype() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldFlashtypeMask) != 0
}

const (
	RegisterRdrepeatdata3FieldFlashpagesizeShift = 10
	RegisterRdrepeatdata3FieldFlashpagesizeMask  = 0xc00
)

// GetFlashpagesize Set Flash page size.
func (r *RegisterRdrepeatdata3Type) GetFlashpagesize() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldFlashpagesizeMask) >> RegisterRdrepeatdata3FieldFlashpagesizeShift)
}

const (
	RegisterRdrepeatdata3FieldFlasheccenShift = 12
	RegisterRdrepeatdata3FieldFlasheccenMask  = 0x1000
)

// GetFlasheccen Set 1 to enable ECC for flash boot.
func (r *RegisterRdrepeatdata3Type) GetFlasheccen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldFlasheccenMask) != 0
}

const (
	RegisterRdrepeatdata3FieldForcesendresumeShift = 13
	RegisterRdrepeatdata3FieldForcesendresumeMask  = 0x2000
)

// GetForcesendresume Set this bit to force ROM code to send a resume command during SPI boot.
func (r *RegisterRdrepeatdata3Type) GetForcesendresume() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldForcesendresumeMask) != 0
}

const (
	RegisterRdrepeatdata3FieldSecureversionShift = 14
	RegisterRdrepeatdata3FieldSecureversionMask  = 0x3fffc000
)

// GetSecureversion Secure version (used by ESP-IDF anti-rollback feature).
func (r *RegisterRdrepeatdata3Type) GetSecureversion() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldSecureversionMask) >> RegisterRdrepeatdata3FieldSecureversionShift)
}

const (
	RegisterRdrepeatdata3FieldPowerglitchenShift = 30
	RegisterRdrepeatdata3FieldPowerglitchenMask  = 0x40000000
)

// GetPowerglitchen Set this bit to enable power glitch function.
func (r *RegisterRdrepeatdata3Type) GetPowerglitchen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldPowerglitchenMask) != 0
}

const (
	RegisterRdrepeatdata3FieldRpt4reserved1Shift = 31
	RegisterRdrepeatdata3FieldRpt4reserved1Mask  = 0x80000000
)

// GetRpt4reserved1 Reserved (used for four backups method).
func (r *RegisterRdrepeatdata3Type) GetRpt4reserved1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata3FieldRpt4reserved1Mask) != 0
}

// RegisterRdrepeatdata4Type BLOCK0 data register 5.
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
	RegisterRdrepeatdata4FieldRpt4reserved2Shift = 0
	RegisterRdrepeatdata4FieldRpt4reserved2Mask  = 0xffffff
)

// GetRpt4reserved2 Reserved (used for four backups method).
func (r *RegisterRdrepeatdata4Type) GetRpt4reserved2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeatdata4FieldRpt4reserved2Mask) >> RegisterRdrepeatdata4FieldRpt4reserved2Shift)
}

// RegisterRdmacspisys0Type BLOCK1 data register 0.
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

// RegisterRdmacspisys1Type BLOCK1 data register 1.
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

// RegisterRdmacspisys2Type BLOCK1 data register 2.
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

// RegisterRdmacspisys3Type BLOCK1 data register 3.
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

// GetSysdatapart00 Stores the fist 14 bits of the zeroth part of system data.
func (r *RegisterRdmacspisys3Type) GetSysdatapart00() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRdmacspisys3FieldSysdatapart00Mask) >> RegisterRdmacspisys3FieldSysdatapart00Shift)
}

// RegisterRdmacspisys4Type BLOCK1 data register 4.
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

// GetSysdatapart01 Stores the fist 32 bits of the zeroth part of system data.
func (r *RegisterRdmacspisys4Type) GetSysdatapart01() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdmacspisys4FieldSysdatapart01Mask) >> RegisterRdmacspisys4FieldSysdatapart01Shift)
}

// RegisterRdmacspisys5Type BLOCK1 data register 5.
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

// GetSysdatapart02 Stores the second 32 bits of the zeroth part of system data.
func (r *RegisterRdmacspisys5Type) GetSysdatapart02() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdmacspisys5FieldSysdatapart02Mask) >> RegisterRdmacspisys5FieldSysdatapart02Shift)
}

// RegisterRdsyspart1data0Type Register 0 of BLOCK2 (system).
type RegisterRdsyspart1data0Type uint32

func (r *RegisterRdsyspart1data0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsyspart1data0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsyspart1data0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsyspart1data0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsyspart1data0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsyspart1data0FieldSysdatapart10Shift = 0
	RegisterRdsyspart1data0FieldSysdatapart10Mask  = 0xffffffff
)

// GetSysdatapart10 Stores the zeroth 32 bits of the first part of system data.
func (r *RegisterRdsyspart1data0Type) GetSysdatapart10() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsyspart1data0FieldSysdatapart10Mask) >> RegisterRdsyspart1data0FieldSysdatapart10Shift)
}

// RegisterRdsyspart1data1Type Register 1 of BLOCK2 (system).
type RegisterRdsyspart1data1Type uint32

func (r *RegisterRdsyspart1data1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsyspart1data1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsyspart1data1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsyspart1data1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsyspart1data1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsyspart1data1FieldSysdatapart11Shift = 0
	RegisterRdsyspart1data1FieldSysdatapart11Mask  = 0xffffffff
)

// GetSysdatapart11 Stores the first 32 bits of the first part of system data.
func (r *RegisterRdsyspart1data1Type) GetSysdatapart11() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsyspart1data1FieldSysdatapart11Mask) >> RegisterRdsyspart1data1FieldSysdatapart11Shift)
}

// RegisterRdsyspart1data2Type Register 2 of BLOCK2 (system).
type RegisterRdsyspart1data2Type uint32

func (r *RegisterRdsyspart1data2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsyspart1data2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsyspart1data2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsyspart1data2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsyspart1data2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsyspart1data2FieldSysdatapart12Shift = 0
	RegisterRdsyspart1data2FieldSysdatapart12Mask  = 0xffffffff
)

// GetSysdatapart12 Stores the second 32 bits of the first part of system data.
func (r *RegisterRdsyspart1data2Type) GetSysdatapart12() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsyspart1data2FieldSysdatapart12Mask) >> RegisterRdsyspart1data2FieldSysdatapart12Shift)
}

// RegisterRdsyspart1data3Type Register 3 of BLOCK2 (system).
type RegisterRdsyspart1data3Type uint32

func (r *RegisterRdsyspart1data3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsyspart1data3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsyspart1data3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsyspart1data3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsyspart1data3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsyspart1data3FieldSysdatapart13Shift = 0
	RegisterRdsyspart1data3FieldSysdatapart13Mask  = 0xffffffff
)

// GetSysdatapart13 Stores the third 32 bits of the first part of system data.
func (r *RegisterRdsyspart1data3Type) GetSysdatapart13() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsyspart1data3FieldSysdatapart13Mask) >> RegisterRdsyspart1data3FieldSysdatapart13Shift)
}

// RegisterRdsyspart1data4Type Register 4 of BLOCK2 (system).
type RegisterRdsyspart1data4Type uint32

func (r *RegisterRdsyspart1data4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsyspart1data4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsyspart1data4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsyspart1data4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsyspart1data4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsyspart1data4FieldSysdatapart14Shift = 0
	RegisterRdsyspart1data4FieldSysdatapart14Mask  = 0xffffffff
)

// GetSysdatapart14 Stores the fourth 32 bits of the first part of system data.
func (r *RegisterRdsyspart1data4Type) GetSysdatapart14() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsyspart1data4FieldSysdatapart14Mask) >> RegisterRdsyspart1data4FieldSysdatapart14Shift)
}

// RegisterRdsyspart1data5Type Register 5 of BLOCK2 (system).
type RegisterRdsyspart1data5Type uint32

func (r *RegisterRdsyspart1data5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsyspart1data5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsyspart1data5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsyspart1data5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsyspart1data5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsyspart1data5FieldSysdatapart15Shift = 0
	RegisterRdsyspart1data5FieldSysdatapart15Mask  = 0xffffffff
)

// GetSysdatapart15 Stores the fifth 32 bits of the first part of system data.
func (r *RegisterRdsyspart1data5Type) GetSysdatapart15() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsyspart1data5FieldSysdatapart15Mask) >> RegisterRdsyspart1data5FieldSysdatapart15Shift)
}

// RegisterRdsyspart1data6Type Register 6 of BLOCK2 (system).
type RegisterRdsyspart1data6Type uint32

func (r *RegisterRdsyspart1data6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsyspart1data6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsyspart1data6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsyspart1data6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsyspart1data6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsyspart1data6FieldSysdatapart16Shift = 0
	RegisterRdsyspart1data6FieldSysdatapart16Mask  = 0xffffffff
)

// GetSysdatapart16 Stores the sixth 32 bits of the first part of system data.
func (r *RegisterRdsyspart1data6Type) GetSysdatapart16() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsyspart1data6FieldSysdatapart16Mask) >> RegisterRdsyspart1data6FieldSysdatapart16Shift)
}

// RegisterRdsyspart1data7Type Register 7 of BLOCK2 (system).
type RegisterRdsyspart1data7Type uint32

func (r *RegisterRdsyspart1data7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsyspart1data7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsyspart1data7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsyspart1data7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsyspart1data7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsyspart1data7FieldSysdatapart17Shift = 0
	RegisterRdsyspart1data7FieldSysdatapart17Mask  = 0xffffffff
)

// GetSysdatapart17 Stores the seventh 32 bits of the first part of system data.
func (r *RegisterRdsyspart1data7Type) GetSysdatapart17() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsyspart1data7FieldSysdatapart17Mask) >> RegisterRdsyspart1data7FieldSysdatapart17Shift)
}

// RegisterRdusrdata0Type Register 0 of BLOCK3 (user).
type RegisterRdusrdata0Type uint32

func (r *RegisterRdusrdata0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdusrdata0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdusrdata0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdusrdata0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdusrdata0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdusrdata0FieldUsrdata0Shift = 0
	RegisterRdusrdata0FieldUsrdata0Mask  = 0xffffffff
)

// GetUsrdata0 Stores the zeroth 32 bits of BLOCK3 (user).
func (r *RegisterRdusrdata0Type) GetUsrdata0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdusrdata0FieldUsrdata0Mask) >> RegisterRdusrdata0FieldUsrdata0Shift)
}

// RegisterRdusrdata1Type Register 1 of BLOCK3 (user).
type RegisterRdusrdata1Type uint32

func (r *RegisterRdusrdata1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdusrdata1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdusrdata1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdusrdata1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdusrdata1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdusrdata1FieldUsrdata1Shift = 0
	RegisterRdusrdata1FieldUsrdata1Mask  = 0xffffffff
)

// GetUsrdata1 Stores the first 32 bits of BLOCK3 (user).
func (r *RegisterRdusrdata1Type) GetUsrdata1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdusrdata1FieldUsrdata1Mask) >> RegisterRdusrdata1FieldUsrdata1Shift)
}

// RegisterRdusrdata2Type Register 2 of BLOCK3 (user).
type RegisterRdusrdata2Type uint32

func (r *RegisterRdusrdata2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdusrdata2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdusrdata2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdusrdata2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdusrdata2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdusrdata2FieldUsrdata2Shift = 0
	RegisterRdusrdata2FieldUsrdata2Mask  = 0xffffffff
)

// GetUsrdata2 Stores the second 32 bits of BLOCK3 (user).
func (r *RegisterRdusrdata2Type) GetUsrdata2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdusrdata2FieldUsrdata2Mask) >> RegisterRdusrdata2FieldUsrdata2Shift)
}

// RegisterRdusrdata3Type Register 3 of BLOCK3 (user).
type RegisterRdusrdata3Type uint32

func (r *RegisterRdusrdata3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdusrdata3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdusrdata3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdusrdata3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdusrdata3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdusrdata3FieldUsrdata3Shift = 0
	RegisterRdusrdata3FieldUsrdata3Mask  = 0xffffffff
)

// GetUsrdata3 Stores the third 32 bits of BLOCK3 (user).
func (r *RegisterRdusrdata3Type) GetUsrdata3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdusrdata3FieldUsrdata3Mask) >> RegisterRdusrdata3FieldUsrdata3Shift)
}

// RegisterRdusrdata4Type Register 4 of BLOCK3 (user).
type RegisterRdusrdata4Type uint32

func (r *RegisterRdusrdata4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdusrdata4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdusrdata4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdusrdata4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdusrdata4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdusrdata4FieldUsrdata4Shift = 0
	RegisterRdusrdata4FieldUsrdata4Mask  = 0xffffffff
)

// GetUsrdata4 Stores the fourth 32 bits of BLOCK3 (user).
func (r *RegisterRdusrdata4Type) GetUsrdata4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdusrdata4FieldUsrdata4Mask) >> RegisterRdusrdata4FieldUsrdata4Shift)
}

// RegisterRdusrdata5Type Register 5 of BLOCK3 (user).
type RegisterRdusrdata5Type uint32

func (r *RegisterRdusrdata5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdusrdata5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdusrdata5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdusrdata5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdusrdata5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdusrdata5FieldUsrdata5Shift = 0
	RegisterRdusrdata5FieldUsrdata5Mask  = 0xffffffff
)

// GetUsrdata5 Stores the fifth 32 bits of BLOCK3 (user).
func (r *RegisterRdusrdata5Type) GetUsrdata5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdusrdata5FieldUsrdata5Mask) >> RegisterRdusrdata5FieldUsrdata5Shift)
}

// RegisterRdusrdata6Type Register 6 of BLOCK3 (user).
type RegisterRdusrdata6Type uint32

func (r *RegisterRdusrdata6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdusrdata6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdusrdata6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdusrdata6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdusrdata6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdusrdata6FieldUsrdata6Shift = 0
	RegisterRdusrdata6FieldUsrdata6Mask  = 0xffffffff
)

// GetUsrdata6 Stores the sixth 32 bits of BLOCK3 (user).
func (r *RegisterRdusrdata6Type) GetUsrdata6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdusrdata6FieldUsrdata6Mask) >> RegisterRdusrdata6FieldUsrdata6Shift)
}

// RegisterRdusrdata7Type Register 7 of BLOCK3 (user).
type RegisterRdusrdata7Type uint32

func (r *RegisterRdusrdata7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdusrdata7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdusrdata7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdusrdata7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdusrdata7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdusrdata7FieldUsrdata7Shift = 0
	RegisterRdusrdata7FieldUsrdata7Mask  = 0xffffffff
)

// GetUsrdata7 Stores the seventh 32 bits of BLOCK3 (user).
func (r *RegisterRdusrdata7Type) GetUsrdata7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdusrdata7FieldUsrdata7Mask) >> RegisterRdusrdata7FieldUsrdata7Shift)
}

// RegisterRdkey0data0Type Register 0 of BLOCK4 (KEY0).
type RegisterRdkey0data0Type uint32

func (r *RegisterRdkey0data0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey0data0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey0data0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey0data0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey0data0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey0data0FieldKey0data0Shift = 0
	RegisterRdkey0data0FieldKey0data0Mask  = 0xffffffff
)

// GetKey0data0 Stores the zeroth 32 bits of KEY0.
func (r *RegisterRdkey0data0Type) GetKey0data0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey0data0FieldKey0data0Mask) >> RegisterRdkey0data0FieldKey0data0Shift)
}

// RegisterRdkey0data1Type Register 1 of BLOCK4 (KEY0).
type RegisterRdkey0data1Type uint32

func (r *RegisterRdkey0data1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey0data1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey0data1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey0data1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey0data1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey0data1FieldKey0data1Shift = 0
	RegisterRdkey0data1FieldKey0data1Mask  = 0xffffffff
)

// GetKey0data1 Stores the first 32 bits of KEY0.
func (r *RegisterRdkey0data1Type) GetKey0data1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey0data1FieldKey0data1Mask) >> RegisterRdkey0data1FieldKey0data1Shift)
}

// RegisterRdkey0data2Type Register 2 of BLOCK4 (KEY0).
type RegisterRdkey0data2Type uint32

func (r *RegisterRdkey0data2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey0data2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey0data2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey0data2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey0data2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey0data2FieldKey0data2Shift = 0
	RegisterRdkey0data2FieldKey0data2Mask  = 0xffffffff
)

// GetKey0data2 Stores the second 32 bits of KEY0.
func (r *RegisterRdkey0data2Type) GetKey0data2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey0data2FieldKey0data2Mask) >> RegisterRdkey0data2FieldKey0data2Shift)
}

// RegisterRdkey0data3Type Register 3 of BLOCK4 (KEY0).
type RegisterRdkey0data3Type uint32

func (r *RegisterRdkey0data3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey0data3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey0data3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey0data3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey0data3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey0data3FieldKey0data3Shift = 0
	RegisterRdkey0data3FieldKey0data3Mask  = 0xffffffff
)

// GetKey0data3 Stores the third 32 bits of KEY0.
func (r *RegisterRdkey0data3Type) GetKey0data3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey0data3FieldKey0data3Mask) >> RegisterRdkey0data3FieldKey0data3Shift)
}

// RegisterRdkey0data4Type Register 4 of BLOCK4 (KEY0).
type RegisterRdkey0data4Type uint32

func (r *RegisterRdkey0data4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey0data4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey0data4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey0data4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey0data4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey0data4FieldKey0data4Shift = 0
	RegisterRdkey0data4FieldKey0data4Mask  = 0xffffffff
)

// GetKey0data4 Stores the fourth 32 bits of KEY0.
func (r *RegisterRdkey0data4Type) GetKey0data4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey0data4FieldKey0data4Mask) >> RegisterRdkey0data4FieldKey0data4Shift)
}

// RegisterRdkey0data5Type Register 5 of BLOCK4 (KEY0).
type RegisterRdkey0data5Type uint32

func (r *RegisterRdkey0data5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey0data5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey0data5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey0data5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey0data5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey0data5FieldKey0data5Shift = 0
	RegisterRdkey0data5FieldKey0data5Mask  = 0xffffffff
)

// GetKey0data5 Stores the fifth 32 bits of KEY0.
func (r *RegisterRdkey0data5Type) GetKey0data5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey0data5FieldKey0data5Mask) >> RegisterRdkey0data5FieldKey0data5Shift)
}

// RegisterRdkey0data6Type Register 6 of BLOCK4 (KEY0).
type RegisterRdkey0data6Type uint32

func (r *RegisterRdkey0data6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey0data6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey0data6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey0data6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey0data6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey0data6FieldKey0data6Shift = 0
	RegisterRdkey0data6FieldKey0data6Mask  = 0xffffffff
)

// GetKey0data6 Stores the sixth 32 bits of KEY0.
func (r *RegisterRdkey0data6Type) GetKey0data6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey0data6FieldKey0data6Mask) >> RegisterRdkey0data6FieldKey0data6Shift)
}

// RegisterRdkey0data7Type Register 7 of BLOCK4 (KEY0).
type RegisterRdkey0data7Type uint32

func (r *RegisterRdkey0data7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey0data7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey0data7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey0data7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey0data7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey0data7FieldKey0data7Shift = 0
	RegisterRdkey0data7FieldKey0data7Mask  = 0xffffffff
)

// GetKey0data7 Stores the seventh 32 bits of KEY0.
func (r *RegisterRdkey0data7Type) GetKey0data7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey0data7FieldKey0data7Mask) >> RegisterRdkey0data7FieldKey0data7Shift)
}

// RegisterRdkey1data0Type Register 0 of BLOCK5 (KEY1).
type RegisterRdkey1data0Type uint32

func (r *RegisterRdkey1data0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey1data0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey1data0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey1data0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey1data0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey1data0FieldKey1data0Shift = 0
	RegisterRdkey1data0FieldKey1data0Mask  = 0xffffffff
)

// GetKey1data0 Stores the zeroth 32 bits of KEY1.
func (r *RegisterRdkey1data0Type) GetKey1data0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey1data0FieldKey1data0Mask) >> RegisterRdkey1data0FieldKey1data0Shift)
}

// RegisterRdkey1data1Type Register 1 of BLOCK5 (KEY1).
type RegisterRdkey1data1Type uint32

func (r *RegisterRdkey1data1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey1data1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey1data1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey1data1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey1data1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey1data1FieldKey1data1Shift = 0
	RegisterRdkey1data1FieldKey1data1Mask  = 0xffffffff
)

// GetKey1data1 Stores the first 32 bits of KEY1.
func (r *RegisterRdkey1data1Type) GetKey1data1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey1data1FieldKey1data1Mask) >> RegisterRdkey1data1FieldKey1data1Shift)
}

// RegisterRdkey1data2Type Register 2 of BLOCK5 (KEY1).
type RegisterRdkey1data2Type uint32

func (r *RegisterRdkey1data2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey1data2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey1data2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey1data2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey1data2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey1data2FieldKey1data2Shift = 0
	RegisterRdkey1data2FieldKey1data2Mask  = 0xffffffff
)

// GetKey1data2 Stores the second 32 bits of KEY1.
func (r *RegisterRdkey1data2Type) GetKey1data2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey1data2FieldKey1data2Mask) >> RegisterRdkey1data2FieldKey1data2Shift)
}

// RegisterRdkey1data3Type Register 3 of BLOCK5 (KEY1).
type RegisterRdkey1data3Type uint32

func (r *RegisterRdkey1data3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey1data3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey1data3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey1data3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey1data3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey1data3FieldKey1data3Shift = 0
	RegisterRdkey1data3FieldKey1data3Mask  = 0xffffffff
)

// GetKey1data3 Stores the third 32 bits of KEY1.
func (r *RegisterRdkey1data3Type) GetKey1data3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey1data3FieldKey1data3Mask) >> RegisterRdkey1data3FieldKey1data3Shift)
}

// RegisterRdkey1data4Type Register 4 of BLOCK5 (KEY1).
type RegisterRdkey1data4Type uint32

func (r *RegisterRdkey1data4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey1data4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey1data4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey1data4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey1data4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey1data4FieldKey1data4Shift = 0
	RegisterRdkey1data4FieldKey1data4Mask  = 0xffffffff
)

// GetKey1data4 Stores the fourth 32 bits of KEY1.
func (r *RegisterRdkey1data4Type) GetKey1data4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey1data4FieldKey1data4Mask) >> RegisterRdkey1data4FieldKey1data4Shift)
}

// RegisterRdkey1data5Type Register 5 of BLOCK5 (KEY1).
type RegisterRdkey1data5Type uint32

func (r *RegisterRdkey1data5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey1data5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey1data5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey1data5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey1data5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey1data5FieldKey1data5Shift = 0
	RegisterRdkey1data5FieldKey1data5Mask  = 0xffffffff
)

// GetKey1data5 Stores the fifth 32 bits of KEY1.
func (r *RegisterRdkey1data5Type) GetKey1data5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey1data5FieldKey1data5Mask) >> RegisterRdkey1data5FieldKey1data5Shift)
}

// RegisterRdkey1data6Type Register 6 of BLOCK5 (KEY1).
type RegisterRdkey1data6Type uint32

func (r *RegisterRdkey1data6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey1data6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey1data6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey1data6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey1data6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey1data6FieldKey1data6Shift = 0
	RegisterRdkey1data6FieldKey1data6Mask  = 0xffffffff
)

// GetKey1data6 Stores the sixth 32 bits of KEY1.
func (r *RegisterRdkey1data6Type) GetKey1data6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey1data6FieldKey1data6Mask) >> RegisterRdkey1data6FieldKey1data6Shift)
}

// RegisterRdkey1data7Type Register 7 of BLOCK5 (KEY1).
type RegisterRdkey1data7Type uint32

func (r *RegisterRdkey1data7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey1data7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey1data7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey1data7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey1data7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey1data7FieldKey1data7Shift = 0
	RegisterRdkey1data7FieldKey1data7Mask  = 0xffffffff
)

// GetKey1data7 Stores the seventh 32 bits of KEY1.
func (r *RegisterRdkey1data7Type) GetKey1data7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey1data7FieldKey1data7Mask) >> RegisterRdkey1data7FieldKey1data7Shift)
}

// RegisterRdkey2data0Type Register 0 of BLOCK6 (KEY2).
type RegisterRdkey2data0Type uint32

func (r *RegisterRdkey2data0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey2data0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey2data0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey2data0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey2data0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey2data0FieldKey2data0Shift = 0
	RegisterRdkey2data0FieldKey2data0Mask  = 0xffffffff
)

// GetKey2data0 Stores the zeroth 32 bits of KEY2.
func (r *RegisterRdkey2data0Type) GetKey2data0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey2data0FieldKey2data0Mask) >> RegisterRdkey2data0FieldKey2data0Shift)
}

// RegisterRdkey2data1Type Register 1 of BLOCK6 (KEY2).
type RegisterRdkey2data1Type uint32

func (r *RegisterRdkey2data1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey2data1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey2data1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey2data1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey2data1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey2data1FieldKey2data1Shift = 0
	RegisterRdkey2data1FieldKey2data1Mask  = 0xffffffff
)

// GetKey2data1 Stores the first 32 bits of KEY2.
func (r *RegisterRdkey2data1Type) GetKey2data1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey2data1FieldKey2data1Mask) >> RegisterRdkey2data1FieldKey2data1Shift)
}

// RegisterRdkey2data2Type Register 2 of BLOCK6 (KEY2).
type RegisterRdkey2data2Type uint32

func (r *RegisterRdkey2data2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey2data2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey2data2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey2data2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey2data2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey2data2FieldKey2data2Shift = 0
	RegisterRdkey2data2FieldKey2data2Mask  = 0xffffffff
)

// GetKey2data2 Stores the second 32 bits of KEY2.
func (r *RegisterRdkey2data2Type) GetKey2data2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey2data2FieldKey2data2Mask) >> RegisterRdkey2data2FieldKey2data2Shift)
}

// RegisterRdkey2data3Type Register 3 of BLOCK6 (KEY2).
type RegisterRdkey2data3Type uint32

func (r *RegisterRdkey2data3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey2data3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey2data3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey2data3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey2data3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey2data3FieldKey2data3Shift = 0
	RegisterRdkey2data3FieldKey2data3Mask  = 0xffffffff
)

// GetKey2data3 Stores the third 32 bits of KEY2.
func (r *RegisterRdkey2data3Type) GetKey2data3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey2data3FieldKey2data3Mask) >> RegisterRdkey2data3FieldKey2data3Shift)
}

// RegisterRdkey2data4Type Register 4 of BLOCK6 (KEY2).
type RegisterRdkey2data4Type uint32

func (r *RegisterRdkey2data4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey2data4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey2data4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey2data4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey2data4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey2data4FieldKey2data4Shift = 0
	RegisterRdkey2data4FieldKey2data4Mask  = 0xffffffff
)

// GetKey2data4 Stores the fourth 32 bits of KEY2.
func (r *RegisterRdkey2data4Type) GetKey2data4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey2data4FieldKey2data4Mask) >> RegisterRdkey2data4FieldKey2data4Shift)
}

// RegisterRdkey2data5Type Register 5 of BLOCK6 (KEY2).
type RegisterRdkey2data5Type uint32

func (r *RegisterRdkey2data5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey2data5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey2data5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey2data5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey2data5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey2data5FieldKey2data5Shift = 0
	RegisterRdkey2data5FieldKey2data5Mask  = 0xffffffff
)

// GetKey2data5 Stores the fifth 32 bits of KEY2.
func (r *RegisterRdkey2data5Type) GetKey2data5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey2data5FieldKey2data5Mask) >> RegisterRdkey2data5FieldKey2data5Shift)
}

// RegisterRdkey2data6Type Register 6 of BLOCK6 (KEY2).
type RegisterRdkey2data6Type uint32

func (r *RegisterRdkey2data6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey2data6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey2data6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey2data6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey2data6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey2data6FieldKey2data6Shift = 0
	RegisterRdkey2data6FieldKey2data6Mask  = 0xffffffff
)

// GetKey2data6 Stores the sixth 32 bits of KEY2.
func (r *RegisterRdkey2data6Type) GetKey2data6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey2data6FieldKey2data6Mask) >> RegisterRdkey2data6FieldKey2data6Shift)
}

// RegisterRdkey2data7Type Register 7 of BLOCK6 (KEY2).
type RegisterRdkey2data7Type uint32

func (r *RegisterRdkey2data7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey2data7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey2data7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey2data7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey2data7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey2data7FieldKey2data7Shift = 0
	RegisterRdkey2data7FieldKey2data7Mask  = 0xffffffff
)

// GetKey2data7 Stores the seventh 32 bits of KEY2.
func (r *RegisterRdkey2data7Type) GetKey2data7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey2data7FieldKey2data7Mask) >> RegisterRdkey2data7FieldKey2data7Shift)
}

// RegisterRdkey3data0Type Register 0 of BLOCK7 (KEY3).
type RegisterRdkey3data0Type uint32

func (r *RegisterRdkey3data0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey3data0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey3data0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey3data0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey3data0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey3data0FieldKey3data0Shift = 0
	RegisterRdkey3data0FieldKey3data0Mask  = 0xffffffff
)

// GetKey3data0 Stores the zeroth 32 bits of KEY3.
func (r *RegisterRdkey3data0Type) GetKey3data0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey3data0FieldKey3data0Mask) >> RegisterRdkey3data0FieldKey3data0Shift)
}

// RegisterRdkey3data1Type Register 1 of BLOCK7 (KEY3).
type RegisterRdkey3data1Type uint32

func (r *RegisterRdkey3data1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey3data1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey3data1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey3data1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey3data1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey3data1FieldKey3data1Shift = 0
	RegisterRdkey3data1FieldKey3data1Mask  = 0xffffffff
)

// GetKey3data1 Stores the first 32 bits of KEY3.
func (r *RegisterRdkey3data1Type) GetKey3data1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey3data1FieldKey3data1Mask) >> RegisterRdkey3data1FieldKey3data1Shift)
}

// RegisterRdkey3data2Type Register 2 of BLOCK7 (KEY3).
type RegisterRdkey3data2Type uint32

func (r *RegisterRdkey3data2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey3data2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey3data2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey3data2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey3data2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey3data2FieldKey3data2Shift = 0
	RegisterRdkey3data2FieldKey3data2Mask  = 0xffffffff
)

// GetKey3data2 Stores the second 32 bits of KEY3.
func (r *RegisterRdkey3data2Type) GetKey3data2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey3data2FieldKey3data2Mask) >> RegisterRdkey3data2FieldKey3data2Shift)
}

// RegisterRdkey3data3Type Register 3 of BLOCK7 (KEY3).
type RegisterRdkey3data3Type uint32

func (r *RegisterRdkey3data3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey3data3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey3data3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey3data3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey3data3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey3data3FieldKey3data3Shift = 0
	RegisterRdkey3data3FieldKey3data3Mask  = 0xffffffff
)

// GetKey3data3 Stores the third 32 bits of KEY3.
func (r *RegisterRdkey3data3Type) GetKey3data3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey3data3FieldKey3data3Mask) >> RegisterRdkey3data3FieldKey3data3Shift)
}

// RegisterRdkey3data4Type Register 4 of BLOCK7 (KEY3).
type RegisterRdkey3data4Type uint32

func (r *RegisterRdkey3data4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey3data4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey3data4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey3data4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey3data4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey3data4FieldKey3data4Shift = 0
	RegisterRdkey3data4FieldKey3data4Mask  = 0xffffffff
)

// GetKey3data4 Stores the fourth 32 bits of KEY3.
func (r *RegisterRdkey3data4Type) GetKey3data4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey3data4FieldKey3data4Mask) >> RegisterRdkey3data4FieldKey3data4Shift)
}

// RegisterRdkey3data5Type Register 5 of BLOCK7 (KEY3).
type RegisterRdkey3data5Type uint32

func (r *RegisterRdkey3data5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey3data5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey3data5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey3data5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey3data5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey3data5FieldKey3data5Shift = 0
	RegisterRdkey3data5FieldKey3data5Mask  = 0xffffffff
)

// GetKey3data5 Stores the fifth 32 bits of KEY3.
func (r *RegisterRdkey3data5Type) GetKey3data5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey3data5FieldKey3data5Mask) >> RegisterRdkey3data5FieldKey3data5Shift)
}

// RegisterRdkey3data6Type Register 6 of BLOCK7 (KEY3).
type RegisterRdkey3data6Type uint32

func (r *RegisterRdkey3data6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey3data6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey3data6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey3data6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey3data6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey3data6FieldKey3data6Shift = 0
	RegisterRdkey3data6FieldKey3data6Mask  = 0xffffffff
)

// GetKey3data6 Stores the sixth 32 bits of KEY3.
func (r *RegisterRdkey3data6Type) GetKey3data6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey3data6FieldKey3data6Mask) >> RegisterRdkey3data6FieldKey3data6Shift)
}

// RegisterRdkey3data7Type Register 7 of BLOCK7 (KEY3).
type RegisterRdkey3data7Type uint32

func (r *RegisterRdkey3data7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey3data7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey3data7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey3data7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey3data7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey3data7FieldKey3data7Shift = 0
	RegisterRdkey3data7FieldKey3data7Mask  = 0xffffffff
)

// GetKey3data7 Stores the seventh 32 bits of KEY3.
func (r *RegisterRdkey3data7Type) GetKey3data7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey3data7FieldKey3data7Mask) >> RegisterRdkey3data7FieldKey3data7Shift)
}

// RegisterRdkey4data0Type Register 0 of BLOCK8 (KEY4).
type RegisterRdkey4data0Type uint32

func (r *RegisterRdkey4data0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey4data0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey4data0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey4data0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey4data0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey4data0FieldKey4data0Shift = 0
	RegisterRdkey4data0FieldKey4data0Mask  = 0xffffffff
)

// GetKey4data0 Stores the zeroth 32 bits of KEY4.
func (r *RegisterRdkey4data0Type) GetKey4data0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey4data0FieldKey4data0Mask) >> RegisterRdkey4data0FieldKey4data0Shift)
}

// RegisterRdkey4data1Type Register 1 of BLOCK8 (KEY4).
type RegisterRdkey4data1Type uint32

func (r *RegisterRdkey4data1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey4data1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey4data1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey4data1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey4data1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey4data1FieldKey4data1Shift = 0
	RegisterRdkey4data1FieldKey4data1Mask  = 0xffffffff
)

// GetKey4data1 Stores the first 32 bits of KEY4.
func (r *RegisterRdkey4data1Type) GetKey4data1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey4data1FieldKey4data1Mask) >> RegisterRdkey4data1FieldKey4data1Shift)
}

// RegisterRdkey4data2Type Register 2 of BLOCK8 (KEY4).
type RegisterRdkey4data2Type uint32

func (r *RegisterRdkey4data2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey4data2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey4data2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey4data2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey4data2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey4data2FieldKey4data2Shift = 0
	RegisterRdkey4data2FieldKey4data2Mask  = 0xffffffff
)

// GetKey4data2 Stores the second 32 bits of KEY4.
func (r *RegisterRdkey4data2Type) GetKey4data2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey4data2FieldKey4data2Mask) >> RegisterRdkey4data2FieldKey4data2Shift)
}

// RegisterRdkey4data3Type Register 3 of BLOCK8 (KEY4).
type RegisterRdkey4data3Type uint32

func (r *RegisterRdkey4data3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey4data3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey4data3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey4data3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey4data3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey4data3FieldKey4data3Shift = 0
	RegisterRdkey4data3FieldKey4data3Mask  = 0xffffffff
)

// GetKey4data3 Stores the third 32 bits of KEY4.
func (r *RegisterRdkey4data3Type) GetKey4data3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey4data3FieldKey4data3Mask) >> RegisterRdkey4data3FieldKey4data3Shift)
}

// RegisterRdkey4data4Type Register 4 of BLOCK8 (KEY4).
type RegisterRdkey4data4Type uint32

func (r *RegisterRdkey4data4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey4data4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey4data4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey4data4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey4data4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey4data4FieldKey4data4Shift = 0
	RegisterRdkey4data4FieldKey4data4Mask  = 0xffffffff
)

// GetKey4data4 Stores the fourth 32 bits of KEY4.
func (r *RegisterRdkey4data4Type) GetKey4data4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey4data4FieldKey4data4Mask) >> RegisterRdkey4data4FieldKey4data4Shift)
}

// RegisterRdkey4data5Type Register 5 of BLOCK8 (KEY4).
type RegisterRdkey4data5Type uint32

func (r *RegisterRdkey4data5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey4data5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey4data5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey4data5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey4data5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey4data5FieldKey4data5Shift = 0
	RegisterRdkey4data5FieldKey4data5Mask  = 0xffffffff
)

// GetKey4data5 Stores the fifth 32 bits of KEY4.
func (r *RegisterRdkey4data5Type) GetKey4data5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey4data5FieldKey4data5Mask) >> RegisterRdkey4data5FieldKey4data5Shift)
}

// RegisterRdkey4data6Type Register 6 of BLOCK8 (KEY4).
type RegisterRdkey4data6Type uint32

func (r *RegisterRdkey4data6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey4data6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey4data6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey4data6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey4data6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey4data6FieldKey4data6Shift = 0
	RegisterRdkey4data6FieldKey4data6Mask  = 0xffffffff
)

// GetKey4data6 Stores the sixth 32 bits of KEY4.
func (r *RegisterRdkey4data6Type) GetKey4data6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey4data6FieldKey4data6Mask) >> RegisterRdkey4data6FieldKey4data6Shift)
}

// RegisterRdkey4data7Type Register 7 of BLOCK8 (KEY4).
type RegisterRdkey4data7Type uint32

func (r *RegisterRdkey4data7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey4data7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey4data7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey4data7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey4data7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey4data7FieldKey4data7Shift = 0
	RegisterRdkey4data7FieldKey4data7Mask  = 0xffffffff
)

// GetKey4data7 Stores the seventh 32 bits of KEY4.
func (r *RegisterRdkey4data7Type) GetKey4data7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey4data7FieldKey4data7Mask) >> RegisterRdkey4data7FieldKey4data7Shift)
}

// RegisterRdkey5data0Type Register 0 of BLOCK9 (KEY5).
type RegisterRdkey5data0Type uint32

func (r *RegisterRdkey5data0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey5data0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey5data0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey5data0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey5data0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey5data0FieldKey5data0Shift = 0
	RegisterRdkey5data0FieldKey5data0Mask  = 0xffffffff
)

// GetKey5data0 Stores the zeroth 32 bits of KEY5.
func (r *RegisterRdkey5data0Type) GetKey5data0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey5data0FieldKey5data0Mask) >> RegisterRdkey5data0FieldKey5data0Shift)
}

// RegisterRdkey5data1Type Register 1 of BLOCK9 (KEY5).
type RegisterRdkey5data1Type uint32

func (r *RegisterRdkey5data1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey5data1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey5data1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey5data1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey5data1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey5data1FieldKey5data1Shift = 0
	RegisterRdkey5data1FieldKey5data1Mask  = 0xffffffff
)

// GetKey5data1 Stores the first 32 bits of KEY5.
func (r *RegisterRdkey5data1Type) GetKey5data1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey5data1FieldKey5data1Mask) >> RegisterRdkey5data1FieldKey5data1Shift)
}

// RegisterRdkey5data2Type Register 2 of BLOCK9 (KEY5).
type RegisterRdkey5data2Type uint32

func (r *RegisterRdkey5data2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey5data2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey5data2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey5data2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey5data2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey5data2FieldKey5data2Shift = 0
	RegisterRdkey5data2FieldKey5data2Mask  = 0xffffffff
)

// GetKey5data2 Stores the second 32 bits of KEY5.
func (r *RegisterRdkey5data2Type) GetKey5data2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey5data2FieldKey5data2Mask) >> RegisterRdkey5data2FieldKey5data2Shift)
}

// RegisterRdkey5data3Type Register 3 of BLOCK9 (KEY5).
type RegisterRdkey5data3Type uint32

func (r *RegisterRdkey5data3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey5data3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey5data3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey5data3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey5data3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey5data3FieldKey5data3Shift = 0
	RegisterRdkey5data3FieldKey5data3Mask  = 0xffffffff
)

// GetKey5data3 Stores the third 32 bits of KEY5.
func (r *RegisterRdkey5data3Type) GetKey5data3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey5data3FieldKey5data3Mask) >> RegisterRdkey5data3FieldKey5data3Shift)
}

// RegisterRdkey5data4Type Register 4 of BLOCK9 (KEY5).
type RegisterRdkey5data4Type uint32

func (r *RegisterRdkey5data4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey5data4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey5data4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey5data4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey5data4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey5data4FieldKey5data4Shift = 0
	RegisterRdkey5data4FieldKey5data4Mask  = 0xffffffff
)

// GetKey5data4 Stores the fourth 32 bits of KEY5.
func (r *RegisterRdkey5data4Type) GetKey5data4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey5data4FieldKey5data4Mask) >> RegisterRdkey5data4FieldKey5data4Shift)
}

// RegisterRdkey5data5Type Register 5 of BLOCK9 (KEY5).
type RegisterRdkey5data5Type uint32

func (r *RegisterRdkey5data5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey5data5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey5data5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey5data5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey5data5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey5data5FieldKey5data5Shift = 0
	RegisterRdkey5data5FieldKey5data5Mask  = 0xffffffff
)

// GetKey5data5 Stores the fifth 32 bits of KEY5.
func (r *RegisterRdkey5data5Type) GetKey5data5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey5data5FieldKey5data5Mask) >> RegisterRdkey5data5FieldKey5data5Shift)
}

// RegisterRdkey5data6Type Register 6 of BLOCK9 (KEY5).
type RegisterRdkey5data6Type uint32

func (r *RegisterRdkey5data6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey5data6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey5data6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey5data6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey5data6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey5data6FieldKey5data6Shift = 0
	RegisterRdkey5data6FieldKey5data6Mask  = 0xffffffff
)

// GetKey5data6 Stores the sixth 32 bits of KEY5.
func (r *RegisterRdkey5data6Type) GetKey5data6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey5data6FieldKey5data6Mask) >> RegisterRdkey5data6FieldKey5data6Shift)
}

// RegisterRdkey5data7Type Register 7 of BLOCK9 (KEY5).
type RegisterRdkey5data7Type uint32

func (r *RegisterRdkey5data7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdkey5data7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdkey5data7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdkey5data7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdkey5data7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdkey5data7FieldKey5data7Shift = 0
	RegisterRdkey5data7FieldKey5data7Mask  = 0xffffffff
)

// GetKey5data7 Stores the seventh 32 bits of KEY5.
func (r *RegisterRdkey5data7Type) GetKey5data7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdkey5data7FieldKey5data7Mask) >> RegisterRdkey5data7FieldKey5data7Shift)
}

// RegisterRdsyspart2data0Type Register 0 of BLOCK10 (system).
type RegisterRdsyspart2data0Type uint32

func (r *RegisterRdsyspart2data0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsyspart2data0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsyspart2data0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsyspart2data0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsyspart2data0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsyspart2data0FieldSysdatapart20Shift = 0
	RegisterRdsyspart2data0FieldSysdatapart20Mask  = 0xffffffff
)

// GetSysdatapart20 Stores the 0th 32 bits of the 2nd part of system data.
func (r *RegisterRdsyspart2data0Type) GetSysdatapart20() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsyspart2data0FieldSysdatapart20Mask) >> RegisterRdsyspart2data0FieldSysdatapart20Shift)
}

// RegisterRdsyspart2data1Type Register 1 of BLOCK9 (KEY5).
type RegisterRdsyspart2data1Type uint32

func (r *RegisterRdsyspart2data1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsyspart2data1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsyspart2data1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsyspart2data1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsyspart2data1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsyspart2data1FieldSysdatapart21Shift = 0
	RegisterRdsyspart2data1FieldSysdatapart21Mask  = 0xffffffff
)

// GetSysdatapart21 Stores the 1st 32 bits of the 2nd part of system data.
func (r *RegisterRdsyspart2data1Type) GetSysdatapart21() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsyspart2data1FieldSysdatapart21Mask) >> RegisterRdsyspart2data1FieldSysdatapart21Shift)
}

// RegisterRdsyspart2data2Type Register 2 of BLOCK10 (system).
type RegisterRdsyspart2data2Type uint32

func (r *RegisterRdsyspart2data2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsyspart2data2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsyspart2data2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsyspart2data2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsyspart2data2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsyspart2data2FieldSysdatapart22Shift = 0
	RegisterRdsyspart2data2FieldSysdatapart22Mask  = 0xffffffff
)

// GetSysdatapart22 Stores the 2nd 32 bits of the 2nd part of system data.
func (r *RegisterRdsyspart2data2Type) GetSysdatapart22() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsyspart2data2FieldSysdatapart22Mask) >> RegisterRdsyspart2data2FieldSysdatapart22Shift)
}

// RegisterRdsyspart2data3Type Register 3 of BLOCK10 (system).
type RegisterRdsyspart2data3Type uint32

func (r *RegisterRdsyspart2data3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsyspart2data3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsyspart2data3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsyspart2data3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsyspart2data3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsyspart2data3FieldSysdatapart23Shift = 0
	RegisterRdsyspart2data3FieldSysdatapart23Mask  = 0xffffffff
)

// GetSysdatapart23 Stores the 3rd 32 bits of the 2nd part of system data.
func (r *RegisterRdsyspart2data3Type) GetSysdatapart23() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsyspart2data3FieldSysdatapart23Mask) >> RegisterRdsyspart2data3FieldSysdatapart23Shift)
}

// RegisterRdsyspart2data4Type Register 4 of BLOCK10 (system).
type RegisterRdsyspart2data4Type uint32

func (r *RegisterRdsyspart2data4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsyspart2data4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsyspart2data4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsyspart2data4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsyspart2data4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsyspart2data4FieldSysdatapart24Shift = 0
	RegisterRdsyspart2data4FieldSysdatapart24Mask  = 0xffffffff
)

// GetSysdatapart24 Stores the 4th 32 bits of the 2nd part of system data.
func (r *RegisterRdsyspart2data4Type) GetSysdatapart24() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsyspart2data4FieldSysdatapart24Mask) >> RegisterRdsyspart2data4FieldSysdatapart24Shift)
}

// RegisterRdsyspart2data5Type Register 5 of BLOCK10 (system).
type RegisterRdsyspart2data5Type uint32

func (r *RegisterRdsyspart2data5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsyspart2data5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsyspart2data5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsyspart2data5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsyspart2data5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsyspart2data5FieldSysdatapart25Shift = 0
	RegisterRdsyspart2data5FieldSysdatapart25Mask  = 0xffffffff
)

// GetSysdatapart25 Stores the 5th 32 bits of the 2nd part of system data.
func (r *RegisterRdsyspart2data5Type) GetSysdatapart25() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsyspart2data5FieldSysdatapart25Mask) >> RegisterRdsyspart2data5FieldSysdatapart25Shift)
}

// RegisterRdsyspart2data6Type Register 6 of BLOCK10 (system).
type RegisterRdsyspart2data6Type uint32

func (r *RegisterRdsyspart2data6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsyspart2data6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsyspart2data6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsyspart2data6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsyspart2data6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsyspart2data6FieldSysdatapart26Shift = 0
	RegisterRdsyspart2data6FieldSysdatapart26Mask  = 0xffffffff
)

// GetSysdatapart26 Stores the 6th 32 bits of the 2nd part of system data.
func (r *RegisterRdsyspart2data6Type) GetSysdatapart26() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsyspart2data6FieldSysdatapart26Mask) >> RegisterRdsyspart2data6FieldSysdatapart26Shift)
}

// RegisterRdsyspart2data7Type Register 7 of BLOCK10 (system).
type RegisterRdsyspart2data7Type uint32

func (r *RegisterRdsyspart2data7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRdsyspart2data7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRdsyspart2data7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRdsyspart2data7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRdsyspart2data7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRdsyspart2data7FieldSysdatapart27Shift = 0
	RegisterRdsyspart2data7FieldSysdatapart27Mask  = 0xffffffff
)

// GetSysdatapart27 Stores the 7th 32 bits of the 2nd part of system data.
func (r *RegisterRdsyspart2data7Type) GetSysdatapart27() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdsyspart2data7FieldSysdatapart27Mask) >> RegisterRdsyspart2data7FieldSysdatapart27Shift)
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

// GetRddiserr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetRddiserr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldRddiserrMask) >> RegisterRdrepeaterr0FieldRddiserrShift)
}

const (
	RegisterRdrepeaterr0FieldDisrtcrambooterrShift = 7
	RegisterRdrepeaterr0FieldDisrtcrambooterrMask  = 0x80
)

// GetDisrtcrambooterr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetDisrtcrambooterr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisrtcrambooterrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDisicacheerrShift = 8
	RegisterRdrepeaterr0FieldDisicacheerrMask  = 0x100
)

// GetDisicacheerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetDisicacheerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisicacheerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDisdcacheerrShift = 9
	RegisterRdrepeaterr0FieldDisdcacheerrMask  = 0x200
)

// GetDisdcacheerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetDisdcacheerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisdcacheerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDisdownloadicacheerrShift = 10
	RegisterRdrepeaterr0FieldDisdownloadicacheerrMask  = 0x400
)

// GetDisdownloadicacheerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetDisdownloadicacheerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisdownloadicacheerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDisdownloaddcacheerrShift = 11
	RegisterRdrepeaterr0FieldDisdownloaddcacheerrMask  = 0x800
)

// GetDisdownloaddcacheerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetDisdownloaddcacheerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisdownloaddcacheerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDisforcedownloaderrShift = 12
	RegisterRdrepeaterr0FieldDisforcedownloaderrMask  = 0x1000
)

// GetDisforcedownloaderr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetDisforcedownloaderr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisforcedownloaderrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDisusberrShift = 13
	RegisterRdrepeaterr0FieldDisusberrMask  = 0x2000
)

// GetDisusberr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetDisusberr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisusberrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDiscanerrShift = 14
	RegisterRdrepeaterr0FieldDiscanerrMask  = 0x4000
)

// GetDiscanerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetDiscanerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDiscanerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDisappcpuerrShift = 15
	RegisterRdrepeaterr0FieldDisappcpuerrMask  = 0x8000
)

// GetDisappcpuerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetDisappcpuerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisappcpuerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldSoftdisjtagerrShift = 16
	RegisterRdrepeaterr0FieldSoftdisjtagerrMask  = 0x70000
)

// GetSoftdisjtagerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetSoftdisjtagerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldSoftdisjtagerrMask) >> RegisterRdrepeaterr0FieldSoftdisjtagerrShift)
}

const (
	RegisterRdrepeaterr0FieldDispadjtagerrShift = 19
	RegisterRdrepeaterr0FieldDispadjtagerrMask  = 0x80000
)

// GetDispadjtagerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetDispadjtagerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDispadjtagerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldDisdownloadmanualencrypterrShift = 20
	RegisterRdrepeaterr0FieldDisdownloadmanualencrypterrMask  = 0x100000
)

// GetDisdownloadmanualencrypterr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetDisdownloadmanualencrypterr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldDisdownloadmanualencrypterrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldUsbdrefherrShift = 21
	RegisterRdrepeaterr0FieldUsbdrefherrMask  = 0x600000
)

// GetUsbdrefherr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetUsbdrefherr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldUsbdrefherrMask) >> RegisterRdrepeaterr0FieldUsbdrefherrShift)
}

const (
	RegisterRdrepeaterr0FieldUsbdreflerrShift = 23
	RegisterRdrepeaterr0FieldUsbdreflerrMask  = 0x1800000
)

// GetUsbdreflerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetUsbdreflerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldUsbdreflerrMask) >> RegisterRdrepeaterr0FieldUsbdreflerrShift)
}

const (
	RegisterRdrepeaterr0FieldUsbexchgpinserrShift = 25
	RegisterRdrepeaterr0FieldUsbexchgpinserrMask  = 0x2000000
)

// GetUsbexchgpinserr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetUsbexchgpinserr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldUsbexchgpinserrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldExtphyenableerrShift = 26
	RegisterRdrepeaterr0FieldExtphyenableerrMask  = 0x4000000
)

// GetExtphyenableerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetExtphyenableerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldExtphyenableerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldBtlcgpioenableerrShift = 27
	RegisterRdrepeaterr0FieldBtlcgpioenableerrMask  = 0x18000000
)

// GetBtlcgpioenableerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetBtlcgpioenableerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldBtlcgpioenableerrMask) >> RegisterRdrepeaterr0FieldBtlcgpioenableerrShift)
}

const (
	RegisterRdrepeaterr0FieldVddspimodecurlimerrShift = 29
	RegisterRdrepeaterr0FieldVddspimodecurlimerrMask  = 0x20000000
)

// GetVddspimodecurlimerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr0Type) GetVddspimodecurlimerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr0FieldVddspimodecurlimerrMask) != 0
}

const (
	RegisterRdrepeaterr0FieldVddspidrefherrShift = 30
	RegisterRdrepeaterr0FieldVddspidrefherrMask  = 0xc0000000
)

// GetVddspidrefherr If any bits in this filed are 1, then it indicates a programming error.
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

// GetVddspidrefmerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr1Type) GetVddspidrefmerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspidrefmerrMask) >> RegisterRdrepeaterr1FieldVddspidrefmerrShift)
}

const (
	RegisterRdrepeaterr1FieldVddspidreflerrShift = 2
	RegisterRdrepeaterr1FieldVddspidreflerrMask  = 0xc
)

// GetVddspidreflerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr1Type) GetVddspidreflerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspidreflerrMask) >> RegisterRdrepeaterr1FieldVddspidreflerrShift)
}

const (
	RegisterRdrepeaterr1FieldVddspixpderrShift = 4
	RegisterRdrepeaterr1FieldVddspixpderrMask  = 0x10
)

// GetVddspixpderr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr1Type) GetVddspixpderr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspixpderrMask) != 0
}

const (
	RegisterRdrepeaterr1FieldVddspitieherrShift = 5
	RegisterRdrepeaterr1FieldVddspitieherrMask  = 0x20
)

// GetVddspitieherr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr1Type) GetVddspitieherr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspitieherrMask) != 0
}

const (
	RegisterRdrepeaterr1FieldVddspiforceerrShift = 6
	RegisterRdrepeaterr1FieldVddspiforceerrMask  = 0x40
)

// GetVddspiforceerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr1Type) GetVddspiforceerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspiforceerrMask) != 0
}

const (
	RegisterRdrepeaterr1FieldVddspieniniterrShift = 7
	RegisterRdrepeaterr1FieldVddspieniniterrMask  = 0x80
)

// GetVddspieniniterr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr1Type) GetVddspieniniterr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspieniniterrMask) != 0
}

const (
	RegisterRdrepeaterr1FieldVddspiencurlimerrShift = 8
	RegisterRdrepeaterr1FieldVddspiencurlimerrMask  = 0x100
)

// GetVddspiencurlimerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr1Type) GetVddspiencurlimerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspiencurlimerrMask) != 0
}

const (
	RegisterRdrepeaterr1FieldVddspidcurlimerrShift = 9
	RegisterRdrepeaterr1FieldVddspidcurlimerrMask  = 0xe00
)

// GetVddspidcurlimerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr1Type) GetVddspidcurlimerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspidcurlimerrMask) >> RegisterRdrepeaterr1FieldVddspidcurlimerrShift)
}

const (
	RegisterRdrepeaterr1FieldVddspiiniterrShift = 12
	RegisterRdrepeaterr1FieldVddspiiniterrMask  = 0x3000
)

// GetVddspiiniterr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr1Type) GetVddspiiniterr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspiiniterrMask) >> RegisterRdrepeaterr1FieldVddspiiniterrShift)
}

const (
	RegisterRdrepeaterr1FieldVddspidcaperrShift = 14
	RegisterRdrepeaterr1FieldVddspidcaperrMask  = 0xc000
)

// GetVddspidcaperr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr1Type) GetVddspidcaperr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldVddspidcaperrMask) >> RegisterRdrepeaterr1FieldVddspidcaperrShift)
}

const (
	RegisterRdrepeaterr1FieldWdtdelayselerrShift = 16
	RegisterRdrepeaterr1FieldWdtdelayselerrMask  = 0x30000
)

// GetWdtdelayselerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr1Type) GetWdtdelayselerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldWdtdelayselerrMask) >> RegisterRdrepeaterr1FieldWdtdelayselerrShift)
}

const (
	RegisterRdrepeaterr1FieldSpibootcryptcnterrShift = 18
	RegisterRdrepeaterr1FieldSpibootcryptcnterrMask  = 0x1c0000
)

// GetSpibootcryptcnterr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr1Type) GetSpibootcryptcnterr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldSpibootcryptcnterrMask) >> RegisterRdrepeaterr1FieldSpibootcryptcnterrShift)
}

const (
	RegisterRdrepeaterr1FieldSecurebootkeyrevoke0errShift = 21
	RegisterRdrepeaterr1FieldSecurebootkeyrevoke0errMask  = 0x200000
)

// GetSecurebootkeyrevoke0err If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr1Type) GetSecurebootkeyrevoke0err() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldSecurebootkeyrevoke0errMask) != 0
}

const (
	RegisterRdrepeaterr1FieldSecurebootkeyrevoke1errShift = 22
	RegisterRdrepeaterr1FieldSecurebootkeyrevoke1errMask  = 0x400000
)

// GetSecurebootkeyrevoke1err If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr1Type) GetSecurebootkeyrevoke1err() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldSecurebootkeyrevoke1errMask) != 0
}

const (
	RegisterRdrepeaterr1FieldSecurebootkeyrevoke2errShift = 23
	RegisterRdrepeaterr1FieldSecurebootkeyrevoke2errMask  = 0x800000
)

// GetSecurebootkeyrevoke2err If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr1Type) GetSecurebootkeyrevoke2err() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldSecurebootkeyrevoke2errMask) != 0
}

const (
	RegisterRdrepeaterr1FieldKeypurpose0errShift = 24
	RegisterRdrepeaterr1FieldKeypurpose0errMask  = 0xf000000
)

// GetKeypurpose0err If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr1Type) GetKeypurpose0err() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr1FieldKeypurpose0errMask) >> RegisterRdrepeaterr1FieldKeypurpose0errShift)
}

const (
	RegisterRdrepeaterr1FieldKeypurpose1errShift = 28
	RegisterRdrepeaterr1FieldKeypurpose1errMask  = 0xf0000000
)

// GetKeypurpose1err If any bits in this filed are 1, then it indicates a programming error.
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

// GetKeypurpose2err If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr2Type) GetKeypurpose2err() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldKeypurpose2errMask) >> RegisterRdrepeaterr2FieldKeypurpose2errShift)
}

const (
	RegisterRdrepeaterr2FieldKeypurpose3errShift = 4
	RegisterRdrepeaterr2FieldKeypurpose3errMask  = 0xf0
)

// GetKeypurpose3err If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr2Type) GetKeypurpose3err() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldKeypurpose3errMask) >> RegisterRdrepeaterr2FieldKeypurpose3errShift)
}

const (
	RegisterRdrepeaterr2FieldKeypurpose4errShift = 8
	RegisterRdrepeaterr2FieldKeypurpose4errMask  = 0xf00
)

// GetKeypurpose4err If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr2Type) GetKeypurpose4err() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldKeypurpose4errMask) >> RegisterRdrepeaterr2FieldKeypurpose4errShift)
}

const (
	RegisterRdrepeaterr2FieldKeypurpose5errShift = 12
	RegisterRdrepeaterr2FieldKeypurpose5errMask  = 0xf000
)

// GetKeypurpose5err If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr2Type) GetKeypurpose5err() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldKeypurpose5errMask) >> RegisterRdrepeaterr2FieldKeypurpose5errShift)
}

const (
	RegisterRdrepeaterr2FieldRpt4reserved0errShift = 16
	RegisterRdrepeaterr2FieldRpt4reserved0errMask  = 0xf0000
)

// GetRpt4reserved0err If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr2Type) GetRpt4reserved0err() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldRpt4reserved0errMask) >> RegisterRdrepeaterr2FieldRpt4reserved0errShift)
}

const (
	RegisterRdrepeaterr2FieldSecurebootenerrShift = 20
	RegisterRdrepeaterr2FieldSecurebootenerrMask  = 0x100000
)

// GetSecurebootenerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr2Type) GetSecurebootenerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldSecurebootenerrMask) != 0
}

const (
	RegisterRdrepeaterr2FieldSecurebootaggressiverevokeerrShift = 21
	RegisterRdrepeaterr2FieldSecurebootaggressiverevokeerrMask  = 0x200000
)

// GetSecurebootaggressiverevokeerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr2Type) GetSecurebootaggressiverevokeerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldSecurebootaggressiverevokeerrMask) != 0
}

const (
	RegisterRdrepeaterr2FieldDisusbjtagerrShift = 22
	RegisterRdrepeaterr2FieldDisusbjtagerrMask  = 0x400000
)

// GetDisusbjtagerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr2Type) GetDisusbjtagerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldDisusbjtagerrMask) != 0
}

const (
	RegisterRdrepeaterr2FieldDisusbdeviceerrShift = 23
	RegisterRdrepeaterr2FieldDisusbdeviceerrMask  = 0x800000
)

// GetDisusbdeviceerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr2Type) GetDisusbdeviceerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldDisusbdeviceerrMask) != 0
}

const (
	RegisterRdrepeaterr2FieldStrapjtagselerrShift = 24
	RegisterRdrepeaterr2FieldStrapjtagselerrMask  = 0x1000000
)

// GetStrapjtagselerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr2Type) GetStrapjtagselerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldStrapjtagselerrMask) != 0
}

const (
	RegisterRdrepeaterr2FieldUsbphyselerrShift = 25
	RegisterRdrepeaterr2FieldUsbphyselerrMask  = 0x2000000
)

// GetUsbphyselerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr2Type) GetUsbphyselerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldUsbphyselerrMask) != 0
}

const (
	RegisterRdrepeaterr2FieldPowerglitchdsenseerrShift = 26
	RegisterRdrepeaterr2FieldPowerglitchdsenseerrMask  = 0xc000000
)

// GetPowerglitchdsenseerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr2Type) GetPowerglitchdsenseerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr2FieldPowerglitchdsenseerrMask) >> RegisterRdrepeaterr2FieldPowerglitchdsenseerrShift)
}

const (
	RegisterRdrepeaterr2FieldFlashtpuwerrShift = 28
	RegisterRdrepeaterr2FieldFlashtpuwerrMask  = 0xf0000000
)

// GetFlashtpuwerr If any bits in this filed are 1, then it indicates a programming error.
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

// GetDisdownloadmodeerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr3Type) GetDisdownloadmodeerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldDisdownloadmodeerrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldDislegacyspibooterrShift = 1
	RegisterRdrepeaterr3FieldDislegacyspibooterrMask  = 0x2
)

// GetDislegacyspibooterr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr3Type) GetDislegacyspibooterr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldDislegacyspibooterrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldUartprintchannelerrShift = 2
	RegisterRdrepeaterr3FieldUartprintchannelerrMask  = 0x4
)

// GetUartprintchannelerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr3Type) GetUartprintchannelerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldUartprintchannelerrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldFlasheccmodeerrShift = 3
	RegisterRdrepeaterr3FieldFlasheccmodeerrMask  = 0x8
)

// GetFlasheccmodeerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr3Type) GetFlasheccmodeerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldFlasheccmodeerrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldDisusbdownloadmodeerrShift = 4
	RegisterRdrepeaterr3FieldDisusbdownloadmodeerrMask  = 0x10
)

// GetDisusbdownloadmodeerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr3Type) GetDisusbdownloadmodeerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldDisusbdownloadmodeerrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldEnablesecuritydownloaderrShift = 5
	RegisterRdrepeaterr3FieldEnablesecuritydownloaderrMask  = 0x20
)

// GetEnablesecuritydownloaderr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr3Type) GetEnablesecuritydownloaderr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldEnablesecuritydownloaderrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldUartprintcontrolerrShift = 6
	RegisterRdrepeaterr3FieldUartprintcontrolerrMask  = 0xc0
)

// GetUartprintcontrolerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr3Type) GetUartprintcontrolerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldUartprintcontrolerrMask) >> RegisterRdrepeaterr3FieldUartprintcontrolerrShift)
}

const (
	RegisterRdrepeaterr3FieldPinpowerselectionerrShift = 8
	RegisterRdrepeaterr3FieldPinpowerselectionerrMask  = 0x100
)

// GetPinpowerselectionerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr3Type) GetPinpowerselectionerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldPinpowerselectionerrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldFlashtypeerrShift = 9
	RegisterRdrepeaterr3FieldFlashtypeerrMask  = 0x200
)

// GetFlashtypeerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr3Type) GetFlashtypeerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldFlashtypeerrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldFlashpagesizeerrShift = 10
	RegisterRdrepeaterr3FieldFlashpagesizeerrMask  = 0xc00
)

// GetFlashpagesizeerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr3Type) GetFlashpagesizeerr() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldFlashpagesizeerrMask) >> RegisterRdrepeaterr3FieldFlashpagesizeerrShift)
}

const (
	RegisterRdrepeaterr3FieldFlasheccenerrShift = 12
	RegisterRdrepeaterr3FieldFlasheccenerrMask  = 0x1000
)

// GetFlasheccenerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr3Type) GetFlasheccenerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldFlasheccenerrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldForcesendresumeerrShift = 13
	RegisterRdrepeaterr3FieldForcesendresumeerrMask  = 0x2000
)

// GetForcesendresumeerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr3Type) GetForcesendresumeerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldForcesendresumeerrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldSecureversionerrShift = 14
	RegisterRdrepeaterr3FieldSecureversionerrMask  = 0x3fffc000
)

// GetSecureversionerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr3Type) GetSecureversionerr() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldSecureversionerrMask) >> RegisterRdrepeaterr3FieldSecureversionerrShift)
}

const (
	RegisterRdrepeaterr3FieldPowerglitchenerrShift = 30
	RegisterRdrepeaterr3FieldPowerglitchenerrMask  = 0x40000000
)

// GetPowerglitchenerr If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr3Type) GetPowerglitchenerr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldPowerglitchenerrMask) != 0
}

const (
	RegisterRdrepeaterr3FieldRpt4reserved1errShift = 31
	RegisterRdrepeaterr3FieldRpt4reserved1errMask  = 0x80000000
)

// GetRpt4reserved1err Reserved.
func (r *RegisterRdrepeaterr3Type) GetRpt4reserved1err() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr3FieldRpt4reserved1errMask) != 0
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
	RegisterRdrepeaterr4FieldRpt4reserved2errShift = 0
	RegisterRdrepeaterr4FieldRpt4reserved2errMask  = 0xffffff
)

// GetRpt4reserved2err If any bits in this filed are 1, then it indicates a programming error.
func (r *RegisterRdrepeaterr4Type) GetRpt4reserved2err() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterRdrepeaterr4FieldRpt4reserved2errMask) >> RegisterRdrepeaterr4FieldRpt4reserved2errShift)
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

// GetMacspi8merrnum The value of this signal means the number of error bytes.
func (r *RegisterRdrserr0Type) GetMacspi8merrnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldMacspi8merrnumMask) >> RegisterRdrserr0FieldMacspi8merrnumShift)
}

const (
	RegisterRdrserr0FieldMacspi8mfailShift = 3
	RegisterRdrserr0FieldMacspi8mfailMask  = 0x8
)

// GetMacspi8mfail 0: Means no failure and that the data of MAC_SPI_8M is reliable 1: Means that programming user data failed and the number of error bytes is over 6.
func (r *RegisterRdrserr0Type) GetMacspi8mfail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldMacspi8mfailMask) != 0
}

const (
	RegisterRdrserr0FieldSyspart1numShift = 4
	RegisterRdrserr0FieldSyspart1numMask  = 0x70
)

// GetSyspart1num The value of this signal means the number of error bytes.
func (r *RegisterRdrserr0Type) GetSyspart1num() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldSyspart1numMask) >> RegisterRdrserr0FieldSyspart1numShift)
}

const (
	RegisterRdrserr0FieldSyspart1failShift = 7
	RegisterRdrserr0FieldSyspart1failMask  = 0x80
)

// GetSyspart1fail 0: Means no failure and that the data of system part1 is reliable 1: Means that programming user data failed and the number of error bytes is over 6.
func (r *RegisterRdrserr0Type) GetSyspart1fail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldSyspart1failMask) != 0
}

const (
	RegisterRdrserr0FieldUsrdataerrnumShift = 8
	RegisterRdrserr0FieldUsrdataerrnumMask  = 0x700
)

// GetUsrdataerrnum The value of this signal means the number of error bytes.
func (r *RegisterRdrserr0Type) GetUsrdataerrnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldUsrdataerrnumMask) >> RegisterRdrserr0FieldUsrdataerrnumShift)
}

const (
	RegisterRdrserr0FieldUsrdatafailShift = 11
	RegisterRdrserr0FieldUsrdatafailMask  = 0x800
)

// GetUsrdatafail 0: Means no failure and that the user data is reliable 1: Means that programming user data failed and the number of error bytes is over 6.
func (r *RegisterRdrserr0Type) GetUsrdatafail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldUsrdatafailMask) != 0
}

const (
	RegisterRdrserr0FieldKey0errnumShift = 12
	RegisterRdrserr0FieldKey0errnumMask  = 0x7000
)

// GetKey0errnum The value of this signal means the number of error bytes.
func (r *RegisterRdrserr0Type) GetKey0errnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey0errnumMask) >> RegisterRdrserr0FieldKey0errnumShift)
}

const (
	RegisterRdrserr0FieldKey0failShift = 15
	RegisterRdrserr0FieldKey0failMask  = 0x8000
)

// GetKey0fail 0: Means no failure and that the data of key0 is reliable 1: Means that programming key0 failed and the number of error bytes is over 6.
func (r *RegisterRdrserr0Type) GetKey0fail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey0failMask) != 0
}

const (
	RegisterRdrserr0FieldKey1errnumShift = 16
	RegisterRdrserr0FieldKey1errnumMask  = 0x70000
)

// GetKey1errnum The value of this signal means the number of error bytes.
func (r *RegisterRdrserr0Type) GetKey1errnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey1errnumMask) >> RegisterRdrserr0FieldKey1errnumShift)
}

const (
	RegisterRdrserr0FieldKey1failShift = 19
	RegisterRdrserr0FieldKey1failMask  = 0x80000
)

// GetKey1fail 0: Means no failure and that the data of key1 is reliable 1: Means that programming key1 failed and the number of error bytes is over 6.
func (r *RegisterRdrserr0Type) GetKey1fail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey1failMask) != 0
}

const (
	RegisterRdrserr0FieldKey2errnumShift = 20
	RegisterRdrserr0FieldKey2errnumMask  = 0x700000
)

// GetKey2errnum The value of this signal means the number of error bytes.
func (r *RegisterRdrserr0Type) GetKey2errnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey2errnumMask) >> RegisterRdrserr0FieldKey2errnumShift)
}

const (
	RegisterRdrserr0FieldKey2failShift = 23
	RegisterRdrserr0FieldKey2failMask  = 0x800000
)

// GetKey2fail 0: Means no failure and that the data of key2 is reliable 1: Means that programming key2 failed and the number of error bytes is over 6.
func (r *RegisterRdrserr0Type) GetKey2fail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey2failMask) != 0
}

const (
	RegisterRdrserr0FieldKey3errnumShift = 24
	RegisterRdrserr0FieldKey3errnumMask  = 0x7000000
)

// GetKey3errnum The value of this signal means the number of error bytes.
func (r *RegisterRdrserr0Type) GetKey3errnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey3errnumMask) >> RegisterRdrserr0FieldKey3errnumShift)
}

const (
	RegisterRdrserr0FieldKey3failShift = 27
	RegisterRdrserr0FieldKey3failMask  = 0x8000000
)

// GetKey3fail 0: Means no failure and that the data of key3 is reliable 1: Means that programming key3 failed and the number of error bytes is over 6.
func (r *RegisterRdrserr0Type) GetKey3fail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey3failMask) != 0
}

const (
	RegisterRdrserr0FieldKey4errnumShift = 28
	RegisterRdrserr0FieldKey4errnumMask  = 0x70000000
)

// GetKey4errnum The value of this signal means the number of error bytes.
func (r *RegisterRdrserr0Type) GetKey4errnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr0FieldKey4errnumMask) >> RegisterRdrserr0FieldKey4errnumShift)
}

const (
	RegisterRdrserr0FieldKey4failShift = 31
	RegisterRdrserr0FieldKey4failMask  = 0x80000000
)

// GetKey4fail 0: Means no failure and that the data of key4 is reliable 1: Means that programming key4 failed and the number of error bytes is over 6.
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

// GetKey5errnum The value of this signal means the number of error bytes.
func (r *RegisterRdrserr1Type) GetKey5errnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr1FieldKey5errnumMask) >> RegisterRdrserr1FieldKey5errnumShift)
}

const (
	RegisterRdrserr1FieldKey5failShift = 3
	RegisterRdrserr1FieldKey5failMask  = 0x8
)

// GetKey5fail 0: Means no failure and that the data of KEY5 is reliable 1: Means that programming user data failed and the number of error bytes is over 6.
func (r *RegisterRdrserr1Type) GetKey5fail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr1FieldKey5failMask) != 0
}

const (
	RegisterRdrserr1FieldSyspart2errnumShift = 4
	RegisterRdrserr1FieldSyspart2errnumMask  = 0x70
)

// GetSyspart2errnum The value of this signal means the number of error bytes.
func (r *RegisterRdrserr1Type) GetSyspart2errnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr1FieldSyspart2errnumMask) >> RegisterRdrserr1FieldSyspart2errnumShift)
}

const (
	RegisterRdrserr1FieldSyspart2failShift = 7
	RegisterRdrserr1FieldSyspart2failMask  = 0x80
)

// GetSyspart2fail 0: Means no failure and that the data of system part2 is reliable 1: Means that programming user data failed and the number of error bytes is over 6.
func (r *RegisterRdrserr1Type) GetSyspart2fail() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRdrserr1FieldSyspart2failMask) != 0
}

// RegisterClkType eFuse clcok configuration register.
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

// GetEfusememforcepd Set this bit to force eFuse SRAM into power-saving mode.
func (r *RegisterClkType) GetEfusememforcepd() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkFieldEfusememforcepdMask) != 0
}

// SetEfusememforcepd Set this bit to force eFuse SRAM into power-saving mode.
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

// GetMemclkforceon Set this bit and force to activate clock signal of eFuse SRAM.
func (r *RegisterClkType) GetMemclkforceon() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkFieldMemclkforceonMask) != 0
}

// SetMemclkforceon Set this bit and force to activate clock signal of eFuse SRAM.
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

// GetEfusememforcepu Set this bit to force eFuse SRAM into working mode.
func (r *RegisterClkType) GetEfusememforcepu() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkFieldEfusememforcepuMask) != 0
}

// SetEfusememforcepu Set this bit to force eFuse SRAM into working mode.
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

// GetEn Set this bit and force to enable clock signal of eFuse memory.
func (r *RegisterClkType) GetEn() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterClkFieldEnMask) != 0
}

// SetEn Set this bit and force to enable clock signal of eFuse memory.
func (r *RegisterClkType) SetEn(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterClkFieldEnMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterClkFieldEnMask)
	}
}

// RegisterConfType eFuse operation mode configuraiton register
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

// GetOpcode 0x5A5A: Operate programming command 0x5AA5: Operate read command.
func (r *RegisterConfType) GetOpcode() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterConfFieldOpcodeMask) >> RegisterConfFieldOpcodeShift)
}

// SetOpcode 0x5A5A: Operate programming command 0x5AA5: Operate read command.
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

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterCmdType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3c)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterCmdType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3c)&^mask)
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
//
// SetReadcmd sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCmdType) SetReadcmd() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3c)|RegisterCmdFieldReadcmdMask)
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
//
// SetPgmcmd sets the field, leaving the other action fields of the register as they are.
func (r *RegisterCmdType) SetPgmcmd() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3c)|RegisterCmdFieldPgmcmdMask)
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
	volatile.StoreUint32((*uint32)(r), (uint32(value) << RegisterCmdFieldBlknumShift))
}

// RegisterIntrawType eFuse raw interrupt register.
type RegisterIntrawType uint32

func (r *RegisterIntrawType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntrawType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntrawType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntrawType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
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

// ClearReaddoneintraw The raw bit signal for read_done interrupt.
//
// ClearReaddoneintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearReaddoneintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldReaddoneintrawMask)
}

const (
	RegisterIntrawFieldPgmdoneintrawShift = 1
	RegisterIntrawFieldPgmdoneintrawMask  = 0x2
)

// GetPgmdoneintraw The raw bit signal for pgm_done interrupt.
func (r *RegisterIntrawType) GetPgmdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldPgmdoneintrawMask) != 0
}

// ClearPgmdoneintraw The raw bit signal for pgm_done interrupt.
//
// ClearPgmdoneintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearPgmdoneintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldPgmdoneintrawMask)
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

// RegisterWrtimconf1Type Configurarion register 1 of eFuse programming timing parameters.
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

// RegisterWrtimconf2Type Configurarion register 2 of eFuse programming timing parameters.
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

// RegisterDateType eFuse version register.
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

// GetDate Stores eFuse version.
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate Stores eFuse version.
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
