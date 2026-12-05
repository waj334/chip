//go:build arm && cortexm && cortexm33 && armv8m_main && thumb && rp2350

package bootram

import (
	"unsafe"
	"volatile"
)

var (
	Bootram = (*_bootram)(unsafe.Pointer(uintptr(0x400e0000)))
)

type _bootram struct {
	_            [2048]byte
	Writeonce0   RegisterWriteonce0Type
	Writeonce1   RegisterWriteonce1Type
	Bootlockstat RegisterBootlockstatType
	Bootlock0    RegisterBootlock0Type
	Bootlock1    RegisterBootlock1Type
	Bootlock2    RegisterBootlock2Type
	Bootlock3    RegisterBootlock3Type
	Bootlock4    RegisterBootlock4Type
	Bootlock5    RegisterBootlock5Type
	Bootlock6    RegisterBootlock6Type
	Bootlock7    RegisterBootlock7Type
}

// RegisterWriteonce0Type This registers always ORs writes into its current contents. Once a bit is set, it can only be cleared by a reset.
type RegisterWriteonce0Type uint32

func (r *RegisterWriteonce0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWriteonce0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWriteonce0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWriteonce0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWriteonce0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWriteonce0FieldWriteonce0Shift = 0
	RegisterWriteonce0FieldWriteonce0Mask  = 0xffffffff
)

func (r *RegisterWriteonce0Type) GetWriteonce0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWriteonce0FieldWriteonce0Mask) >> RegisterWriteonce0FieldWriteonce0Shift)
}

func (r *RegisterWriteonce0Type) SetWriteonce0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWriteonce0FieldWriteonce0Mask)|(uint32(value)<<RegisterWriteonce0FieldWriteonce0Shift))
}

// RegisterWriteonce1Type This registers always ORs writes into its current contents. Once a bit is set, it can only be cleared by a reset.
type RegisterWriteonce1Type uint32

func (r *RegisterWriteonce1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterWriteonce1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterWriteonce1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterWriteonce1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterWriteonce1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterWriteonce1FieldWriteonce1Shift = 0
	RegisterWriteonce1FieldWriteonce1Mask  = 0xffffffff
)

func (r *RegisterWriteonce1Type) GetWriteonce1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterWriteonce1FieldWriteonce1Mask) >> RegisterWriteonce1FieldWriteonce1Shift)
}

func (r *RegisterWriteonce1Type) SetWriteonce1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterWriteonce1FieldWriteonce1Mask)|(uint32(value)<<RegisterWriteonce1FieldWriteonce1Shift))
}

// RegisterBootlockstatType Bootlock status register. 1=unclaimed, 0=claimed. These locks function identically to the SIO spinlocks, but are reserved for bootrom use.
type RegisterBootlockstatType uint32

func (r *RegisterBootlockstatType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootlockstatType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootlockstatType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootlockstatType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootlockstatType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootlockstatFieldBootlockstatShift = 0
	RegisterBootlockstatFieldBootlockstatMask  = 0xff
)

func (r *RegisterBootlockstatType) GetBootlockstat() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterBootlockstatFieldBootlockstatMask) >> RegisterBootlockstatFieldBootlockstatShift)
}

func (r *RegisterBootlockstatType) SetBootlockstat(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBootlockstatFieldBootlockstatMask)|(uint32(value)<<RegisterBootlockstatFieldBootlockstatShift))
}

// RegisterBootlock0Type Read to claim and check. Write to unclaim. The value returned on successful claim is 1 << n, and on failed claim is zero.
type RegisterBootlock0Type uint32

func (r *RegisterBootlock0Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootlock0Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootlock0Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootlock0Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootlock0Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootlock0FieldBootlock0Shift = 0
	RegisterBootlock0FieldBootlock0Mask  = 0xffffffff
)

func (r *RegisterBootlock0Type) GetBootlock0() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBootlock0FieldBootlock0Mask) >> RegisterBootlock0FieldBootlock0Shift)
}

func (r *RegisterBootlock0Type) SetBootlock0(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBootlock0FieldBootlock0Mask)|(uint32(value)<<RegisterBootlock0FieldBootlock0Shift))
}

// RegisterBootlock1Type Read to claim and check. Write to unclaim. The value returned on successful claim is 1 << n, and on failed claim is zero.
type RegisterBootlock1Type uint32

func (r *RegisterBootlock1Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootlock1Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootlock1Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootlock1Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootlock1Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootlock1FieldBootlock1Shift = 0
	RegisterBootlock1FieldBootlock1Mask  = 0xffffffff
)

func (r *RegisterBootlock1Type) GetBootlock1() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBootlock1FieldBootlock1Mask) >> RegisterBootlock1FieldBootlock1Shift)
}

