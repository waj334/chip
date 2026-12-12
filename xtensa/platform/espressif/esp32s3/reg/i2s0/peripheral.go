//go:build xtensa && lx7 && atomics && (esp32s3 || esp32s3qemu)

package i2s0

import (
	"unsafe"
	"volatile"
)

var (
	I2s0 = (*_i2s0)(unsafe.Pointer(uintptr(0x6000f000)))
)

type _i2s0 struct {
	_              [12]byte
	Intraw         RegisterIntrawType
	Intst          RegisterIntstType
	Intena         RegisterIntenaType
	Intclr         RegisterIntclrType
	_              [4]byte
	Rxconf         RegisterRxconfType
	Txconf         RegisterTxconfType
	Rxconf1        RegisterRxconf1Type
	Txconf1        RegisterTxconf1Type
	Rxclkmconf     RegisterRxclkmconfType
	Txclkmconf     RegisterTxclkmconfType
	Rxclkmdivconf  RegisterRxclkmdivconfType
	Txclkmdivconf  RegisterTxclkmdivconfType
	Txpcm2pdmconf  RegisterTxpcm2pdmconfType
	Txpcm2pdmconf1 RegisterTxpcm2pdmconf1Type
	_              [8]byte
	Rxtdmctrl      RegisterRxtdmctrlType
	Txtdmctrl      RegisterTxtdmctrlType
	Rxtiming       RegisterRxtimingType
	Txtiming       RegisterTxtimingType
	Lchungconf     RegisterLchungconfType
	Rxeofnum       RegisterRxeofnumType
	Confsigledata  RegisterConfsigledataType
	State          RegisterStateType
	_              [16]byte
	Date           RegisterDateType
}

// RegisterIntrawType I2S interrupt raw register, valid in level.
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
	RegisterIntrawFieldRxdoneintrawShift = 0
	RegisterIntrawFieldRxdoneintrawMask  = 0x1
)

// GetRxdoneintraw The raw interrupt status bit for the i2s_rx_done_int interrupt
func (r *RegisterIntrawType) GetRxdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxdoneintrawMask) != 0
}

// ClearRxdoneintraw The raw interrupt status bit for the i2s_rx_done_int interrupt
//
// ClearRxdoneintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearRxdoneintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldRxdoneintrawMask)
}

const (
	RegisterIntrawFieldTxdoneintrawShift = 1
	RegisterIntrawFieldTxdoneintrawMask  = 0x2
)

// GetTxdoneintraw The raw interrupt status bit for the i2s_tx_done_int interrupt
func (r *RegisterIntrawType) GetTxdoneintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxdoneintrawMask) != 0
}

// ClearTxdoneintraw The raw interrupt status bit for the i2s_tx_done_int interrupt
//
// ClearTxdoneintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTxdoneintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldTxdoneintrawMask)
}

const (
	RegisterIntrawFieldRxhungintrawShift = 2
	RegisterIntrawFieldRxhungintrawMask  = 0x4
)

// GetRxhungintraw The raw interrupt status bit for the i2s_rx_hung_int interrupt
func (r *RegisterIntrawType) GetRxhungintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldRxhungintrawMask) != 0
}

// ClearRxhungintraw The raw interrupt status bit for the i2s_rx_hung_int interrupt
//
// ClearRxhungintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearRxhungintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldRxhungintrawMask)
}

const (
	RegisterIntrawFieldTxhungintrawShift = 3
	RegisterIntrawFieldTxhungintrawMask  = 0x8
)

// GetTxhungintraw The raw interrupt status bit for the i2s_tx_hung_int interrupt
func (r *RegisterIntrawType) GetTxhungintraw() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntrawFieldTxhungintrawMask) != 0
}

// ClearTxhungintraw The raw interrupt status bit for the i2s_tx_hung_int interrupt
//
// ClearTxhungintraw clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntrawType) ClearTxhungintraw() {
	volatile.StoreUint32((*uint32)(r), RegisterIntrawFieldTxhungintrawMask)
}

// RegisterIntstType I2S interrupt status register.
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
	RegisterIntstFieldRxdoneintstShift = 0
	RegisterIntstFieldRxdoneintstMask  = 0x1
)

// GetRxdoneintst The masked interrupt status bit for the i2s_rx_done_int interrupt
func (r *RegisterIntstType) GetRxdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxdoneintstMask) != 0
}

const (
	RegisterIntstFieldTxdoneintstShift = 1
	RegisterIntstFieldTxdoneintstMask  = 0x2
)

// GetTxdoneintst The masked interrupt status bit for the i2s_tx_done_int interrupt
func (r *RegisterIntstType) GetTxdoneintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxdoneintstMask) != 0
}

const (
	RegisterIntstFieldRxhungintstShift = 2
	RegisterIntstFieldRxhungintstMask  = 0x4
)

// GetRxhungintst The masked interrupt status bit for the i2s_rx_hung_int interrupt
func (r *RegisterIntstType) GetRxhungintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldRxhungintstMask) != 0
}

const (
	RegisterIntstFieldTxhungintstShift = 3
	RegisterIntstFieldTxhungintstMask  = 0x8
)

// GetTxhungintst The masked interrupt status bit for the i2s_tx_hung_int interrupt
func (r *RegisterIntstType) GetTxhungintst() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntstFieldTxhungintstMask) != 0
}

// RegisterIntenaType I2S interrupt enable register.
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
	RegisterIntenaFieldRxdoneintenaShift = 0
	RegisterIntenaFieldRxdoneintenaMask  = 0x1
)

// GetRxdoneintena The interrupt enable bit for the i2s_rx_done_int interrupt
func (r *RegisterIntenaType) GetRxdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxdoneintenaMask) != 0
}

// SetRxdoneintena The interrupt enable bit for the i2s_rx_done_int interrupt
func (r *RegisterIntenaType) SetRxdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxdoneintenaMask)
	}
}

const (
	RegisterIntenaFieldTxdoneintenaShift = 1
	RegisterIntenaFieldTxdoneintenaMask  = 0x2
)

// GetTxdoneintena The interrupt enable bit for the i2s_tx_done_int interrupt
func (r *RegisterIntenaType) GetTxdoneintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxdoneintenaMask) != 0
}

// SetTxdoneintena The interrupt enable bit for the i2s_tx_done_int interrupt
func (r *RegisterIntenaType) SetTxdoneintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxdoneintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxdoneintenaMask)
	}
}

const (
	RegisterIntenaFieldRxhungintenaShift = 2
	RegisterIntenaFieldRxhungintenaMask  = 0x4
)

// GetRxhungintena The interrupt enable bit for the i2s_rx_hung_int interrupt
func (r *RegisterIntenaType) GetRxhungintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldRxhungintenaMask) != 0
}

// SetRxhungintena The interrupt enable bit for the i2s_rx_hung_int interrupt
func (r *RegisterIntenaType) SetRxhungintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldRxhungintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldRxhungintenaMask)
	}
}

const (
	RegisterIntenaFieldTxhungintenaShift = 3
	RegisterIntenaFieldTxhungintenaMask  = 0x8
)

// GetTxhungintena The interrupt enable bit for the i2s_tx_hung_int interrupt
func (r *RegisterIntenaType) GetTxhungintena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterIntenaFieldTxhungintenaMask) != 0
}

// SetTxhungintena The interrupt enable bit for the i2s_tx_hung_int interrupt
func (r *RegisterIntenaType) SetTxhungintena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterIntenaFieldTxhungintenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterIntenaFieldTxhungintenaMask)
	}
}

// RegisterIntclrType I2S interrupt clear register.
type RegisterIntclrType uint32

func (r *RegisterIntclrType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterIntclrType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterIntclrType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterIntclrType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), 0)
}

func (r *RegisterIntclrType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterIntclrFieldRxdoneintclrShift = 0
	RegisterIntclrFieldRxdoneintclrMask  = 0x1
)

// ClearRxdoneintclr Set this bit to clear the i2s_rx_done_int interrupt
//
// ClearRxdoneintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearRxdoneintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldRxdoneintclrMask)
}

const (
	RegisterIntclrFieldTxdoneintclrShift = 1
	RegisterIntclrFieldTxdoneintclrMask  = 0x2
)

// ClearTxdoneintclr Set this bit to clear the i2s_tx_done_int interrupt
//
// ClearTxdoneintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTxdoneintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTxdoneintclrMask)
}

const (
	RegisterIntclrFieldRxhungintclrShift = 2
	RegisterIntclrFieldRxhungintclrMask  = 0x4
)

// ClearRxhungintclr Set this bit to clear the i2s_rx_hung_int interrupt
//
// ClearRxhungintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearRxhungintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldRxhungintclrMask)
}

const (
	RegisterIntclrFieldTxhungintclrShift = 3
	RegisterIntclrFieldTxhungintclrMask  = 0x8
)

// ClearTxhungintclr Set this bit to clear the i2s_tx_hung_int interrupt
//
// ClearTxhungintclr clears the field, leaving the other action fields of the register as they are.
func (r *RegisterIntclrType) ClearTxhungintclr() {
	volatile.StoreUint32((*uint32)(r), RegisterIntclrFieldTxhungintclrMask)
}

// RegisterRxconfType I2S RX configure register
type RegisterRxconfType uint32

func (r *RegisterRxconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterRxconfType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffeac)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterRxconfType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffeac)&^mask)
}

func (r *RegisterRxconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxconfFieldRxresetShift = 0
	RegisterRxconfFieldRxresetMask  = 0x1
)

// SetRxreset Set this bit to reset receiver
//
// SetRxreset sets the field, leaving the other action fields of the register as they are.
func (r *RegisterRxconfType) SetRxreset() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffeac)|RegisterRxconfFieldRxresetMask)
}

const (
	RegisterRxconfFieldRxfiforesetShift = 1
	RegisterRxconfFieldRxfiforesetMask  = 0x2
)

// SetRxfiforeset Set this bit to reset Rx AFIFO
//
// SetRxfiforeset sets the field, leaving the other action fields of the register as they are.
func (r *RegisterRxconfType) SetRxfiforeset() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffeac)|RegisterRxconfFieldRxfiforesetMask)
}

const (
	RegisterRxconfFieldRxstartShift = 2
	RegisterRxconfFieldRxstartMask  = 0x4
)

// GetRxstart Set this bit to start receiving data
func (r *RegisterRxconfType) GetRxstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxconfFieldRxstartMask) != 0
}

// SetRxstart Set this bit to start receiving data
func (r *RegisterRxconfType) SetRxstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffea8)|RegisterRxconfFieldRxstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffea8)&^RegisterRxconfFieldRxstartMask)
	}
}

const (
	RegisterRxconfFieldRxslavemodShift = 3
	RegisterRxconfFieldRxslavemodMask  = 0x8
)

// GetRxslavemod Set this bit to enable slave receiver mode
func (r *RegisterRxconfType) GetRxslavemod() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxconfFieldRxslavemodMask) != 0
}

// SetRxslavemod Set this bit to enable slave receiver mode
func (r *RegisterRxconfType) SetRxslavemod(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffea4)|RegisterRxconfFieldRxslavemodMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffea4)&^RegisterRxconfFieldRxslavemodMask)
	}
}

const (
	RegisterRxconfFieldRxmonoShift = 5
	RegisterRxconfFieldRxmonoMask  = 0x20
)

// GetRxmono Set this bit to enable receiver in mono mode
func (r *RegisterRxconfType) GetRxmono() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxconfFieldRxmonoMask) != 0
}

// SetRxmono Set this bit to enable receiver in mono mode
func (r *RegisterRxconfType) SetRxmono(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffe8c)|RegisterRxconfFieldRxmonoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffe8c)&^RegisterRxconfFieldRxmonoMask)
	}
}

const (
	RegisterRxconfFieldRxbigendianShift = 7
	RegisterRxconfFieldRxbigendianMask  = 0x80
)

// GetRxbigendian I2S Rx byte endian, 1: low addr value to high addr. 0: low addr with low addr value.
func (r *RegisterRxconfType) GetRxbigendian() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxconfFieldRxbigendianMask) != 0
}

// SetRxbigendian I2S Rx byte endian, 1: low addr value to high addr. 0: low addr with low addr value.
func (r *RegisterRxconfType) SetRxbigendian(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffe2c)|RegisterRxconfFieldRxbigendianMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffe2c)&^RegisterRxconfFieldRxbigendianMask)
	}
}

const (
	RegisterRxconfFieldRxupdateShift = 8
	RegisterRxconfFieldRxupdateMask  = 0x100
)

// GetRxupdate Set 1 to update I2S RX registers from APB clock domain to I2S RX clock domain. This bit will be cleared by hardware after update register done.
func (r *RegisterRxconfType) GetRxupdate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxconfFieldRxupdateMask) != 0
}

// SetRxupdate Set 1 to update I2S RX registers from APB clock domain to I2S RX clock domain. This bit will be cleared by hardware after update register done.
//
// SetRxupdate sets the field, leaving the other action fields of the register as they are.
func (r *RegisterRxconfType) SetRxupdate() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffeac)|RegisterRxconfFieldRxupdateMask)
}

const (
	RegisterRxconfFieldRxmonofstvldShift = 9
	RegisterRxconfFieldRxmonofstvldMask  = 0x200
)

// GetRxmonofstvld 1: The first channel data value is valid in I2S RX mono mode. 0: The second channel data value is valid in I2S RX mono mode.
func (r *RegisterRxconfType) GetRxmonofstvld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxconfFieldRxmonofstvldMask) != 0
}

// SetRxmonofstvld 1: The first channel data value is valid in I2S RX mono mode. 0: The second channel data value is valid in I2S RX mono mode.
func (r *RegisterRxconfType) SetRxmonofstvld(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffcac)|RegisterRxconfFieldRxmonofstvldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ffcac)&^RegisterRxconfFieldRxmonofstvldMask)
	}
}

const (
	RegisterRxconfFieldRxpcmconfShift = 10
	RegisterRxconfFieldRxpcmconfMask  = 0xc00
)

