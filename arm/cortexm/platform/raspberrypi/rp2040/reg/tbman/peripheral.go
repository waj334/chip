//go:build arm && cortexm && cortexm0 && cortexm0plus && armv6m && thumb && rp2040

package tbman

import (
	"unsafe"
	"volatile"
)

var (
	Tbman = (*_tbman)(unsafe.Pointer(uintptr(0x4006c000)))
)

type _tbman struct {
	Platform RegisterPlatformType
}

// RegisterPlatformType Indicates the type of platform in use
type RegisterPlatformType uint32

func (r *RegisterPlatformType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterPlatformType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterPlatformType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterPlatformType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterPlatformType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterPlatformFieldAsicShift = 0
	RegisterPlatformFieldAsicMask  = 0x1
)

// GetAsic Indicates the platform is an ASIC
func (r *RegisterPlatformType) GetAsic() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPlatformFieldAsicMask) != 0
}

const (
	RegisterPlatformFieldFpgaShift = 1
	RegisterPlatformFieldFpgaMask  = 0x2
)

// GetFpga Indicates the platform is an FPGA
func (r *RegisterPlatformType) GetFpga() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterPlatformFieldFpgaMask) != 0
}