func (r *RegisterBootlock1Type) SetBootlock1(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBootlock1FieldBootlock1Mask)|(uint32(value)<<RegisterBootlock1FieldBootlock1Shift))
}

// RegisterBootlock2Type Read to claim and check. Write to unclaim. The value returned on successful claim is 1 << n, and on failed claim is zero.
type RegisterBootlock2Type uint32

func (r *RegisterBootlock2Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootlock2Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootlock2Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootlock2Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootlock2Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootlock2FieldBootlock2Shift = 0
	RegisterBootlock2FieldBootlock2Mask  = 0xffffffff
)

func (r *RegisterBootlock2Type) GetBootlock2() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBootlock2FieldBootlock2Mask) >> RegisterBootlock2FieldBootlock2Shift)
}

func (r *RegisterBootlock2Type) SetBootlock2(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBootlock2FieldBootlock2Mask)|(uint32(value)<<RegisterBootlock2FieldBootlock2Shift))
}

// RegisterBootlock3Type Read to claim and check. Write to unclaim. The value returned on successful claim is 1 << n, and on failed claim is zero.
type RegisterBootlock3Type uint32

func (r *RegisterBootlock3Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootlock3Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootlock3Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootlock3Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootlock3Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootlock3FieldBootlock3Shift = 0
	RegisterBootlock3FieldBootlock3Mask  = 0xffffffff
)

func (r *RegisterBootlock3Type) GetBootlock3() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBootlock3FieldBootlock3Mask) >> RegisterBootlock3FieldBootlock3Shift)
}

func (r *RegisterBootlock3Type) SetBootlock3(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBootlock3FieldBootlock3Mask)|(uint32(value)<<RegisterBootlock3FieldBootlock3Shift))
}

// RegisterBootlock4Type Read to claim and check. Write to unclaim. The value returned on successful claim is 1 << n, and on failed claim is zero.
type RegisterBootlock4Type uint32

func (r *RegisterBootlock4Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootlock4Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootlock4Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootlock4Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootlock4Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootlock4FieldBootlock4Shift = 0
	RegisterBootlock4FieldBootlock4Mask  = 0xffffffff
)

func (r *RegisterBootlock4Type) GetBootlock4() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBootlock4FieldBootlock4Mask) >> RegisterBootlock4FieldBootlock4Shift)
}

func (r *RegisterBootlock4Type) SetBootlock4(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBootlock4FieldBootlock4Mask)|(uint32(value)<<RegisterBootlock4FieldBootlock4Shift))
}

// RegisterBootlock5Type Read to claim and check. Write to unclaim. The value returned on successful claim is 1 << n, and on failed claim is zero.
type RegisterBootlock5Type uint32

func (r *RegisterBootlock5Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootlock5Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootlock5Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootlock5Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootlock5Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootlock5FieldBootlock5Shift = 0
	RegisterBootlock5FieldBootlock5Mask  = 0xffffffff
)

func (r *RegisterBootlock5Type) GetBootlock5() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBootlock5FieldBootlock5Mask) >> RegisterBootlock5FieldBootlock5Shift)
}

func (r *RegisterBootlock5Type) SetBootlock5(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBootlock5FieldBootlock5Mask)|(uint32(value)<<RegisterBootlock5FieldBootlock5Shift))
}

// RegisterBootlock6Type Read to claim and check. Write to unclaim. The value returned on successful claim is 1 << n, and on failed claim is zero.
type RegisterBootlock6Type uint32

func (r *RegisterBootlock6Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootlock6Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootlock6Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootlock6Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootlock6Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootlock6FieldBootlock6Shift = 0
	RegisterBootlock6FieldBootlock6Mask  = 0xffffffff
)

func (r *RegisterBootlock6Type) GetBootlock6() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBootlock6FieldBootlock6Mask) >> RegisterBootlock6FieldBootlock6Shift)
}

func (r *RegisterBootlock6Type) SetBootlock6(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBootlock6FieldBootlock6Mask)|(uint32(value)<<RegisterBootlock6FieldBootlock6Shift))
}

// RegisterBootlock7Type Read to claim and check. Write to unclaim. The value returned on successful claim is 1 << n, and on failed claim is zero.
type RegisterBootlock7Type uint32

func (r *RegisterBootlock7Type) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterBootlock7Type) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterBootlock7Type) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterBootlock7Type) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterBootlock7Type) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterBootlock7FieldBootlock7Shift = 0
	RegisterBootlock7FieldBootlock7Mask  = 0xffffffff
)

func (r *RegisterBootlock7Type) GetBootlock7() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterBootlock7FieldBootlock7Mask) >> RegisterBootlock7FieldBootlock7Shift)
}

func (r *RegisterBootlock7Type) SetBootlock7(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterBootlock7FieldBootlock7Mask)|(uint32(value)<<RegisterBootlock7FieldBootlock7Shift))
}