// GetRxpcmconf I2S RX compress/decompress configuration bit. & 0 (atol): A-Law decompress, 1 (ltoa) : A-Law compress, 2 (utol) : u-Law decompress, 3 (ltou) : u-Law compress. &
func (r *RegisterRxconfType) GetRxpcmconf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxconfFieldRxpcmconfMask) >> RegisterRxconfFieldRxpcmconfShift)
}

// SetRxpcmconf I2S RX compress/decompress configuration bit. & 0 (atol): A-Law decompress, 1 (ltoa) : A-Law compress, 2 (utol) : u-Law decompress, 3 (ltou) : u-Law compress. &
func (r *RegisterRxconfType) SetRxpcmconf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7ff2ac)|(uint32(value)<<RegisterRxconfFieldRxpcmconfShift))
}

const (
	RegisterRxconfFieldRxpcmbypassShift = 12
	RegisterRxconfFieldRxpcmbypassMask  = 0x1000
)

// GetRxpcmbypass Set this bit to bypass Compress/Decompress module for received data.
func (r *RegisterRxconfType) GetRxpcmbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxconfFieldRxpcmbypassMask) != 0
}

// SetRxpcmbypass Set this bit to bypass Compress/Decompress module for received data.
func (r *RegisterRxconfType) SetRxpcmbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7feeac)|RegisterRxconfFieldRxpcmbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7feeac)&^RegisterRxconfFieldRxpcmbypassMask)
	}
}

const (
	RegisterRxconfFieldRxstopmodeShift = 13
	RegisterRxconfFieldRxstopmodeMask  = 0x6000
)

// GetRxstopmode 0 : I2S Rx only stop when reg_rx_start is cleared. 1: Stop when reg_rx_start is 0 or in_suc_eof is 1. 2: Stop I2S RX when reg_rx_start is 0 or RX FIFO is full.
func (r *RegisterRxconfType) GetRxstopmode() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxconfFieldRxstopmodeMask) >> RegisterRxconfFieldRxstopmodeShift)
}

// SetRxstopmode 0 : I2S Rx only stop when reg_rx_start is cleared. 1: Stop when reg_rx_start is 0 or in_suc_eof is 1. 2: Stop I2S RX when reg_rx_start is 0 or RX FIFO is full.
func (r *RegisterRxconfType) SetRxstopmode(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f9eac)|(uint32(value)<<RegisterRxconfFieldRxstopmodeShift))
}

const (
	RegisterRxconfFieldRxleftalignShift = 15
	RegisterRxconfFieldRxleftalignMask  = 0x8000
)

// GetRxleftalign 1: I2S RX left alignment mode. 0: I2S RX right alignment mode.
func (r *RegisterRxconfType) GetRxleftalign() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxconfFieldRxleftalignMask) != 0
}

// SetRxleftalign 1: I2S RX left alignment mode. 0: I2S RX right alignment mode.
func (r *RegisterRxconfType) SetRxleftalign(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f7eac)|RegisterRxconfFieldRxleftalignMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7f7eac)&^RegisterRxconfFieldRxleftalignMask)
	}
}

const (
	RegisterRxconfFieldRx24fillenShift = 16
	RegisterRxconfFieldRx24fillenMask  = 0x10000
)

// GetRx24fillen 1: store 24 channel bits to 32 bits. 0:store 24 channel bits to 24 bits.
func (r *RegisterRxconfType) GetRx24fillen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxconfFieldRx24fillenMask) != 0
}

// SetRx24fillen 1: store 24 channel bits to 32 bits. 0:store 24 channel bits to 24 bits.
func (r *RegisterRxconfType) SetRx24fillen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7efeac)|RegisterRxconfFieldRx24fillenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7efeac)&^RegisterRxconfFieldRx24fillenMask)
	}
}

const (
	RegisterRxconfFieldRxwsidlepolShift = 17
	RegisterRxconfFieldRxwsidlepolMask  = 0x20000
)

// GetRxwsidlepol 0: WS should be 0 when receiving left channel data, and WS is 1in right channel. 1: WS should be 1 when receiving left channel data, and WS is 0in right channel.
func (r *RegisterRxconfType) GetRxwsidlepol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxconfFieldRxwsidlepolMask) != 0
}

// SetRxwsidlepol 0: WS should be 0 when receiving left channel data, and WS is 1in right channel. 1: WS should be 1 when receiving left channel data, and WS is 0in right channel.
func (r *RegisterRxconfType) SetRxwsidlepol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7dfeac)|RegisterRxconfFieldRxwsidlepolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7dfeac)&^RegisterRxconfFieldRxwsidlepolMask)
	}
}

const (
	RegisterRxconfFieldRxbitorderShift = 18
	RegisterRxconfFieldRxbitorderMask  = 0x40000
)

// GetRxbitorder I2S Rx bit endian. 1:small endian, the LSB is received first. 0:big endian, the MSB is received first.
func (r *RegisterRxconfType) GetRxbitorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxconfFieldRxbitorderMask) != 0
}

// SetRxbitorder I2S Rx bit endian. 1:small endian, the LSB is received first. 0:big endian, the MSB is received first.
func (r *RegisterRxconfType) SetRxbitorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7bfeac)|RegisterRxconfFieldRxbitorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x7bfeac)&^RegisterRxconfFieldRxbitorderMask)
	}
}

const (
	RegisterRxconfFieldRxtdmenShift = 19
	RegisterRxconfFieldRxtdmenMask  = 0x80000
)

// GetRxtdmen 1: Enable I2S TDM Rx mode . 0: Disable.
func (r *RegisterRxconfType) GetRxtdmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxconfFieldRxtdmenMask) != 0
}

// SetRxtdmen 1: Enable I2S TDM Rx mode . 0: Disable.
func (r *RegisterRxconfType) SetRxtdmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77feac)|RegisterRxconfFieldRxtdmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x77feac)&^RegisterRxconfFieldRxtdmenMask)
	}
}

const (
	RegisterRxconfFieldRxpdmenShift = 20
	RegisterRxconfFieldRxpdmenMask  = 0x100000
)

// GetRxpdmen 1: Enable I2S PDM Rx mode . 0: Disable.
func (r *RegisterRxconfType) GetRxpdmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxconfFieldRxpdmenMask) != 0
}

// SetRxpdmen 1: Enable I2S PDM Rx mode . 0: Disable.
func (r *RegisterRxconfType) SetRxpdmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x6ffeac)|RegisterRxconfFieldRxpdmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x6ffeac)&^RegisterRxconfFieldRxpdmenMask)
	}
}

const (
	RegisterRxconfFieldRxpdm2pcmenShift = 21
	RegisterRxconfFieldRxpdm2pcmenMask  = 0x200000
)

// GetRxpdm2pcmen 1: Enable PDM2PCM RX mode. 0: DIsable.
func (r *RegisterRxconfType) GetRxpdm2pcmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxconfFieldRxpdm2pcmenMask) != 0
}

// SetRxpdm2pcmen 1: Enable PDM2PCM RX mode. 0: DIsable.
func (r *RegisterRxconfType) SetRxpdm2pcmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x5ffeac)|RegisterRxconfFieldRxpdm2pcmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x5ffeac)&^RegisterRxconfFieldRxpdm2pcmenMask)
	}
}

const (
	RegisterRxconfFieldRxpdmsincdsr16enShift = 22
	RegisterRxconfFieldRxpdmsincdsr16enMask  = 0x400000
)

// GetRxpdmsincdsr16en Configure the down sampling rate of PDM RX filter group1 module. 1: The down sampling rate is 128. 0: down sampling rate is 64.
func (r *RegisterRxconfType) GetRxpdmsincdsr16en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxconfFieldRxpdmsincdsr16enMask) != 0
}

// SetRxpdmsincdsr16en Configure the down sampling rate of PDM RX filter group1 module. 1: The down sampling rate is 128. 0: down sampling rate is 64.
func (r *RegisterRxconfType) SetRxpdmsincdsr16en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ffeac)|RegisterRxconfFieldRxpdmsincdsr16enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x3ffeac)&^RegisterRxconfFieldRxpdmsincdsr16enMask)
	}
}

// RegisterTxconfType I2S TX configure register
type RegisterTxconfType uint32

func (r *RegisterTxconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

// StoreBits writes 1 to the bits in mask on top of the readable plain
// fields. Writing 1 to an action bit performs its action (clear, set or
// toggle); the other action bits are written so that they do nothing.
func (r *RegisterTxconfType) StoreBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fbeec)|mask)
}

// ClearBits writes 0 to the bits in mask on top of the readable plain
// fields; writing 0 to a zero-to-clear flag clears it. The other action
// bits are written so that they do nothing.
func (r *RegisterTxconfType) ClearBits(mask uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fbeec)&^mask)
}

func (r *RegisterTxconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxconfFieldTxresetShift = 0
	RegisterTxconfFieldTxresetMask  = 0x1
)

// SetTxreset Set this bit to reset transmitter
//
// SetTxreset sets the field, leaving the other action fields of the register as they are.
func (r *RegisterTxconfType) SetTxreset() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fbeec)|RegisterTxconfFieldTxresetMask)
}

const (
	RegisterTxconfFieldTxfiforesetShift = 1
	RegisterTxconfFieldTxfiforesetMask  = 0x2
)

// SetTxfiforeset Set this bit to reset Tx AFIFO
//
// SetTxfiforeset sets the field, leaving the other action fields of the register as they are.
func (r *RegisterTxconfType) SetTxfiforeset() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fbeec)|RegisterTxconfFieldTxfiforesetMask)
}

const (
	RegisterTxconfFieldTxstartShift = 2
	RegisterTxconfFieldTxstartMask  = 0x4
)

// GetTxstart Set this bit to start transmitting data
func (r *RegisterTxconfType) GetTxstart() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldTxstartMask) != 0
}

// SetTxstart Set this bit to start transmitting data
func (r *RegisterTxconfType) SetTxstart(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fbee8)|RegisterTxconfFieldTxstartMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fbee8)&^RegisterTxconfFieldTxstartMask)
	}
}

const (
	RegisterTxconfFieldTxslavemodShift = 3
	RegisterTxconfFieldTxslavemodMask  = 0x8
)

// GetTxslavemod Set this bit to enable slave transmitter mode
func (r *RegisterTxconfType) GetTxslavemod() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldTxslavemodMask) != 0
}

// SetTxslavemod Set this bit to enable slave transmitter mode
func (r *RegisterTxconfType) SetTxslavemod(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fbee4)|RegisterTxconfFieldTxslavemodMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fbee4)&^RegisterTxconfFieldTxslavemodMask)
	}
}

const (
	RegisterTxconfFieldTxmonoShift = 5
	RegisterTxconfFieldTxmonoMask  = 0x20
)

// GetTxmono Set this bit to enable transmitter in mono mode
func (r *RegisterTxconfType) GetTxmono() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldTxmonoMask) != 0
}

// SetTxmono Set this bit to enable transmitter in mono mode
func (r *RegisterTxconfType) SetTxmono(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fbecc)|RegisterTxconfFieldTxmonoMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fbecc)&^RegisterTxconfFieldTxmonoMask)
	}
}

const (
	RegisterTxconfFieldTxchanequalShift = 6
	RegisterTxconfFieldTxchanequalMask  = 0x40
)

// GetTxchanequal 1: The value of Left channel data is equal to the value of right channel data in I2S TX mono mode or TDM channel select mode. 0: The invalid channel data is reg_i2s_single_data in I2S TX mono mode or TDM channel select mode.
func (r *RegisterTxconfType) GetTxchanequal() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldTxchanequalMask) != 0
}

// SetTxchanequal 1: The value of Left channel data is equal to the value of right channel data in I2S TX mono mode or TDM channel select mode. 0: The invalid channel data is reg_i2s_single_data in I2S TX mono mode or TDM channel select mode.
func (r *RegisterTxconfType) SetTxchanequal(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fbeac)|RegisterTxconfFieldTxchanequalMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fbeac)&^RegisterTxconfFieldTxchanequalMask)
	}
}

const (
	RegisterTxconfFieldTxbigendianShift = 7
	RegisterTxconfFieldTxbigendianMask  = 0x80
)

// GetTxbigendian I2S Tx byte endian, 1: low addr value to high addr. 0: low addr with low addr value.
func (r *RegisterTxconfType) GetTxbigendian() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldTxbigendianMask) != 0
}

// SetTxbigendian I2S Tx byte endian, 1: low addr value to high addr. 0: low addr with low addr value.
func (r *RegisterTxconfType) SetTxbigendian(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fbe6c)|RegisterTxconfFieldTxbigendianMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fbe6c)&^RegisterTxconfFieldTxbigendianMask)
	}
}

const (
	RegisterTxconfFieldTxupdateShift = 8
	RegisterTxconfFieldTxupdateMask  = 0x100
)

// GetTxupdate Set 1 to update I2S TX registers from APB clock domain to I2S TX clock domain. This bit will be cleared by hardware after update register done.
func (r *RegisterTxconfType) GetTxupdate() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldTxupdateMask) != 0
}

// SetTxupdate Set 1 to update I2S TX registers from APB clock domain to I2S TX clock domain. This bit will be cleared by hardware after update register done.
//
// SetTxupdate sets the field, leaving the other action fields of the register as they are.
func (r *RegisterTxconfType) SetTxupdate() {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fbeec)|RegisterTxconfFieldTxupdateMask)
}

const (
	RegisterTxconfFieldTxmonofstvldShift = 9
	RegisterTxconfFieldTxmonofstvldMask  = 0x200
)

// GetTxmonofstvld 1: The first channel data value is valid in I2S TX mono mode. 0: The second channel data value is valid in I2S TX mono mode.
func (r *RegisterTxconfType) GetTxmonofstvld() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldTxmonofstvldMask) != 0
}

// SetTxmonofstvld 1: The first channel data value is valid in I2S TX mono mode. 0: The second channel data value is valid in I2S TX mono mode.
func (r *RegisterTxconfType) SetTxmonofstvld(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fbcec)|RegisterTxconfFieldTxmonofstvldMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fbcec)&^RegisterTxconfFieldTxmonofstvldMask)
	}
}

