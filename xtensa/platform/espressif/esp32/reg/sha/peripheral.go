//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package sha

import (
	"unsafe"
	"volatile"
)

var (
	Sha = (*_sha)(unsafe.Pointer(uintptr(0x3ff03000)))
)

type _sha struct {
	Text           [32]RegisterTextType
	Sha1start      RegisterSha1startType
	Sha1continue   RegisterSha1continueType
	Sha1load       RegisterSha1loadType
	Sha1busy       RegisterSha1busyType
	Sha256start    RegisterSha256startType
	Sha256continue RegisterSha256continueType
	Sha256load     RegisterSha256loadType
	Sha256busy     RegisterSha256busyType
	Sha384start    RegisterSha384startType
	Sha384continue RegisterSha384continueType
	Sha384load     RegisterSha384loadType
	Sha384busy     RegisterSha384busyType
	Sha512start    RegisterSha512startType
	Sha512continue RegisterSha512continueType
	Sha512load     RegisterSha512loadType
	Sha512busy     RegisterSha512busyType
}

type RegisterTextType uint32

func (r *RegisterTextType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTextType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTextType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTextType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTextType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTextFieldTextShift = 0
	RegisterTextFieldTextMask  = 0xffffffff
)

// GetText SHA Message block and hash result register.
func (r *RegisterTextType) GetText() uint32 {
	return uint32((volatile.LoadUint32((*uint32)(r)) & RegisterTextFieldTextMask) >> RegisterTextFieldTextShift)
}

// SetText SHA Message block and hash result register.
func (r *RegisterTextType) SetText(value uint32) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTextFieldTextMask)|(uint32(value)<<RegisterTextFieldTextShift))
}

type RegisterSha1startType uint32

func (r *RegisterSha1startType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSha1startType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSha1startType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSha1startType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSha1startType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSha1startFieldSha1startShift = 0
	RegisterSha1startFieldSha1startMask  = 0x1
)

// SetSha1start Write 1 to start an SHA-1 operation on the first message block.
func (r *RegisterSha1startType) SetSha1start(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha1startFieldSha1startMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha1startFieldSha1startMask)
	}
}

type RegisterSha1continueType uint32

func (r *RegisterSha1continueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSha1continueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSha1continueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSha1continueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSha1continueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSha1continueFieldSha1continueShift = 0
	RegisterSha1continueFieldSha1continueMask  = 0x1
)

// SetSha1continue Write 1 to continue the SHA-1 operation with subsequent blocks.
func (r *RegisterSha1continueType) SetSha1continue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha1continueFieldSha1continueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha1continueFieldSha1continueMask)
	}
}

type RegisterSha1loadType uint32

func (r *RegisterSha1loadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSha1loadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSha1loadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSha1loadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSha1loadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSha1loadFieldSha1loadShift = 0
	RegisterSha1loadFieldSha1loadMask  = 0x1
)

// SetSha1load Write 1 to finish the SHA-1 operation to calculate the final message hash.
func (r *RegisterSha1loadType) SetSha1load(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha1loadFieldSha1loadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha1loadFieldSha1loadMask)
	}
}

type RegisterSha1busyType uint32

func (r *RegisterSha1busyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSha1busyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSha1busyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSha1busyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSha1busyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSha1busyFieldSha1busyShift = 0
	RegisterSha1busyFieldSha1busyMask  = 0x1
)

// GetSha1busy SHA-1 operation status: 1 if the SHA accelerator is processing data, 0 if it is idle.
func (r *RegisterSha1busyType) GetSha1busy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSha1busyFieldSha1busyMask) != 0
}

type RegisterSha256startType uint32

func (r *RegisterSha256startType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSha256startType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSha256startType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSha256startType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSha256startType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSha256startFieldSha256startShift = 0
	RegisterSha256startFieldSha256startMask  = 0x1
)

// SetSha256start Write 1 to start an SHA-256 operation on the first message block.
func (r *RegisterSha256startType) SetSha256start(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha256startFieldSha256startMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha256startFieldSha256startMask)
	}
}

type RegisterSha256continueType uint32

func (r *RegisterSha256continueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSha256continueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSha256continueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSha256continueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSha256continueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSha256continueFieldSha256continueShift = 0
	RegisterSha256continueFieldSha256continueMask  = 0x1
)

// SetSha256continue Write 1 to continue the SHA-256 operation with subsequent blocks.
func (r *RegisterSha256continueType) SetSha256continue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha256continueFieldSha256continueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha256continueFieldSha256continueMask)
	}
}

type RegisterSha256loadType uint32

func (r *RegisterSha256loadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSha256loadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSha256loadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSha256loadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSha256loadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSha256loadFieldSha256loadShift = 0
	RegisterSha256loadFieldSha256loadMask  = 0x1
)