const (
	RegisterTxconfFieldTxpcmconfShift = 10
	RegisterTxconfFieldTxpcmconfMask  = 0xc00
)

// GetTxpcmconf I2S TX compress/decompress configuration bit. & 0 (atol): A-Law decompress, 1 (ltoa) : A-Law compress, 2 (utol) : u-Law decompress, 3 (ltou) : u-Law compress. &
func (r *RegisterTxconfType) GetTxpcmconf() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldTxpcmconfMask) >> RegisterTxconfFieldTxpcmconfShift)
}

// SetTxpcmconf I2S TX compress/decompress configuration bit. & 0 (atol): A-Law decompress, 1 (ltoa) : A-Law compress, 2 (utol) : u-Law decompress, 3 (ltou) : u-Law compress. &
func (r *RegisterTxconfType) SetTxpcmconf(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1fb2ec)|(uint32(value)<<RegisterTxconfFieldTxpcmconfShift))
}

const (
	RegisterTxconfFieldTxpcmbypassShift = 12
	RegisterTxconfFieldTxpcmbypassMask  = 0x1000
)

// GetTxpcmbypass Set this bit to bypass Compress/Decompress module for transmitted data.
func (r *RegisterTxconfType) GetTxpcmbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldTxpcmbypassMask) != 0
}

// SetTxpcmbypass Set this bit to bypass Compress/Decompress module for transmitted data.
func (r *RegisterTxconfType) SetTxpcmbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1faeec)|RegisterTxconfFieldTxpcmbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1faeec)&^RegisterTxconfFieldTxpcmbypassMask)
	}
}

const (
	RegisterTxconfFieldTxstopenShift = 13
	RegisterTxconfFieldTxstopenMask  = 0x2000
)

// GetTxstopen Set this bit to stop disable output BCK signal and WS signal when tx FIFO is emtpy
func (r *RegisterTxconfType) GetTxstopen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldTxstopenMask) != 0
}

// SetTxstopen Set this bit to stop disable output BCK signal and WS signal when tx FIFO is emtpy
func (r *RegisterTxconfType) SetTxstopen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1f9eec)|RegisterTxconfFieldTxstopenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1f9eec)&^RegisterTxconfFieldTxstopenMask)
	}
}

const (
	RegisterTxconfFieldTxleftalignShift = 15
	RegisterTxconfFieldTxleftalignMask  = 0x8000
)

// GetTxleftalign 1: I2S TX left alignment mode. 0: I2S TX right alignment mode.
func (r *RegisterTxconfType) GetTxleftalign() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldTxleftalignMask) != 0
}

// SetTxleftalign 1: I2S TX left alignment mode. 0: I2S TX right alignment mode.
func (r *RegisterTxconfType) SetTxleftalign(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1f3eec)|RegisterTxconfFieldTxleftalignMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1f3eec)&^RegisterTxconfFieldTxleftalignMask)
	}
}

const (
	RegisterTxconfFieldTx24fillenShift = 16
	RegisterTxconfFieldTx24fillenMask  = 0x10000
)

// GetTx24fillen 1: Sent 32 bits in 24 channel bits mode. 0: Sent 24 bits in 24 channel bits mode
func (r *RegisterTxconfType) GetTx24fillen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldTx24fillenMask) != 0
}

// SetTx24fillen 1: Sent 32 bits in 24 channel bits mode. 0: Sent 24 bits in 24 channel bits mode
func (r *RegisterTxconfType) SetTx24fillen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1ebeec)|RegisterTxconfFieldTx24fillenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1ebeec)&^RegisterTxconfFieldTx24fillenMask)
	}
}

const (
	RegisterTxconfFieldTxwsidlepolShift = 17
	RegisterTxconfFieldTxwsidlepolMask  = 0x20000
)

// GetTxwsidlepol 0: WS should be 0 when sending left channel data, and WS is 1in right channel. 1: WS should be 1 when sending left channel data, and WS is 0in right channel.
func (r *RegisterTxconfType) GetTxwsidlepol() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldTxwsidlepolMask) != 0
}

// SetTxwsidlepol 0: WS should be 0 when sending left channel data, and WS is 1in right channel. 1: WS should be 1 when sending left channel data, and WS is 0in right channel.
func (r *RegisterTxconfType) SetTxwsidlepol(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1dbeec)|RegisterTxconfFieldTxwsidlepolMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1dbeec)&^RegisterTxconfFieldTxwsidlepolMask)
	}
}

const (
	RegisterTxconfFieldTxbitorderShift = 18
	RegisterTxconfFieldTxbitorderMask  = 0x40000
)

// GetTxbitorder I2S Tx bit endian. 1:small endian, the LSB is sent first. 0:big endian, the MSB is sent first.
func (r *RegisterTxconfType) GetTxbitorder() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldTxbitorderMask) != 0
}

// SetTxbitorder I2S Tx bit endian. 1:small endian, the LSB is sent first. 0:big endian, the MSB is sent first.
func (r *RegisterTxconfType) SetTxbitorder(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1bbeec)|RegisterTxconfFieldTxbitorderMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf1bbeec)&^RegisterTxconfFieldTxbitorderMask)
	}
}

const (
	RegisterTxconfFieldTxtdmenShift = 19
	RegisterTxconfFieldTxtdmenMask  = 0x80000
)

// GetTxtdmen 1: Enable I2S TDM Tx mode . 0: Disable.
func (r *RegisterTxconfType) GetTxtdmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldTxtdmenMask) != 0
}

// SetTxtdmen 1: Enable I2S TDM Tx mode . 0: Disable.
func (r *RegisterTxconfType) SetTxtdmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf17beec)|RegisterTxconfFieldTxtdmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf17beec)&^RegisterTxconfFieldTxtdmenMask)
	}
}

const (
	RegisterTxconfFieldTxpdmenShift = 20
	RegisterTxconfFieldTxpdmenMask  = 0x100000
)

// GetTxpdmen 1: Enable I2S PDM Tx mode . 0: Disable.
func (r *RegisterTxconfType) GetTxpdmen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldTxpdmenMask) != 0
}

// SetTxpdmen 1: Enable I2S PDM Tx mode . 0: Disable.
func (r *RegisterTxconfType) SetTxpdmen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf0fbeec)|RegisterTxconfFieldTxpdmenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0xf0fbeec)&^RegisterTxconfFieldTxpdmenMask)
	}
}

const (
	RegisterTxconfFieldTxchanmodShift = 24
	RegisterTxconfFieldTxchanmodMask  = 0x7000000
)

// GetTxchanmod I2S transmitter channel mode configuration bits.
func (r *RegisterTxconfType) GetTxchanmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldTxchanmodMask) >> RegisterTxconfFieldTxchanmodShift)
}

// SetTxchanmod I2S transmitter channel mode configuration bits.
func (r *RegisterTxconfType) SetTxchanmod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x81fbeec)|(uint32(value)<<RegisterTxconfFieldTxchanmodShift))
}

const (
	RegisterTxconfFieldSigloopbackShift = 27
	RegisterTxconfFieldSigloopbackMask  = 0x8000000
)

// GetSigloopback Enable signal loop back mode with transmitter module and receiver module sharing the same WS and BCK signals.
func (r *RegisterTxconfType) GetSigloopback() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconfFieldSigloopbackMask) != 0
}

// SetSigloopback Enable signal loop back mode with transmitter module and receiver module sharing the same WS and BCK signals.
func (r *RegisterTxconfType) SetSigloopback(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x71fbeec)|RegisterTxconfFieldSigloopbackMask)
	} else {
		volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&0x71fbeec)&^RegisterTxconfFieldSigloopbackMask)
	}
}

// RegisterRxconf1Type I2S RX configure register 1
type RegisterRxconf1Type uint32

func (r *RegisterRxconf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxconf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxconf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxconf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxconf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxconf1FieldRxtdmwswidthShift = 0
	RegisterRxconf1FieldRxtdmwswidthMask  = 0x7f
)

// GetRxtdmwswidth The width of rx_ws_out in TDM mode is (I2S_RX_TDM_WS_WIDTH[6:0] +1) * T_bck
func (r *RegisterRxconf1Type) GetRxtdmwswidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxconf1FieldRxtdmwswidthMask) >> RegisterRxconf1FieldRxtdmwswidthShift)
}

// SetRxtdmwswidth The width of rx_ws_out in TDM mode is (I2S_RX_TDM_WS_WIDTH[6:0] +1) * T_bck
func (r *RegisterRxconf1Type) SetRxtdmwswidth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxconf1FieldRxtdmwswidthMask)|(uint32(value)<<RegisterRxconf1FieldRxtdmwswidthShift))
}

const (
	RegisterRxconf1FieldRxbckdivnumShift = 7
	RegisterRxconf1FieldRxbckdivnumMask  = 0x1f80
)

// GetRxbckdivnum Bit clock configuration bits in receiver mode.
func (r *RegisterRxconf1Type) GetRxbckdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxconf1FieldRxbckdivnumMask) >> RegisterRxconf1FieldRxbckdivnumShift)
}

// SetRxbckdivnum Bit clock configuration bits in receiver mode.
func (r *RegisterRxconf1Type) SetRxbckdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxconf1FieldRxbckdivnumMask)|(uint32(value)<<RegisterRxconf1FieldRxbckdivnumShift))
}

const (
	RegisterRxconf1FieldRxbitsmodShift = 13
	RegisterRxconf1FieldRxbitsmodMask  = 0x3e000
)

// GetRxbitsmod Set the bits to configure the valid data bit length of I2S receiver channel. 7: all the valid channel data is in 8-bit-mode. 15: all the valid channel data is in 16-bit-mode. 23: all the valid channel data is in 24-bit-mode. 31:all the valid channel data is in 32-bit-mode.
func (r *RegisterRxconf1Type) GetRxbitsmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxconf1FieldRxbitsmodMask) >> RegisterRxconf1FieldRxbitsmodShift)
}

// SetRxbitsmod Set the bits to configure the valid data bit length of I2S receiver channel. 7: all the valid channel data is in 8-bit-mode. 15: all the valid channel data is in 16-bit-mode. 23: all the valid channel data is in 24-bit-mode. 31:all the valid channel data is in 32-bit-mode.
func (r *RegisterRxconf1Type) SetRxbitsmod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxconf1FieldRxbitsmodMask)|(uint32(value)<<RegisterRxconf1FieldRxbitsmodShift))
}

const (
	RegisterRxconf1FieldRxhalfsamplebitsShift = 18
	RegisterRxconf1FieldRxhalfsamplebitsMask  = 0xfc0000
)

// GetRxhalfsamplebits I2S Rx half sample bits -1.
func (r *RegisterRxconf1Type) GetRxhalfsamplebits() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxconf1FieldRxhalfsamplebitsMask) >> RegisterRxconf1FieldRxhalfsamplebitsShift)
}

// SetRxhalfsamplebits I2S Rx half sample bits -1.
func (r *RegisterRxconf1Type) SetRxhalfsamplebits(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxconf1FieldRxhalfsamplebitsMask)|(uint32(value)<<RegisterRxconf1FieldRxhalfsamplebitsShift))
}

const (
	RegisterRxconf1FieldRxtdmchanbitsShift = 24
	RegisterRxconf1FieldRxtdmchanbitsMask  = 0x1f000000
)

// GetRxtdmchanbits The Rx bit number for each channel minus 1in TDM mode.
func (r *RegisterRxconf1Type) GetRxtdmchanbits() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxconf1FieldRxtdmchanbitsMask) >> RegisterRxconf1FieldRxtdmchanbitsShift)
}

// SetRxtdmchanbits The Rx bit number for each channel minus 1in TDM mode.
func (r *RegisterRxconf1Type) SetRxtdmchanbits(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxconf1FieldRxtdmchanbitsMask)|(uint32(value)<<RegisterRxconf1FieldRxtdmchanbitsShift))
}

const (
	RegisterRxconf1FieldRxmsbshiftShift = 29
	RegisterRxconf1FieldRxmsbshiftMask  = 0x20000000
)

// GetRxmsbshift Set this bit to enable receiver in Phillips standard mode
func (r *RegisterRxconf1Type) GetRxmsbshift() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxconf1FieldRxmsbshiftMask) != 0
}

// SetRxmsbshift Set this bit to enable receiver in Phillips standard mode
func (r *RegisterRxconf1Type) SetRxmsbshift(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxconf1FieldRxmsbshiftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxconf1FieldRxmsbshiftMask)
	}
}

// RegisterTxconf1Type I2S TX configure register 1
type RegisterTxconf1Type uint32

func (r *RegisterTxconf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxconf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxconf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxconf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxconf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxconf1FieldTxtdmwswidthShift = 0
	RegisterTxconf1FieldTxtdmwswidthMask  = 0x7f
)

// GetTxtdmwswidth The width of tx_ws_out in TDM mode is (I2S_TX_TDM_WS_WIDTH[6:0] +1) * T_bck
func (r *RegisterTxconf1Type) GetTxtdmwswidth() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxconf1FieldTxtdmwswidthMask) >> RegisterTxconf1FieldTxtdmwswidthShift)
}

// SetTxtdmwswidth The width of tx_ws_out in TDM mode is (I2S_TX_TDM_WS_WIDTH[6:0] +1) * T_bck
func (r *RegisterTxconf1Type) SetTxtdmwswidth(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxconf1FieldTxtdmwswidthMask)|(uint32(value)<<RegisterTxconf1FieldTxtdmwswidthShift))
}

const (
	RegisterTxconf1FieldTxbckdivnumShift = 7
	RegisterTxconf1FieldTxbckdivnumMask  = 0x1f80
)

// GetTxbckdivnum Bit clock configuration bits in transmitter mode.
func (r *RegisterTxconf1Type) GetTxbckdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxconf1FieldTxbckdivnumMask) >> RegisterTxconf1FieldTxbckdivnumShift)
}

// SetTxbckdivnum Bit clock configuration bits in transmitter mode.
func (r *RegisterTxconf1Type) SetTxbckdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxconf1FieldTxbckdivnumMask)|(uint32(value)<<RegisterTxconf1FieldTxbckdivnumShift))
}

const (
	RegisterTxconf1FieldTxbitsmodShift = 13
	RegisterTxconf1FieldTxbitsmodMask  = 0x3e000
)

// GetTxbitsmod Set the bits to configure the valid data bit length of I2S transmitter channel. 7: all the valid channel data is in 8-bit-mode. 15: all the valid channel data is in 16-bit-mode. 23: all the valid channel data is in 24-bit-mode. 31:all the valid channel data is in 32-bit-mode.
func (r *RegisterTxconf1Type) GetTxbitsmod() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxconf1FieldTxbitsmodMask) >> RegisterTxconf1FieldTxbitsmodShift)
}

// SetTxbitsmod Set the bits to configure the valid data bit length of I2S transmitter channel. 7: all the valid channel data is in 8-bit-mode. 15: all the valid channel data is in 16-bit-mode. 23: all the valid channel data is in 24-bit-mode. 31:all the valid channel data is in 32-bit-mode.
func (r *RegisterTxconf1Type) SetTxbitsmod(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxconf1FieldTxbitsmodMask)|(uint32(value)<<RegisterTxconf1FieldTxbitsmodShift))
}

const (
	RegisterTxconf1FieldTxhalfsamplebitsShift = 18
	RegisterTxconf1FieldTxhalfsamplebitsMask  = 0xfc0000
)

// GetTxhalfsamplebits I2S Tx half sample bits -1.
func (r *RegisterTxconf1Type) GetTxhalfsamplebits() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxconf1FieldTxhalfsamplebitsMask) >> RegisterTxconf1FieldTxhalfsamplebitsShift)
}

// SetTxhalfsamplebits I2S Tx half sample bits -1.
func (r *RegisterTxconf1Type) SetTxhalfsamplebits(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxconf1FieldTxhalfsamplebitsMask)|(uint32(value)<<RegisterTxconf1FieldTxhalfsamplebitsShift))
}

const (
	RegisterTxconf1FieldTxtdmchanbitsShift = 24
	RegisterTxconf1FieldTxtdmchanbitsMask  = 0x1f000000
)

// GetTxtdmchanbits The Tx bit number for each channel minus 1in TDM mode.
func (r *RegisterTxconf1Type) GetTxtdmchanbits() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxconf1FieldTxtdmchanbitsMask) >> RegisterTxconf1FieldTxtdmchanbitsShift)
}

// SetTxtdmchanbits The Tx bit number for each channel minus 1in TDM mode.
func (r *RegisterTxconf1Type) SetTxtdmchanbits(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxconf1FieldTxtdmchanbitsMask)|(uint32(value)<<RegisterTxconf1FieldTxtdmchanbitsShift))
}

const (
	RegisterTxconf1FieldTxmsbshiftShift = 29
	RegisterTxconf1FieldTxmsbshiftMask  = 0x20000000
)

// GetTxmsbshift Set this bit to enable transmitter in Phillips standard mode
func (r *RegisterTxconf1Type) GetTxmsbshift() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconf1FieldTxmsbshiftMask) != 0
}

// SetTxmsbshift Set this bit to enable transmitter in Phillips standard mode
func (r *RegisterTxconf1Type) SetTxmsbshift(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxconf1FieldTxmsbshiftMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxconf1FieldTxmsbshiftMask)
	}
}

const (
	RegisterTxconf1FieldTxbcknodlyShift = 30
	RegisterTxconf1FieldTxbcknodlyMask  = 0x40000000
)

// GetTxbcknodly 1: BCK is not delayed to generate pos/neg edge in master mode. 0: BCK is delayed to generate pos/neg edge in master mode.
func (r *RegisterTxconf1Type) GetTxbcknodly() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxconf1FieldTxbcknodlyMask) != 0
}

// SetTxbcknodly 1: BCK is not delayed to generate pos/neg edge in master mode. 0: BCK is delayed to generate pos/neg edge in master mode.
func (r *RegisterTxconf1Type) SetTxbcknodly(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxconf1FieldTxbcknodlyMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxconf1FieldTxbcknodlyMask)
	}
}

// RegisterRxclkmconfType I2S RX clock configure register
type RegisterRxclkmconfType uint32

func (r *RegisterRxclkmconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxclkmconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxclkmconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxclkmconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxclkmconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxclkmconfFieldRxclkmdivnumShift = 0
	RegisterRxclkmconfFieldRxclkmdivnumMask  = 0xff
)

// GetRxclkmdivnum Integral I2S clock divider value
func (r *RegisterRxclkmconfType) GetRxclkmdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxclkmconfFieldRxclkmdivnumMask) >> RegisterRxclkmconfFieldRxclkmdivnumShift)
}

// SetRxclkmdivnum Integral I2S clock divider value
func (r *RegisterRxclkmconfType) SetRxclkmdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxclkmconfFieldRxclkmdivnumMask)|(uint32(value)<<RegisterRxclkmconfFieldRxclkmdivnumShift))
}

const (
	RegisterRxclkmconfFieldRxclkactiveShift = 26
	RegisterRxclkmconfFieldRxclkactiveMask  = 0x4000000
)

// GetRxclkactive I2S Rx module clock enable signal.
func (r *RegisterRxclkmconfType) GetRxclkactive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxclkmconfFieldRxclkactiveMask) != 0
}

// SetRxclkactive I2S Rx module clock enable signal.
func (r *RegisterRxclkmconfType) SetRxclkactive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxclkmconfFieldRxclkactiveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxclkmconfFieldRxclkactiveMask)
	}
}

const (
	RegisterRxclkmconfFieldRxclkselShift = 27
	RegisterRxclkmconfFieldRxclkselMask  = 0x18000000
)

// GetRxclksel Select I2S Rx module source clock. 0: no clock. 1: APLL. 2: CLK160. 3: I2S_MCLK_in.
func (r *RegisterRxclkmconfType) GetRxclksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxclkmconfFieldRxclkselMask) >> RegisterRxclkmconfFieldRxclkselShift)
}

// SetRxclksel Select I2S Rx module source clock. 0: no clock. 1: APLL. 2: CLK160. 3: I2S_MCLK_in.
func (r *RegisterRxclkmconfType) SetRxclksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxclkmconfFieldRxclkselMask)|(uint32(value)<<RegisterRxclkmconfFieldRxclkselShift))
}

const (
	RegisterRxclkmconfFieldMclkselShift = 29
	RegisterRxclkmconfFieldMclkselMask  = 0x20000000
)

// GetMclksel 0: UseI2S Tx module clock as I2S_MCLK_OUT. 1: UseI2S Rx module clock as I2S_MCLK_OUT.
func (r *RegisterRxclkmconfType) GetMclksel() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxclkmconfFieldMclkselMask) != 0
}

// SetMclksel 0: UseI2S Tx module clock as I2S_MCLK_OUT. 1: UseI2S Rx module clock as I2S_MCLK_OUT.
func (r *RegisterRxclkmconfType) SetMclksel(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxclkmconfFieldMclkselMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxclkmconfFieldMclkselMask)
	}
}

// RegisterTxclkmconfType I2S TX clock configure register
type RegisterTxclkmconfType uint32

func (r *RegisterTxclkmconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxclkmconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxclkmconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxclkmconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxclkmconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxclkmconfFieldTxclkmdivnumShift = 0
	RegisterTxclkmconfFieldTxclkmdivnumMask  = 0xff
)

// GetTxclkmdivnum Integral I2S TX clock divider value. f_I2S_CLK = f_I2S_CLK_S/(N+b/a). There will be (a-b) * n-div and b * (n+1)-div. So the average combination will be: for b <= a/2, z * [x * n-div + (n+1)-div] + y * n-div. For b > a/2, z * [n-div + x * (n+1)-div] + y * (n+1)-div.
func (r *RegisterTxclkmconfType) GetTxclkmdivnum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxclkmconfFieldTxclkmdivnumMask) >> RegisterTxclkmconfFieldTxclkmdivnumShift)
}

// SetTxclkmdivnum Integral I2S TX clock divider value. f_I2S_CLK = f_I2S_CLK_S/(N+b/a). There will be (a-b) * n-div and b * (n+1)-div. So the average combination will be: for b <= a/2, z * [x * n-div + (n+1)-div] + y * n-div. For b > a/2, z * [n-div + x * (n+1)-div] + y * (n+1)-div.
func (r *RegisterTxclkmconfType) SetTxclkmdivnum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxclkmconfFieldTxclkmdivnumMask)|(uint32(value)<<RegisterTxclkmconfFieldTxclkmdivnumShift))
}

const (
	RegisterTxclkmconfFieldTxclkactiveShift = 26
	RegisterTxclkmconfFieldTxclkactiveMask  = 0x4000000
)

// GetTxclkactive I2S Tx module clock enable signal.
func (r *RegisterTxclkmconfType) GetTxclkactive() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxclkmconfFieldTxclkactiveMask) != 0
}

// SetTxclkactive I2S Tx module clock enable signal.
func (r *RegisterTxclkmconfType) SetTxclkactive(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxclkmconfFieldTxclkactiveMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxclkmconfFieldTxclkactiveMask)
	}
}

const (
	RegisterTxclkmconfFieldTxclkselShift = 27
	RegisterTxclkmconfFieldTxclkselMask  = 0x18000000
)

// GetTxclksel Select I2S Tx module source clock. 0: XTAL clock. 1: APLL. 2: CLK160. 3: I2S_MCLK_in.
func (r *RegisterTxclkmconfType) GetTxclksel() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxclkmconfFieldTxclkselMask) >> RegisterTxclkmconfFieldTxclkselShift)
}

// SetTxclksel Select I2S Tx module source clock. 0: XTAL clock. 1: APLL. 2: CLK160. 3: I2S_MCLK_in.
func (r *RegisterTxclkmconfType) SetTxclksel(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxclkmconfFieldTxclkselMask)|(uint32(value)<<RegisterTxclkmconfFieldTxclkselShift))
}

const (
	RegisterTxclkmconfFieldClkenShift = 29
	RegisterTxclkmconfFieldClkenMask  = 0x20000000
)

// GetClken Set this bit to enable clk gate
func (r *RegisterTxclkmconfType) GetClken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxclkmconfFieldClkenMask) != 0
}

// SetClken Set this bit to enable clk gate
func (r *RegisterTxclkmconfType) SetClken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxclkmconfFieldClkenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxclkmconfFieldClkenMask)
	}
}

// RegisterRxclkmdivconfType I2S RX module clock divider configure register
type RegisterRxclkmdivconfType uint32

func (r *RegisterRxclkmdivconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxclkmdivconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxclkmdivconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxclkmdivconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxclkmdivconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxclkmdivconfFieldRxclkmdivzShift = 0
	RegisterRxclkmdivconfFieldRxclkmdivzMask  = 0x1ff
)

// GetRxclkmdivz For b <= a/2, the value of I2S_RX_CLKM_DIV_Z is b. For b > a/2, the value of I2S_RX_CLKM_DIV_Z is (a-b).
func (r *RegisterRxclkmdivconfType) GetRxclkmdivz() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxclkmdivconfFieldRxclkmdivzMask) >> RegisterRxclkmdivconfFieldRxclkmdivzShift)
}

// SetRxclkmdivz For b <= a/2, the value of I2S_RX_CLKM_DIV_Z is b. For b > a/2, the value of I2S_RX_CLKM_DIV_Z is (a-b).
func (r *RegisterRxclkmdivconfType) SetRxclkmdivz(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxclkmdivconfFieldRxclkmdivzMask)|(uint32(value)<<RegisterRxclkmdivconfFieldRxclkmdivzShift))
}

const (
	RegisterRxclkmdivconfFieldRxclkmdivyShift = 9
	RegisterRxclkmdivconfFieldRxclkmdivyMask  = 0x3fe00
)

// GetRxclkmdivy For b <= a/2, the value of I2S_RX_CLKM_DIV_Y is (a%b) . For b > a/2, the value of I2S_RX_CLKM_DIV_Y is (a%(a-b)).
func (r *RegisterRxclkmdivconfType) GetRxclkmdivy() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxclkmdivconfFieldRxclkmdivyMask) >> RegisterRxclkmdivconfFieldRxclkmdivyShift)
}

// SetRxclkmdivy For b <= a/2, the value of I2S_RX_CLKM_DIV_Y is (a%b) . For b > a/2, the value of I2S_RX_CLKM_DIV_Y is (a%(a-b)).
func (r *RegisterRxclkmdivconfType) SetRxclkmdivy(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxclkmdivconfFieldRxclkmdivyMask)|(uint32(value)<<RegisterRxclkmdivconfFieldRxclkmdivyShift))
}

const (
	RegisterRxclkmdivconfFieldRxclkmdivxShift = 18
	RegisterRxclkmdivconfFieldRxclkmdivxMask  = 0x7fc0000
)

// GetRxclkmdivx For b <= a/2, the value of I2S_RX_CLKM_DIV_X is (a/b) - 1. For b > a/2, the value of I2S_RX_CLKM_DIV_X is (a/(a-b)) - 1.
func (r *RegisterRxclkmdivconfType) GetRxclkmdivx() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxclkmdivconfFieldRxclkmdivxMask) >> RegisterRxclkmdivconfFieldRxclkmdivxShift)
}

// SetRxclkmdivx For b <= a/2, the value of I2S_RX_CLKM_DIV_X is (a/b) - 1. For b > a/2, the value of I2S_RX_CLKM_DIV_X is (a/(a-b)) - 1.
func (r *RegisterRxclkmdivconfType) SetRxclkmdivx(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxclkmdivconfFieldRxclkmdivxMask)|(uint32(value)<<RegisterRxclkmdivconfFieldRxclkmdivxShift))
}

const (
	RegisterRxclkmdivconfFieldRxclkmdivyn1Shift = 27
	RegisterRxclkmdivconfFieldRxclkmdivyn1Mask  = 0x8000000
)