// SetSha256load Write 1 to finish the SHA-256 operation to calculate the final message hash.
func (r *RegisterSha256loadType) SetSha256load(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha256loadFieldSha256loadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha256loadFieldSha256loadMask)
	}
}

type RegisterSha256busyType uint32

func (r *RegisterSha256busyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSha256busyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSha256busyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSha256busyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSha256busyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSha256busyFieldSha256busyShift = 0
	RegisterSha256busyFieldSha256busyMask  = 0x1
)

// GetSha256busy SHA-256 operation status: 1 if the SHA accelerator is processing data, 0 if it is idle.
func (r *RegisterSha256busyType) GetSha256busy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSha256busyFieldSha256busyMask) != 0
}

type RegisterSha384startType uint32

func (r *RegisterSha384startType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSha384startType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSha384startType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSha384startType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSha384startType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSha384startFieldSha384startShift = 0
	RegisterSha384startFieldSha384startMask  = 0x1
)

// SetSha384start Write 1 to start an SHA-384 operation on the first message block.
func (r *RegisterSha384startType) SetSha384start(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha384startFieldSha384startMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha384startFieldSha384startMask)
	}
}

type RegisterSha384continueType uint32

func (r *RegisterSha384continueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSha384continueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSha384continueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSha384continueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSha384continueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSha384continueFieldSha384continueShift = 0
	RegisterSha384continueFieldSha384continueMask  = 0x1
)

// SetSha384continue Write 1 to continue the SHA-384 operation with subsequent blocks.
func (r *RegisterSha384continueType) SetSha384continue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha384continueFieldSha384continueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha384continueFieldSha384continueMask)
	}
}

type RegisterSha384loadType uint32

func (r *RegisterSha384loadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSha384loadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSha384loadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSha384loadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSha384loadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSha384loadFieldSha384loadShift = 0
	RegisterSha384loadFieldSha384loadMask  = 0x1
)

// SetSha384load Write 1 to finish the SHA-384 operation to calculate the final message hash.
func (r *RegisterSha384loadType) SetSha384load(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha384loadFieldSha384loadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha384loadFieldSha384loadMask)
	}
}

type RegisterSha384busyType uint32

func (r *RegisterSha384busyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSha384busyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSha384busyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSha384busyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSha384busyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSha384busyFieldSha384busyShift = 0
	RegisterSha384busyFieldSha384busyMask  = 0x1
)

// GetSha384busy SHA-384 operation status: 1 if the SHA accelerator is processing data, 0 if it is idle.
func (r *RegisterSha384busyType) GetSha384busy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSha384busyFieldSha384busyMask) != 0
}

type RegisterSha512startType uint32

func (r *RegisterSha512startType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSha512startType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSha512startType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSha512startType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSha512startType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSha512startFieldSha512startShift = 0
	RegisterSha512startFieldSha512startMask  = 0x1
)

// SetSha512start Write 1 to start an SHA-512 operation on the first message block.
func (r *RegisterSha512startType) SetSha512start(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha512startFieldSha512startMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha512startFieldSha512startMask)
	}
}

type RegisterSha512continueType uint32

func (r *RegisterSha512continueType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSha512continueType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSha512continueType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSha512continueType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSha512continueType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSha512continueFieldSha512continueShift = 0
	RegisterSha512continueFieldSha512continueMask  = 0x1
)

// SetSha512continue Write 1 to continue the SHA-512 operation with subsequent blocks.
func (r *RegisterSha512continueType) SetSha512continue(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha512continueFieldSha512continueMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha512continueFieldSha512continueMask)
	}
}

type RegisterSha512loadType uint32

func (r *RegisterSha512loadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSha512loadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSha512loadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSha512loadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSha512loadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSha512loadFieldSha512loadShift = 0
	RegisterSha512loadFieldSha512loadMask  = 0x1
)

// SetSha512load Write 1 to finish the SHA-512 operation to calculate the final message hash.
func (r *RegisterSha512loadType) SetSha512load(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterSha512loadFieldSha512loadMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterSha512loadFieldSha512loadMask)
	}
}

type RegisterSha512busyType uint32

func (r *RegisterSha512busyType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterSha512busyType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterSha512busyType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterSha512busyType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterSha512busyType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterSha512busyFieldSha512busyShift = 0
	RegisterSha512busyFieldSha512busyMask  = 0x1
)

// GetSha512busy SHA-512 operation status: 1 if the SHA accelerator is processing data, 0 if it is idle.
func (r *RegisterSha512busyType) GetSha512busy() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterSha512busyFieldSha512busyMask) != 0
}