// GetRxclkmdivyn1 For b <= a/2, the value of I2S_RX_CLKM_DIV_YN1 is 0 . For b > a/2, the value of I2S_RX_CLKM_DIV_YN1 is 1.
func (r *RegisterRxclkmdivconfType) GetRxclkmdivyn1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxclkmdivconfFieldRxclkmdivyn1Mask) != 0
}

// SetRxclkmdivyn1 For b <= a/2, the value of I2S_RX_CLKM_DIV_YN1 is 0 . For b > a/2, the value of I2S_RX_CLKM_DIV_YN1 is 1.
func (r *RegisterRxclkmdivconfType) SetRxclkmdivyn1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxclkmdivconfFieldRxclkmdivyn1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxclkmdivconfFieldRxclkmdivyn1Mask)
	}
}

// RegisterTxclkmdivconfType I2S TX module clock divider configure register
type RegisterTxclkmdivconfType uint32

func (r *RegisterTxclkmdivconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxclkmdivconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxclkmdivconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxclkmdivconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxclkmdivconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxclkmdivconfFieldTxclkmdivzShift = 0
	RegisterTxclkmdivconfFieldTxclkmdivzMask  = 0x1ff
)

// GetTxclkmdivz For b <= a/2, the value of I2S_TX_CLKM_DIV_Z is b. For b > a/2, the value of I2S_TX_CLKM_DIV_Z is (a-b).
func (r *RegisterTxclkmdivconfType) GetTxclkmdivz() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTxclkmdivconfFieldTxclkmdivzMask) >> RegisterTxclkmdivconfFieldTxclkmdivzShift)
}

// SetTxclkmdivz For b <= a/2, the value of I2S_TX_CLKM_DIV_Z is b. For b > a/2, the value of I2S_TX_CLKM_DIV_Z is (a-b).
func (r *RegisterTxclkmdivconfType) SetTxclkmdivz(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxclkmdivconfFieldTxclkmdivzMask)|(uint32(value)<<RegisterTxclkmdivconfFieldTxclkmdivzShift))
}

const (
	RegisterTxclkmdivconfFieldTxclkmdivyShift = 9
	RegisterTxclkmdivconfFieldTxclkmdivyMask  = 0x3fe00
)

// GetTxclkmdivy For b <= a/2, the value of I2S_TX_CLKM_DIV_Y is (a%b) . For b > a/2, the value of I2S_TX_CLKM_DIV_Y is (a%(a-b)).
func (r *RegisterTxclkmdivconfType) GetTxclkmdivy() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTxclkmdivconfFieldTxclkmdivyMask) >> RegisterTxclkmdivconfFieldTxclkmdivyShift)
}

// SetTxclkmdivy For b <= a/2, the value of I2S_TX_CLKM_DIV_Y is (a%b) . For b > a/2, the value of I2S_TX_CLKM_DIV_Y is (a%(a-b)).
func (r *RegisterTxclkmdivconfType) SetTxclkmdivy(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxclkmdivconfFieldTxclkmdivyMask)|(uint32(value)<<RegisterTxclkmdivconfFieldTxclkmdivyShift))
}

const (
	RegisterTxclkmdivconfFieldTxclkmdivxShift = 18
	RegisterTxclkmdivconfFieldTxclkmdivxMask  = 0x7fc0000
)

// GetTxclkmdivx For b <= a/2, the value of I2S_TX_CLKM_DIV_X is (a/b) - 1. For b > a/2, the value of I2S_TX_CLKM_DIV_X is (a/(a-b)) - 1.
func (r *RegisterTxclkmdivconfType) GetTxclkmdivx() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTxclkmdivconfFieldTxclkmdivxMask) >> RegisterTxclkmdivconfFieldTxclkmdivxShift)
}

// SetTxclkmdivx For b <= a/2, the value of I2S_TX_CLKM_DIV_X is (a/b) - 1. For b > a/2, the value of I2S_TX_CLKM_DIV_X is (a/(a-b)) - 1.
func (r *RegisterTxclkmdivconfType) SetTxclkmdivx(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxclkmdivconfFieldTxclkmdivxMask)|(uint32(value)<<RegisterTxclkmdivconfFieldTxclkmdivxShift))
}

const (
	RegisterTxclkmdivconfFieldTxclkmdivyn1Shift = 27
	RegisterTxclkmdivconfFieldTxclkmdivyn1Mask  = 0x8000000
)

// GetTxclkmdivyn1 For b <= a/2, the value of I2S_TX_CLKM_DIV_YN1 is 0 . For b > a/2, the value of I2S_TX_CLKM_DIV_YN1 is 1.
func (r *RegisterTxclkmdivconfType) GetTxclkmdivyn1() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxclkmdivconfFieldTxclkmdivyn1Mask) != 0
}

// SetTxclkmdivyn1 For b <= a/2, the value of I2S_TX_CLKM_DIV_YN1 is 0 . For b > a/2, the value of I2S_TX_CLKM_DIV_YN1 is 1.
func (r *RegisterTxclkmdivconfType) SetTxclkmdivyn1(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxclkmdivconfFieldTxclkmdivyn1Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxclkmdivconfFieldTxclkmdivyn1Mask)
	}
}

// RegisterTxpcm2pdmconfType I2S TX PCM2PDM configuration register
type RegisterTxpcm2pdmconfType uint32

func (r *RegisterTxpcm2pdmconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxpcm2pdmconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxpcm2pdmconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxpcm2pdmconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxpcm2pdmconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxpcm2pdmconfFieldTxpdmhpbypassShift = 0
	RegisterTxpcm2pdmconfFieldTxpdmhpbypassMask  = 0x1
)

// GetTxpdmhpbypass I2S TX PDM bypass hp filter or not. The option has been removed.
func (r *RegisterTxpcm2pdmconfType) GetTxpdmhpbypass() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxpcm2pdmconfFieldTxpdmhpbypassMask) != 0
}

// SetTxpdmhpbypass I2S TX PDM bypass hp filter or not. The option has been removed.
func (r *RegisterTxpcm2pdmconfType) SetTxpdmhpbypass(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxpcm2pdmconfFieldTxpdmhpbypassMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxpcm2pdmconfFieldTxpdmhpbypassMask)
	}
}

const (
	RegisterTxpcm2pdmconfFieldTxpdmsincosr2Shift = 1
	RegisterTxpcm2pdmconfFieldTxpdmsincosr2Mask  = 0x1e
)

// GetTxpdmsincosr2 I2S TX PDM OSR2 value
func (r *RegisterTxpcm2pdmconfType) GetTxpdmsincosr2() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxpcm2pdmconfFieldTxpdmsincosr2Mask) >> RegisterTxpcm2pdmconfFieldTxpdmsincosr2Shift)
}

// SetTxpdmsincosr2 I2S TX PDM OSR2 value
func (r *RegisterTxpcm2pdmconfType) SetTxpdmsincosr2(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxpcm2pdmconfFieldTxpdmsincosr2Mask)|(uint32(value)<<RegisterTxpcm2pdmconfFieldTxpdmsincosr2Shift))
}

const (
	RegisterTxpcm2pdmconfFieldTxpdmprescaleShift = 5
	RegisterTxpcm2pdmconfFieldTxpdmprescaleMask  = 0x1fe0
)

// GetTxpdmprescale I2S TX PDM prescale for sigmadelta
func (r *RegisterTxpcm2pdmconfType) GetTxpdmprescale() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxpcm2pdmconfFieldTxpdmprescaleMask) >> RegisterTxpcm2pdmconfFieldTxpdmprescaleShift)
}

// SetTxpdmprescale I2S TX PDM prescale for sigmadelta
func (r *RegisterTxpcm2pdmconfType) SetTxpdmprescale(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxpcm2pdmconfFieldTxpdmprescaleMask)|(uint32(value)<<RegisterTxpcm2pdmconfFieldTxpdmprescaleShift))
}

const (
	RegisterTxpcm2pdmconfFieldTxpdmhpinshiftShift = 13
	RegisterTxpcm2pdmconfFieldTxpdmhpinshiftMask  = 0x6000
)

// GetTxpdmhpinshift I2S TX PDM sigmadelta scale shift number: 0:/2 , 1:x1 , 2:x2 , 3: x4
func (r *RegisterTxpcm2pdmconfType) GetTxpdmhpinshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxpcm2pdmconfFieldTxpdmhpinshiftMask) >> RegisterTxpcm2pdmconfFieldTxpdmhpinshiftShift)
}

// SetTxpdmhpinshift I2S TX PDM sigmadelta scale shift number: 0:/2 , 1:x1 , 2:x2 , 3: x4
func (r *RegisterTxpcm2pdmconfType) SetTxpdmhpinshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxpcm2pdmconfFieldTxpdmhpinshiftMask)|(uint32(value)<<RegisterTxpcm2pdmconfFieldTxpdmhpinshiftShift))
}

const (
	RegisterTxpcm2pdmconfFieldTxpdmlpinshiftShift = 15
	RegisterTxpcm2pdmconfFieldTxpdmlpinshiftMask  = 0x18000
)

// GetTxpdmlpinshift I2S TX PDM sigmadelta scale shift number: 0:/2 , 1:x1 , 2:x2 , 3: x4
func (r *RegisterTxpcm2pdmconfType) GetTxpdmlpinshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxpcm2pdmconfFieldTxpdmlpinshiftMask) >> RegisterTxpcm2pdmconfFieldTxpdmlpinshiftShift)
}

// SetTxpdmlpinshift I2S TX PDM sigmadelta scale shift number: 0:/2 , 1:x1 , 2:x2 , 3: x4
func (r *RegisterTxpcm2pdmconfType) SetTxpdmlpinshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxpcm2pdmconfFieldTxpdmlpinshiftMask)|(uint32(value)<<RegisterTxpcm2pdmconfFieldTxpdmlpinshiftShift))
}

const (
	RegisterTxpcm2pdmconfFieldTxpdmsincinshiftShift = 17
	RegisterTxpcm2pdmconfFieldTxpdmsincinshiftMask  = 0x60000
)

// GetTxpdmsincinshift I2S TX PDM sigmadelta scale shift number: 0:/2 , 1:x1 , 2:x2 , 3: x4
func (r *RegisterTxpcm2pdmconfType) GetTxpdmsincinshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxpcm2pdmconfFieldTxpdmsincinshiftMask) >> RegisterTxpcm2pdmconfFieldTxpdmsincinshiftShift)
}

// SetTxpdmsincinshift I2S TX PDM sigmadelta scale shift number: 0:/2 , 1:x1 , 2:x2 , 3: x4
func (r *RegisterTxpcm2pdmconfType) SetTxpdmsincinshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxpcm2pdmconfFieldTxpdmsincinshiftMask)|(uint32(value)<<RegisterTxpcm2pdmconfFieldTxpdmsincinshiftShift))
}

const (
	RegisterTxpcm2pdmconfFieldTxpdmsigmadeltainshiftShift = 19
	RegisterTxpcm2pdmconfFieldTxpdmsigmadeltainshiftMask  = 0x180000
)

// GetTxpdmsigmadeltainshift I2S TX PDM sigmadelta scale shift number: 0:/2 , 1:x1 , 2:x2 , 3: x4
func (r *RegisterTxpcm2pdmconfType) GetTxpdmsigmadeltainshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxpcm2pdmconfFieldTxpdmsigmadeltainshiftMask) >> RegisterTxpcm2pdmconfFieldTxpdmsigmadeltainshiftShift)
}

// SetTxpdmsigmadeltainshift I2S TX PDM sigmadelta scale shift number: 0:/2 , 1:x1 , 2:x2 , 3: x4
func (r *RegisterTxpcm2pdmconfType) SetTxpdmsigmadeltainshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxpcm2pdmconfFieldTxpdmsigmadeltainshiftMask)|(uint32(value)<<RegisterTxpcm2pdmconfFieldTxpdmsigmadeltainshiftShift))
}

const (
	RegisterTxpcm2pdmconfFieldTxpdmsigmadeltadither2Shift = 21
	RegisterTxpcm2pdmconfFieldTxpdmsigmadeltadither2Mask  = 0x200000
)

// GetTxpdmsigmadeltadither2 I2S TX PDM sigmadelta dither2 value
func (r *RegisterTxpcm2pdmconfType) GetTxpdmsigmadeltadither2() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxpcm2pdmconfFieldTxpdmsigmadeltadither2Mask) != 0
}

// SetTxpdmsigmadeltadither2 I2S TX PDM sigmadelta dither2 value
func (r *RegisterTxpcm2pdmconfType) SetTxpdmsigmadeltadither2(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxpcm2pdmconfFieldTxpdmsigmadeltadither2Mask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxpcm2pdmconfFieldTxpdmsigmadeltadither2Mask)
	}
}

const (
	RegisterTxpcm2pdmconfFieldTxpdmsigmadeltaditherShift = 22
	RegisterTxpcm2pdmconfFieldTxpdmsigmadeltaditherMask  = 0x400000
)

// GetTxpdmsigmadeltadither I2S TX PDM sigmadelta dither value
func (r *RegisterTxpcm2pdmconfType) GetTxpdmsigmadeltadither() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxpcm2pdmconfFieldTxpdmsigmadeltaditherMask) != 0
}

// SetTxpdmsigmadeltadither I2S TX PDM sigmadelta dither value
func (r *RegisterTxpcm2pdmconfType) SetTxpdmsigmadeltadither(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxpcm2pdmconfFieldTxpdmsigmadeltaditherMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxpcm2pdmconfFieldTxpdmsigmadeltaditherMask)
	}
}

const (
	RegisterTxpcm2pdmconfFieldTxpdmdac2outenShift = 23
	RegisterTxpcm2pdmconfFieldTxpdmdac2outenMask  = 0x800000
)

// GetTxpdmdac2outen I2S TX PDM dac mode enable
func (r *RegisterTxpcm2pdmconfType) GetTxpdmdac2outen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxpcm2pdmconfFieldTxpdmdac2outenMask) != 0
}

// SetTxpdmdac2outen I2S TX PDM dac mode enable
func (r *RegisterTxpcm2pdmconfType) SetTxpdmdac2outen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxpcm2pdmconfFieldTxpdmdac2outenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxpcm2pdmconfFieldTxpdmdac2outenMask)
	}
}

const (
	RegisterTxpcm2pdmconfFieldTxpdmdacmodeenShift = 24
	RegisterTxpcm2pdmconfFieldTxpdmdacmodeenMask  = 0x1000000
)

// GetTxpdmdacmodeen I2S TX PDM dac 2channel enable
func (r *RegisterTxpcm2pdmconfType) GetTxpdmdacmodeen() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxpcm2pdmconfFieldTxpdmdacmodeenMask) != 0
}

// SetTxpdmdacmodeen I2S TX PDM dac 2channel enable
func (r *RegisterTxpcm2pdmconfType) SetTxpdmdacmodeen(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxpcm2pdmconfFieldTxpdmdacmodeenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxpcm2pdmconfFieldTxpdmdacmodeenMask)
	}
}

const (
	RegisterTxpcm2pdmconfFieldPcm2pdmconvenShift = 25
	RegisterTxpcm2pdmconfFieldPcm2pdmconvenMask  = 0x2000000
)

// GetPcm2pdmconven I2S TX PDM Converter enable
func (r *RegisterTxpcm2pdmconfType) GetPcm2pdmconven() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxpcm2pdmconfFieldPcm2pdmconvenMask) != 0
}

// SetPcm2pdmconven I2S TX PDM Converter enable
func (r *RegisterTxpcm2pdmconfType) SetPcm2pdmconven(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxpcm2pdmconfFieldPcm2pdmconvenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxpcm2pdmconfFieldPcm2pdmconvenMask)
	}
}

// RegisterTxpcm2pdmconf1Type I2S TX PCM2PDM configuration register
type RegisterTxpcm2pdmconf1Type uint32

func (r *RegisterTxpcm2pdmconf1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxpcm2pdmconf1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxpcm2pdmconf1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxpcm2pdmconf1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxpcm2pdmconf1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxpcm2pdmconf1FieldTxpdmfpShift = 0
	RegisterTxpcm2pdmconf1FieldTxpdmfpMask  = 0x3ff
)

// GetTxpdmfp I2S TX PDM Fp
func (r *RegisterTxpcm2pdmconf1Type) GetTxpdmfp() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTxpcm2pdmconf1FieldTxpdmfpMask) >> RegisterTxpcm2pdmconf1FieldTxpdmfpShift)
}

// SetTxpdmfp I2S TX PDM Fp
func (r *RegisterTxpcm2pdmconf1Type) SetTxpdmfp(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxpcm2pdmconf1FieldTxpdmfpMask)|(uint32(value)<<RegisterTxpcm2pdmconf1FieldTxpdmfpShift))
}

const (
	RegisterTxpcm2pdmconf1FieldTxpdmfsShift = 10
	RegisterTxpcm2pdmconf1FieldTxpdmfsMask  = 0xffc00
)

// GetTxpdmfs I2S TX PDM Fs
func (r *RegisterTxpcm2pdmconf1Type) GetTxpdmfs() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterTxpcm2pdmconf1FieldTxpdmfsMask) >> RegisterTxpcm2pdmconf1FieldTxpdmfsShift)
}

// SetTxpdmfs I2S TX PDM Fs
func (r *RegisterTxpcm2pdmconf1Type) SetTxpdmfs(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxpcm2pdmconf1FieldTxpdmfsMask)|(uint32(value)<<RegisterTxpcm2pdmconf1FieldTxpdmfsShift))
}

const (
	RegisterTxpcm2pdmconf1FieldTxiirhpmult125Shift = 20
	RegisterTxpcm2pdmconf1FieldTxiirhpmult125Mask  = 0x700000
)

// GetTxiirhpmult125 The fourth parameter of PDM TX IIR_HP filter stage 2 is (504 + I2S_TX_IIR_HP_MULT12_5[2:0])
func (r *RegisterTxpcm2pdmconf1Type) GetTxiirhpmult125() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxpcm2pdmconf1FieldTxiirhpmult125Mask) >> RegisterTxpcm2pdmconf1FieldTxiirhpmult125Shift)
}

// SetTxiirhpmult125 The fourth parameter of PDM TX IIR_HP filter stage 2 is (504 + I2S_TX_IIR_HP_MULT12_5[2:0])
func (r *RegisterTxpcm2pdmconf1Type) SetTxiirhpmult125(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxpcm2pdmconf1FieldTxiirhpmult125Mask)|(uint32(value)<<RegisterTxpcm2pdmconf1FieldTxiirhpmult125Shift))
}

const (
	RegisterTxpcm2pdmconf1FieldTxiirhpmult120Shift = 23
	RegisterTxpcm2pdmconf1FieldTxiirhpmult120Mask  = 0x3800000
)

// GetTxiirhpmult120 The fourth parameter of PDM TX IIR_HP filter stage 1 is (504 + I2S_TX_IIR_HP_MULT12_0[2:0])
func (r *RegisterTxpcm2pdmconf1Type) GetTxiirhpmult120() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxpcm2pdmconf1FieldTxiirhpmult120Mask) >> RegisterTxpcm2pdmconf1FieldTxiirhpmult120Shift)
}

// SetTxiirhpmult120 The fourth parameter of PDM TX IIR_HP filter stage 1 is (504 + I2S_TX_IIR_HP_MULT12_0[2:0])
func (r *RegisterTxpcm2pdmconf1Type) SetTxiirhpmult120(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxpcm2pdmconf1FieldTxiirhpmult120Mask)|(uint32(value)<<RegisterTxpcm2pdmconf1FieldTxiirhpmult120Shift))
}

// RegisterRxtdmctrlType I2S TX TDM mode control register
type RegisterRxtdmctrlType uint32

func (r *RegisterRxtdmctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxtdmctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxtdmctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxtdmctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxtdmctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxtdmctrlFieldRxtdmpdmchan0enShift = 0
	RegisterRxtdmctrlFieldRxtdmpdmchan0enMask  = 0x1
)

// GetRxtdmpdmchan0en 1: Enable the valid data input of I2S RX TDM or PDM channel 0. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) GetRxtdmpdmchan0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtdmctrlFieldRxtdmpdmchan0enMask) != 0
}

// SetRxtdmpdmchan0en 1: Enable the valid data input of I2S RX TDM or PDM channel 0. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) SetRxtdmpdmchan0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxtdmctrlFieldRxtdmpdmchan0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxtdmctrlFieldRxtdmpdmchan0enMask)
	}
}

const (
	RegisterRxtdmctrlFieldRxtdmpdmchan1enShift = 1
	RegisterRxtdmctrlFieldRxtdmpdmchan1enMask  = 0x2
)

// GetRxtdmpdmchan1en 1: Enable the valid data input of I2S RX TDM or PDM channel 1. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) GetRxtdmpdmchan1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtdmctrlFieldRxtdmpdmchan1enMask) != 0
}

// SetRxtdmpdmchan1en 1: Enable the valid data input of I2S RX TDM or PDM channel 1. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) SetRxtdmpdmchan1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxtdmctrlFieldRxtdmpdmchan1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxtdmctrlFieldRxtdmpdmchan1enMask)
	}
}

const (
	RegisterRxtdmctrlFieldRxtdmpdmchan2enShift = 2
	RegisterRxtdmctrlFieldRxtdmpdmchan2enMask  = 0x4
)

// GetRxtdmpdmchan2en 1: Enable the valid data input of I2S RX TDM or PDM channel 2. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) GetRxtdmpdmchan2en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtdmctrlFieldRxtdmpdmchan2enMask) != 0
}

// SetRxtdmpdmchan2en 1: Enable the valid data input of I2S RX TDM or PDM channel 2. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) SetRxtdmpdmchan2en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxtdmctrlFieldRxtdmpdmchan2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxtdmctrlFieldRxtdmpdmchan2enMask)
	}
}

const (
	RegisterRxtdmctrlFieldRxtdmpdmchan3enShift = 3
	RegisterRxtdmctrlFieldRxtdmpdmchan3enMask  = 0x8
)

// GetRxtdmpdmchan3en 1: Enable the valid data input of I2S RX TDM or PDM channel 3. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) GetRxtdmpdmchan3en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtdmctrlFieldRxtdmpdmchan3enMask) != 0
}

// SetRxtdmpdmchan3en 1: Enable the valid data input of I2S RX TDM or PDM channel 3. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) SetRxtdmpdmchan3en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxtdmctrlFieldRxtdmpdmchan3enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxtdmctrlFieldRxtdmpdmchan3enMask)
	}
}

const (
	RegisterRxtdmctrlFieldRxtdmpdmchan4enShift = 4
	RegisterRxtdmctrlFieldRxtdmpdmchan4enMask  = 0x10
)

// GetRxtdmpdmchan4en 1: Enable the valid data input of I2S RX TDM or PDM channel 4. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) GetRxtdmpdmchan4en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtdmctrlFieldRxtdmpdmchan4enMask) != 0
}

// SetRxtdmpdmchan4en 1: Enable the valid data input of I2S RX TDM or PDM channel 4. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) SetRxtdmpdmchan4en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxtdmctrlFieldRxtdmpdmchan4enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxtdmctrlFieldRxtdmpdmchan4enMask)
	}
}

const (
	RegisterRxtdmctrlFieldRxtdmpdmchan5enShift = 5
	RegisterRxtdmctrlFieldRxtdmpdmchan5enMask  = 0x20
)

// GetRxtdmpdmchan5en 1: Enable the valid data input of I2S RX TDM or PDM channel 5. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) GetRxtdmpdmchan5en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtdmctrlFieldRxtdmpdmchan5enMask) != 0
}

// SetRxtdmpdmchan5en 1: Enable the valid data input of I2S RX TDM or PDM channel 5. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) SetRxtdmpdmchan5en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxtdmctrlFieldRxtdmpdmchan5enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxtdmctrlFieldRxtdmpdmchan5enMask)
	}
}

const (
	RegisterRxtdmctrlFieldRxtdmpdmchan6enShift = 6
	RegisterRxtdmctrlFieldRxtdmpdmchan6enMask  = 0x40
)

// GetRxtdmpdmchan6en 1: Enable the valid data input of I2S RX TDM or PDM channel 6. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) GetRxtdmpdmchan6en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtdmctrlFieldRxtdmpdmchan6enMask) != 0
}

// SetRxtdmpdmchan6en 1: Enable the valid data input of I2S RX TDM or PDM channel 6. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) SetRxtdmpdmchan6en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxtdmctrlFieldRxtdmpdmchan6enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxtdmctrlFieldRxtdmpdmchan6enMask)
	}
}

const (
	RegisterRxtdmctrlFieldRxtdmpdmchan7enShift = 7
	RegisterRxtdmctrlFieldRxtdmpdmchan7enMask  = 0x80
)

// GetRxtdmpdmchan7en 1: Enable the valid data input of I2S RX TDM or PDM channel 7. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) GetRxtdmpdmchan7en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtdmctrlFieldRxtdmpdmchan7enMask) != 0
}

// SetRxtdmpdmchan7en 1: Enable the valid data input of I2S RX TDM or PDM channel 7. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) SetRxtdmpdmchan7en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxtdmctrlFieldRxtdmpdmchan7enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxtdmctrlFieldRxtdmpdmchan7enMask)
	}
}

const (
	RegisterRxtdmctrlFieldRxtdmchan8enShift = 8
	RegisterRxtdmctrlFieldRxtdmchan8enMask  = 0x100
)

// GetRxtdmchan8en 1: Enable the valid data input of I2S RX TDM channel 8. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) GetRxtdmchan8en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtdmctrlFieldRxtdmchan8enMask) != 0
}

// SetRxtdmchan8en 1: Enable the valid data input of I2S RX TDM channel 8. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) SetRxtdmchan8en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxtdmctrlFieldRxtdmchan8enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxtdmctrlFieldRxtdmchan8enMask)
	}
}

const (
	RegisterRxtdmctrlFieldRxtdmchan9enShift = 9
	RegisterRxtdmctrlFieldRxtdmchan9enMask  = 0x200
)

// GetRxtdmchan9en 1: Enable the valid data input of I2S RX TDM channel 9. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) GetRxtdmchan9en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtdmctrlFieldRxtdmchan9enMask) != 0
}

// SetRxtdmchan9en 1: Enable the valid data input of I2S RX TDM channel 9. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) SetRxtdmchan9en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxtdmctrlFieldRxtdmchan9enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxtdmctrlFieldRxtdmchan9enMask)
	}
}

const (
	RegisterRxtdmctrlFieldRxtdmchan10enShift = 10
	RegisterRxtdmctrlFieldRxtdmchan10enMask  = 0x400
)

// GetRxtdmchan10en 1: Enable the valid data input of I2S RX TDM channel 10. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) GetRxtdmchan10en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtdmctrlFieldRxtdmchan10enMask) != 0
}

// SetRxtdmchan10en 1: Enable the valid data input of I2S RX TDM channel 10. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) SetRxtdmchan10en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxtdmctrlFieldRxtdmchan10enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxtdmctrlFieldRxtdmchan10enMask)
	}
}

const (
	RegisterRxtdmctrlFieldRxtdmchan11enShift = 11
	RegisterRxtdmctrlFieldRxtdmchan11enMask  = 0x800
)

// GetRxtdmchan11en 1: Enable the valid data input of I2S RX TDM channel 11. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) GetRxtdmchan11en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtdmctrlFieldRxtdmchan11enMask) != 0
}

// SetRxtdmchan11en 1: Enable the valid data input of I2S RX TDM channel 11. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) SetRxtdmchan11en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxtdmctrlFieldRxtdmchan11enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxtdmctrlFieldRxtdmchan11enMask)
	}
}

const (
	RegisterRxtdmctrlFieldRxtdmchan12enShift = 12
	RegisterRxtdmctrlFieldRxtdmchan12enMask  = 0x1000
)

// GetRxtdmchan12en 1: Enable the valid data input of I2S RX TDM channel 12. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) GetRxtdmchan12en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtdmctrlFieldRxtdmchan12enMask) != 0
}

// SetRxtdmchan12en 1: Enable the valid data input of I2S RX TDM channel 12. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) SetRxtdmchan12en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxtdmctrlFieldRxtdmchan12enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxtdmctrlFieldRxtdmchan12enMask)
	}
}

const (
	RegisterRxtdmctrlFieldRxtdmchan13enShift = 13
	RegisterRxtdmctrlFieldRxtdmchan13enMask  = 0x2000
)

// GetRxtdmchan13en 1: Enable the valid data input of I2S RX TDM channel 13. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) GetRxtdmchan13en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtdmctrlFieldRxtdmchan13enMask) != 0
}

// SetRxtdmchan13en 1: Enable the valid data input of I2S RX TDM channel 13. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) SetRxtdmchan13en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxtdmctrlFieldRxtdmchan13enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxtdmctrlFieldRxtdmchan13enMask)
	}
}

const (
	RegisterRxtdmctrlFieldRxtdmchan14enShift = 14
	RegisterRxtdmctrlFieldRxtdmchan14enMask  = 0x4000
)

// GetRxtdmchan14en 1: Enable the valid data input of I2S RX TDM channel 14. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) GetRxtdmchan14en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtdmctrlFieldRxtdmchan14enMask) != 0
}

// SetRxtdmchan14en 1: Enable the valid data input of I2S RX TDM channel 14. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) SetRxtdmchan14en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxtdmctrlFieldRxtdmchan14enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxtdmctrlFieldRxtdmchan14enMask)
	}
}

const (
	RegisterRxtdmctrlFieldRxtdmchan15enShift = 15
	RegisterRxtdmctrlFieldRxtdmchan15enMask  = 0x8000
)

// GetRxtdmchan15en 1: Enable the valid data input of I2S RX TDM channel 15. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) GetRxtdmchan15en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterRxtdmctrlFieldRxtdmchan15enMask) != 0
}

// SetRxtdmchan15en 1: Enable the valid data input of I2S RX TDM channel 15. 0: Disable, just input 0 in this channel.
func (r *RegisterRxtdmctrlType) SetRxtdmchan15en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterRxtdmctrlFieldRxtdmchan15enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterRxtdmctrlFieldRxtdmchan15enMask)
	}
}

const (
	RegisterRxtdmctrlFieldRxtdmtotchannumShift = 16
	RegisterRxtdmctrlFieldRxtdmtotchannumMask  = 0xf0000
)

// GetRxtdmtotchannum The total channel number of I2S TX TDM mode.
func (r *RegisterRxtdmctrlType) GetRxtdmtotchannum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxtdmctrlFieldRxtdmtotchannumMask) >> RegisterRxtdmctrlFieldRxtdmtotchannumShift)
}

// SetRxtdmtotchannum The total channel number of I2S TX TDM mode.
func (r *RegisterRxtdmctrlType) SetRxtdmtotchannum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxtdmctrlFieldRxtdmtotchannumMask)|(uint32(value)<<RegisterRxtdmctrlFieldRxtdmtotchannumShift))
}

// RegisterTxtdmctrlType I2S TX TDM mode control register
type RegisterTxtdmctrlType uint32

func (r *RegisterTxtdmctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxtdmctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxtdmctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxtdmctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxtdmctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxtdmctrlFieldTxtdmchan0enShift = 0
	RegisterTxtdmctrlFieldTxtdmchan0enMask  = 0x1
)

// GetTxtdmchan0en 1: Enable the valid data output of I2S TX TDM channel 0. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) GetTxtdmchan0en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmchan0enMask) != 0
}

// SetTxtdmchan0en 1: Enable the valid data output of I2S TX TDM channel 0. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) SetTxtdmchan0en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxtdmctrlFieldTxtdmchan0enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmchan0enMask)
	}
}

const (
	RegisterTxtdmctrlFieldTxtdmchan1enShift = 1
	RegisterTxtdmctrlFieldTxtdmchan1enMask  = 0x2
)

// GetTxtdmchan1en 1: Enable the valid data output of I2S TX TDM channel 1. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) GetTxtdmchan1en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmchan1enMask) != 0
}

// SetTxtdmchan1en 1: Enable the valid data output of I2S TX TDM channel 1. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) SetTxtdmchan1en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxtdmctrlFieldTxtdmchan1enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmchan1enMask)
	}
}

const (
	RegisterTxtdmctrlFieldTxtdmchan2enShift = 2
	RegisterTxtdmctrlFieldTxtdmchan2enMask  = 0x4
)

// GetTxtdmchan2en 1: Enable the valid data output of I2S TX TDM channel 2. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) GetTxtdmchan2en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmchan2enMask) != 0
}

// SetTxtdmchan2en 1: Enable the valid data output of I2S TX TDM channel 2. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) SetTxtdmchan2en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxtdmctrlFieldTxtdmchan2enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmchan2enMask)
	}
}

const (
	RegisterTxtdmctrlFieldTxtdmchan3enShift = 3
	RegisterTxtdmctrlFieldTxtdmchan3enMask  = 0x8
)

// GetTxtdmchan3en 1: Enable the valid data output of I2S TX TDM channel 3. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) GetTxtdmchan3en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmchan3enMask) != 0
}

// SetTxtdmchan3en 1: Enable the valid data output of I2S TX TDM channel 3. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) SetTxtdmchan3en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxtdmctrlFieldTxtdmchan3enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmchan3enMask)
	}
}

const (
	RegisterTxtdmctrlFieldTxtdmchan4enShift = 4
	RegisterTxtdmctrlFieldTxtdmchan4enMask  = 0x10
)

// GetTxtdmchan4en 1: Enable the valid data output of I2S TX TDM channel 4. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) GetTxtdmchan4en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmchan4enMask) != 0
}

// SetTxtdmchan4en 1: Enable the valid data output of I2S TX TDM channel 4. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) SetTxtdmchan4en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxtdmctrlFieldTxtdmchan4enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmchan4enMask)
	}
}

const (
	RegisterTxtdmctrlFieldTxtdmchan5enShift = 5
	RegisterTxtdmctrlFieldTxtdmchan5enMask  = 0x20
)

// GetTxtdmchan5en 1: Enable the valid data output of I2S TX TDM channel 5. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) GetTxtdmchan5en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmchan5enMask) != 0
}

// SetTxtdmchan5en 1: Enable the valid data output of I2S TX TDM channel 5. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) SetTxtdmchan5en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxtdmctrlFieldTxtdmchan5enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmchan5enMask)
	}
}

const (
	RegisterTxtdmctrlFieldTxtdmchan6enShift = 6
	RegisterTxtdmctrlFieldTxtdmchan6enMask  = 0x40
)

// GetTxtdmchan6en 1: Enable the valid data output of I2S TX TDM channel 6. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) GetTxtdmchan6en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmchan6enMask) != 0
}

// SetTxtdmchan6en 1: Enable the valid data output of I2S TX TDM channel 6. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) SetTxtdmchan6en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxtdmctrlFieldTxtdmchan6enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmchan6enMask)
	}
}

const (
	RegisterTxtdmctrlFieldTxtdmchan7enShift = 7
	RegisterTxtdmctrlFieldTxtdmchan7enMask  = 0x80
)

// GetTxtdmchan7en 1: Enable the valid data output of I2S TX TDM channel 7. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) GetTxtdmchan7en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmchan7enMask) != 0
}

// SetTxtdmchan7en 1: Enable the valid data output of I2S TX TDM channel 7. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) SetTxtdmchan7en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxtdmctrlFieldTxtdmchan7enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmchan7enMask)
	}
}

const (
	RegisterTxtdmctrlFieldTxtdmchan8enShift = 8
	RegisterTxtdmctrlFieldTxtdmchan8enMask  = 0x100
)

// GetTxtdmchan8en 1: Enable the valid data output of I2S TX TDM channel 8. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) GetTxtdmchan8en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmchan8enMask) != 0
}

// SetTxtdmchan8en 1: Enable the valid data output of I2S TX TDM channel 8. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) SetTxtdmchan8en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxtdmctrlFieldTxtdmchan8enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmchan8enMask)
	}
}

const (
	RegisterTxtdmctrlFieldTxtdmchan9enShift = 9
	RegisterTxtdmctrlFieldTxtdmchan9enMask  = 0x200
)

// GetTxtdmchan9en 1: Enable the valid data output of I2S TX TDM channel 9. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) GetTxtdmchan9en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmchan9enMask) != 0
}

// SetTxtdmchan9en 1: Enable the valid data output of I2S TX TDM channel 9. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) SetTxtdmchan9en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxtdmctrlFieldTxtdmchan9enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmchan9enMask)
	}
}

const (
	RegisterTxtdmctrlFieldTxtdmchan10enShift = 10
	RegisterTxtdmctrlFieldTxtdmchan10enMask  = 0x400
)

// GetTxtdmchan10en 1: Enable the valid data output of I2S TX TDM channel 10. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) GetTxtdmchan10en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmchan10enMask) != 0
}

// SetTxtdmchan10en 1: Enable the valid data output of I2S TX TDM channel 10. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) SetTxtdmchan10en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxtdmctrlFieldTxtdmchan10enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmchan10enMask)
	}
}

const (
	RegisterTxtdmctrlFieldTxtdmchan11enShift = 11
	RegisterTxtdmctrlFieldTxtdmchan11enMask  = 0x800
)

// GetTxtdmchan11en 1: Enable the valid data output of I2S TX TDM channel 11. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) GetTxtdmchan11en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmchan11enMask) != 0
}

// SetTxtdmchan11en 1: Enable the valid data output of I2S TX TDM channel 11. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) SetTxtdmchan11en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxtdmctrlFieldTxtdmchan11enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmchan11enMask)
	}
}

const (
	RegisterTxtdmctrlFieldTxtdmchan12enShift = 12
	RegisterTxtdmctrlFieldTxtdmchan12enMask  = 0x1000
)

// GetTxtdmchan12en 1: Enable the valid data output of I2S TX TDM channel 12. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) GetTxtdmchan12en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmchan12enMask) != 0
}

// SetTxtdmchan12en 1: Enable the valid data output of I2S TX TDM channel 12. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) SetTxtdmchan12en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxtdmctrlFieldTxtdmchan12enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmchan12enMask)
	}
}

const (
	RegisterTxtdmctrlFieldTxtdmchan13enShift = 13
	RegisterTxtdmctrlFieldTxtdmchan13enMask  = 0x2000
)

// GetTxtdmchan13en 1: Enable the valid data output of I2S TX TDM channel 13. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) GetTxtdmchan13en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmchan13enMask) != 0
}

// SetTxtdmchan13en 1: Enable the valid data output of I2S TX TDM channel 13. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) SetTxtdmchan13en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxtdmctrlFieldTxtdmchan13enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmchan13enMask)
	}
}

const (
	RegisterTxtdmctrlFieldTxtdmchan14enShift = 14
	RegisterTxtdmctrlFieldTxtdmchan14enMask  = 0x4000
)

// GetTxtdmchan14en 1: Enable the valid data output of I2S TX TDM channel 14. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) GetTxtdmchan14en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmchan14enMask) != 0
}

// SetTxtdmchan14en 1: Enable the valid data output of I2S TX TDM channel 14. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) SetTxtdmchan14en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxtdmctrlFieldTxtdmchan14enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmchan14enMask)
	}
}

const (
	RegisterTxtdmctrlFieldTxtdmchan15enShift = 15
	RegisterTxtdmctrlFieldTxtdmchan15enMask  = 0x8000
)

// GetTxtdmchan15en 1: Enable the valid data output of I2S TX TDM channel 15. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) GetTxtdmchan15en() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmchan15enMask) != 0
}

// SetTxtdmchan15en 1: Enable the valid data output of I2S TX TDM channel 15. 0: Disable, just output 0 in this channel.
func (r *RegisterTxtdmctrlType) SetTxtdmchan15en(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxtdmctrlFieldTxtdmchan15enMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmchan15enMask)
	}
}

const (
	RegisterTxtdmctrlFieldTxtdmtotchannumShift = 16
	RegisterTxtdmctrlFieldTxtdmtotchannumMask  = 0xf0000
)

// GetTxtdmtotchannum The total channel number of I2S TX TDM mode.
func (r *RegisterTxtdmctrlType) GetTxtdmtotchannum() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmtotchannumMask) >> RegisterTxtdmctrlFieldTxtdmtotchannumShift)
}

// SetTxtdmtotchannum The total channel number of I2S TX TDM mode.
func (r *RegisterTxtdmctrlType) SetTxtdmtotchannum(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmtotchannumMask)|(uint32(value)<<RegisterTxtdmctrlFieldTxtdmtotchannumShift))
}

const (
	RegisterTxtdmctrlFieldTxtdmskipmskenShift = 20
	RegisterTxtdmctrlFieldTxtdmskipmskenMask  = 0x100000
)

// GetTxtdmskipmsken When DMA TX buffer stores the data of (REG_TX_TDM_TOT_CHAN_NUM + 1) channels, and only the data of the enabled channels is sent, then this bit should be set. Clear it when all the data stored in DMA TX buffer is for enabled channels.
func (r *RegisterTxtdmctrlType) GetTxtdmskipmsken() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTxtdmctrlFieldTxtdmskipmskenMask) != 0
}

// SetTxtdmskipmsken When DMA TX buffer stores the data of (REG_TX_TDM_TOT_CHAN_NUM + 1) channels, and only the data of the enabled channels is sent, then this bit should be set. Clear it when all the data stored in DMA TX buffer is for enabled channels.
func (r *RegisterTxtdmctrlType) SetTxtdmskipmsken(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTxtdmctrlFieldTxtdmskipmskenMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTxtdmctrlFieldTxtdmskipmskenMask)
	}
}

// RegisterRxtimingType I2S RX timing control register
type RegisterRxtimingType uint32

func (r *RegisterRxtimingType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxtimingType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxtimingType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxtimingType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxtimingType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxtimingFieldRxsdindmShift = 0
	RegisterRxtimingFieldRxsdindmMask  = 0x3
)

// GetRxsdindm The delay mode of I2S Rx SD input signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterRxtimingType) GetRxsdindm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxtimingFieldRxsdindmMask) >> RegisterRxtimingFieldRxsdindmShift)
}

// SetRxsdindm The delay mode of I2S Rx SD input signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterRxtimingType) SetRxsdindm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxtimingFieldRxsdindmMask)|(uint32(value)<<RegisterRxtimingFieldRxsdindmShift))
}

const (
	RegisterRxtimingFieldRxsd1indmShift = 4
	RegisterRxtimingFieldRxsd1indmMask  = 0x30
)

// GetRxsd1indm The delay mode of I2S Rx SD1 input signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterRxtimingType) GetRxsd1indm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxtimingFieldRxsd1indmMask) >> RegisterRxtimingFieldRxsd1indmShift)
}

// SetRxsd1indm The delay mode of I2S Rx SD1 input signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterRxtimingType) SetRxsd1indm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxtimingFieldRxsd1indmMask)|(uint32(value)<<RegisterRxtimingFieldRxsd1indmShift))
}

const (
	RegisterRxtimingFieldRxsd2indmShift = 8
	RegisterRxtimingFieldRxsd2indmMask  = 0x300
)

// GetRxsd2indm The delay mode of I2S Rx SD2 input signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterRxtimingType) GetRxsd2indm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxtimingFieldRxsd2indmMask) >> RegisterRxtimingFieldRxsd2indmShift)
}

// SetRxsd2indm The delay mode of I2S Rx SD2 input signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterRxtimingType) SetRxsd2indm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxtimingFieldRxsd2indmMask)|(uint32(value)<<RegisterRxtimingFieldRxsd2indmShift))
}

const (
	RegisterRxtimingFieldRxsd3indmShift = 12
	RegisterRxtimingFieldRxsd3indmMask  = 0x3000
)

// GetRxsd3indm The delay mode of I2S Rx SD3 input signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterRxtimingType) GetRxsd3indm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxtimingFieldRxsd3indmMask) >> RegisterRxtimingFieldRxsd3indmShift)
}

// SetRxsd3indm The delay mode of I2S Rx SD3 input signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterRxtimingType) SetRxsd3indm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxtimingFieldRxsd3indmMask)|(uint32(value)<<RegisterRxtimingFieldRxsd3indmShift))
}

const (
	RegisterRxtimingFieldRxwsoutdmShift = 16
	RegisterRxtimingFieldRxwsoutdmMask  = 0x30000
)

// GetRxwsoutdm The delay mode of I2S Rx WS output signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterRxtimingType) GetRxwsoutdm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxtimingFieldRxwsoutdmMask) >> RegisterRxtimingFieldRxwsoutdmShift)
}

// SetRxwsoutdm The delay mode of I2S Rx WS output signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterRxtimingType) SetRxwsoutdm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxtimingFieldRxwsoutdmMask)|(uint32(value)<<RegisterRxtimingFieldRxwsoutdmShift))
}

const (
	RegisterRxtimingFieldRxbckoutdmShift = 20
	RegisterRxtimingFieldRxbckoutdmMask  = 0x300000
)

// GetRxbckoutdm The delay mode of I2S Rx BCK output signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterRxtimingType) GetRxbckoutdm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxtimingFieldRxbckoutdmMask) >> RegisterRxtimingFieldRxbckoutdmShift)
}

// SetRxbckoutdm The delay mode of I2S Rx BCK output signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterRxtimingType) SetRxbckoutdm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxtimingFieldRxbckoutdmMask)|(uint32(value)<<RegisterRxtimingFieldRxbckoutdmShift))
}

const (
	RegisterRxtimingFieldRxwsindmShift = 24
	RegisterRxtimingFieldRxwsindmMask  = 0x3000000
)

// GetRxwsindm The delay mode of I2S Rx WS input signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterRxtimingType) GetRxwsindm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxtimingFieldRxwsindmMask) >> RegisterRxtimingFieldRxwsindmShift)
}

// SetRxwsindm The delay mode of I2S Rx WS input signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterRxtimingType) SetRxwsindm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxtimingFieldRxwsindmMask)|(uint32(value)<<RegisterRxtimingFieldRxwsindmShift))
}

const (
	RegisterRxtimingFieldRxbckindmShift = 28
	RegisterRxtimingFieldRxbckindmMask  = 0x30000000
)

// GetRxbckindm The delay mode of I2S Rx BCK input signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterRxtimingType) GetRxbckindm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterRxtimingFieldRxbckindmMask) >> RegisterRxtimingFieldRxbckindmShift)
}

// SetRxbckindm The delay mode of I2S Rx BCK input signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterRxtimingType) SetRxbckindm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxtimingFieldRxbckindmMask)|(uint32(value)<<RegisterRxtimingFieldRxbckindmShift))
}

// RegisterTxtimingType I2S TX timing control register
type RegisterTxtimingType uint32

func (r *RegisterTxtimingType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTxtimingType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTxtimingType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTxtimingType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTxtimingType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTxtimingFieldTxsdoutdmShift = 0
	RegisterTxtimingFieldTxsdoutdmMask  = 0x3
)

// GetTxsdoutdm The delay mode of I2S TX SD output signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterTxtimingType) GetTxsdoutdm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxtimingFieldTxsdoutdmMask) >> RegisterTxtimingFieldTxsdoutdmShift)
}

// SetTxsdoutdm The delay mode of I2S TX SD output signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterTxtimingType) SetTxsdoutdm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxtimingFieldTxsdoutdmMask)|(uint32(value)<<RegisterTxtimingFieldTxsdoutdmShift))
}

const (
	RegisterTxtimingFieldTxsd1outdmShift = 4
	RegisterTxtimingFieldTxsd1outdmMask  = 0x30
)

// GetTxsd1outdm The delay mode of I2S TX SD1 output signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterTxtimingType) GetTxsd1outdm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxtimingFieldTxsd1outdmMask) >> RegisterTxtimingFieldTxsd1outdmShift)
}

// SetTxsd1outdm The delay mode of I2S TX SD1 output signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterTxtimingType) SetTxsd1outdm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxtimingFieldTxsd1outdmMask)|(uint32(value)<<RegisterTxtimingFieldTxsd1outdmShift))
}

const (
	RegisterTxtimingFieldTxwsoutdmShift = 16
	RegisterTxtimingFieldTxwsoutdmMask  = 0x30000
)

// GetTxwsoutdm The delay mode of I2S TX WS output signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterTxtimingType) GetTxwsoutdm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxtimingFieldTxwsoutdmMask) >> RegisterTxtimingFieldTxwsoutdmShift)
}

// SetTxwsoutdm The delay mode of I2S TX WS output signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterTxtimingType) SetTxwsoutdm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxtimingFieldTxwsoutdmMask)|(uint32(value)<<RegisterTxtimingFieldTxwsoutdmShift))
}

const (
	RegisterTxtimingFieldTxbckoutdmShift = 20
	RegisterTxtimingFieldTxbckoutdmMask  = 0x300000
)

// GetTxbckoutdm The delay mode of I2S TX BCK output signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterTxtimingType) GetTxbckoutdm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxtimingFieldTxbckoutdmMask) >> RegisterTxtimingFieldTxbckoutdmShift)
}

// SetTxbckoutdm The delay mode of I2S TX BCK output signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterTxtimingType) SetTxbckoutdm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxtimingFieldTxbckoutdmMask)|(uint32(value)<<RegisterTxtimingFieldTxbckoutdmShift))
}

const (
	RegisterTxtimingFieldTxwsindmShift = 24
	RegisterTxtimingFieldTxwsindmMask  = 0x3000000
)

// GetTxwsindm The delay mode of I2S TX WS input signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterTxtimingType) GetTxwsindm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxtimingFieldTxwsindmMask) >> RegisterTxtimingFieldTxwsindmShift)
}

// SetTxwsindm The delay mode of I2S TX WS input signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterTxtimingType) SetTxwsindm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxtimingFieldTxwsindmMask)|(uint32(value)<<RegisterTxtimingFieldTxwsindmShift))
}

const (
	RegisterTxtimingFieldTxbckindmShift = 28
	RegisterTxtimingFieldTxbckindmMask  = 0x30000000
)

// GetTxbckindm The delay mode of I2S TX BCK input signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterTxtimingType) GetTxbckindm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTxtimingFieldTxbckindmMask) >> RegisterTxtimingFieldTxbckindmShift)
}

// SetTxbckindm The delay mode of I2S TX BCK input signal. 0: bypass. 1: delay by pos edge. 2: delay by neg edge. 3: not used.
func (r *RegisterTxtimingType) SetTxbckindm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTxtimingFieldTxbckindmMask)|(uint32(value)<<RegisterTxtimingFieldTxbckindmShift))
}

// RegisterLchungconfType I2S HUNG configure register.
type RegisterLchungconfType uint32

func (r *RegisterLchungconfType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterLchungconfType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterLchungconfType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterLchungconfType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterLchungconfType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterLchungconfFieldLcfifotimeoutShift = 0
	RegisterLchungconfFieldLcfifotimeoutMask  = 0xff
)

// GetLcfifotimeout the i2s_tx_hung_int interrupt or the i2s_rx_hung_int interrupt will be triggered when fifo hung counter is equal to this value
func (r *RegisterLchungconfType) GetLcfifotimeout() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLchungconfFieldLcfifotimeoutMask) >> RegisterLchungconfFieldLcfifotimeoutShift)
}

// SetLcfifotimeout the i2s_tx_hung_int interrupt or the i2s_rx_hung_int interrupt will be triggered when fifo hung counter is equal to this value
func (r *RegisterLchungconfType) SetLcfifotimeout(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLchungconfFieldLcfifotimeoutMask)|(uint32(value)<<RegisterLchungconfFieldLcfifotimeoutShift))
}

const (
	RegisterLchungconfFieldLcfifotimeoutshiftShift = 8
	RegisterLchungconfFieldLcfifotimeoutshiftMask  = 0x700
)

// GetLcfifotimeoutshift The bits are used to scale tick counter threshold. The tick counter is reset when counter value >= 88000/2^i2s_lc_fifo_timeout_shift
func (r *RegisterLchungconfType) GetLcfifotimeoutshift() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterLchungconfFieldLcfifotimeoutshiftMask) >> RegisterLchungconfFieldLcfifotimeoutshiftShift)
}

// SetLcfifotimeoutshift The bits are used to scale tick counter threshold. The tick counter is reset when counter value >= 88000/2^i2s_lc_fifo_timeout_shift
func (r *RegisterLchungconfType) SetLcfifotimeoutshift(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterLchungconfFieldLcfifotimeoutshiftMask)|(uint32(value)<<RegisterLchungconfFieldLcfifotimeoutshiftShift))
}

const (
	RegisterLchungconfFieldLcfifotimeoutenaShift = 11
	RegisterLchungconfFieldLcfifotimeoutenaMask  = 0x800
)

// GetLcfifotimeoutena The enable bit for FIFO timeout
func (r *RegisterLchungconfType) GetLcfifotimeoutena() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterLchungconfFieldLcfifotimeoutenaMask) != 0
}

// SetLcfifotimeoutena The enable bit for FIFO timeout
func (r *RegisterLchungconfType) SetLcfifotimeoutena(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterLchungconfFieldLcfifotimeoutenaMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterLchungconfFieldLcfifotimeoutenaMask)
	}
}

// RegisterRxeofnumType I2S RX data number control register.
type RegisterRxeofnumType uint32

func (r *RegisterRxeofnumType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterRxeofnumType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterRxeofnumType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterRxeofnumType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterRxeofnumType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterRxeofnumFieldRxeofnumShift = 0
	RegisterRxeofnumFieldRxeofnumMask  = 0xfff
)

// GetRxeofnum The receive data bit length is (I2S_RX_BITS_MOD[4:0] + 1) * (REG_RX_EOF_NUM[11:0] + 1) . It will trigger in_suc_eof interrupt in the configured DMA RX channel.
func (r *RegisterRxeofnumType) GetRxeofnum() uint16 {
	return uint16((volatile.LoadUint32((*uint32)(r)) & RegisterRxeofnumFieldRxeofnumMask) >> RegisterRxeofnumFieldRxeofnumShift)
}

// SetRxeofnum The receive data bit length is (I2S_RX_BITS_MOD[4:0] + 1) * (REG_RX_EOF_NUM[11:0] + 1) . It will trigger in_suc_eof interrupt in the configured DMA RX channel.
func (r *RegisterRxeofnumType) SetRxeofnum(value uint16) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterRxeofnumFieldRxeofnumMask)|(uint32(value)<<RegisterRxeofnumFieldRxeofnumShift))
}

// RegisterConfsigledataType I2S signal data register
type RegisterConfsigledataType uint32

func (r *RegisterConfsigledataType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterConfsigledataType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterConfsigledataType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterConfsigledataType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterConfsigledataType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterConfsigledataFieldSingledataShift = 0
	RegisterConfsigledataFieldSingledataMask  = 0xffffffff
)

// GetSingledata The configured constant channel data to be sent out.
func (r *RegisterConfsigledataType) GetSingledata() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterConfsigledataFieldSingledataMask) >> RegisterConfsigledataFieldSingledataShift)
}

// SetSingledata The configured constant channel data to be sent out.
func (r *RegisterConfsigledataType) SetSingledata(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterConfsigledataFieldSingledataMask)|(uint32(value)<<RegisterConfsigledataFieldSingledataShift))
}

// RegisterStateType I2S TX status register
type RegisterStateType uint32

func (r *RegisterStateType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterStateType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterStateType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterStateType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterStateType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterStateFieldTxidleShift = 0
	RegisterStateFieldTxidleMask  = 0x1
)

// GetTxidle 1: i2s_tx is idle state. 0: i2s_tx is working.
func (r *RegisterStateType) GetTxidle() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterStateFieldTxidleMask) != 0
}

// RegisterDateType Version control register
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

// GetDate I2S version control register
func (r *RegisterDateType) GetDate() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterDateFieldDateMask) >> RegisterDateFieldDateShift)
}

// SetDate I2S version control register
func (r *RegisterDateType) SetDate(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterDateFieldDateMask)|(uint32(value)<<RegisterDateFieldDateShift))
}
