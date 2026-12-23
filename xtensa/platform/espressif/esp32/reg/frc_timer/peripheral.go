//go:build xtensa && lx6 && atomics && (esp32 || esp32qemu)

package frc_timer

import (
	"unsafe"
	"volatile"
)

var (
	FrcTimer = (*_frcTimer)(unsafe.Pointer(uintptr(0x3ff47000)))
)

type _frcTimer struct {
	Timerload  RegisterTimerloadType
	Timercount RegisterTimercountType
	Timerctrl  RegisterTimerctrlType
	Timerint   RegisterTimerintType
	Timeralarm RegisterTimeralarmType
}

type RegisterTimerloadType uint32

func (r *RegisterTimerloadType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimerloadType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimerloadType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimerloadType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimerloadType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimerloadFieldValueShift = 0
	RegisterTimerloadFieldValueMask  = 0xff
)

func (r *RegisterTimerloadType) GetValue() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimerloadFieldValueMask) >> RegisterTimerloadFieldValueShift)
}

func (r *RegisterTimerloadType) SetValue(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimerloadFieldValueMask)|(uint32(value)<<RegisterTimerloadFieldValueShift))
}

type RegisterTimercountType uint32

func (r *RegisterTimercountType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimercountType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimercountType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimercountType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimercountType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimercountFieldTimercountShift = 0
	RegisterTimercountFieldTimercountMask  = 0xff
)

func (r *RegisterTimercountType) GetTimercount() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimercountFieldTimercountMask) >> RegisterTimercountFieldTimercountShift)
}

func (r *RegisterTimercountType) SetTimercount(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimercountFieldTimercountMask)|(uint32(value)<<RegisterTimercountFieldTimercountShift))
}

type RegisterTimerctrlType uint32

func (r *RegisterTimerctrlType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimerctrlType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimerctrlType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimerctrlType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimerctrlType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimerctrlFieldTimerprescalerShift = 1
	RegisterTimerctrlFieldTimerprescalerMask  = 0x1fe
)

func (r *RegisterTimerctrlType) GetTimerprescaler() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimerctrlFieldTimerprescalerMask) >> RegisterTimerctrlFieldTimerprescalerShift)
}

func (r *RegisterTimerctrlType) SetTimerprescaler(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimerctrlFieldTimerprescalerMask)|(uint32(value)<<RegisterTimerctrlFieldTimerprescalerShift))
}

type RegisterTimerintType uint32

func (r *RegisterTimerintType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimerintType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimerintType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimerintType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimerintType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimerintFieldClrShift = 0
	RegisterTimerintFieldClrMask  = 0x1
)

func (r *RegisterTimerintType) GetClr() bool {
	return (volatile.LoadUint32((*uint32)(r)) & RegisterTimerintFieldClrMask) != 0
}

func (r *RegisterTimerintType) SetClr(value bool) {
	if value {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))|RegisterTimerintFieldClrMask)
	} else {
		volatile.StoreUint32((*uint32)(r), volatile.LoadUint32((*uint32)(r))&^RegisterTimerintFieldClrMask)
	}
}

type RegisterTimeralarmType uint32

func (r *RegisterTimeralarmType) Load() uint32 {
	return volatile.LoadUint32((*uint32)(r))
}

func (r *RegisterTimeralarmType) Store(value uint32) {
	volatile.StoreUint32((*uint32)(r), value)
}

func (r *RegisterTimeralarmType) StoreBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value|mask)
}

func (r *RegisterTimeralarmType) ClearBits(mask uint32) {
	value := volatile.LoadUint32((*uint32)(r))
	volatile.StoreUint32((*uint32)(r), value&^mask)
}

func (r *RegisterTimeralarmType) HasBits(mask uint32) bool {
	value := volatile.LoadUint32((*uint32)(r))
	return value&mask != 0
}

const (
	RegisterTimeralarmFieldTimeralarmShift = 0
	RegisterTimeralarmFieldTimeralarmMask  = 0xff
)

func (r *RegisterTimeralarmType) GetTimeralarm() uint8 {
	return uint8((volatile.LoadUint32((*uint32)(r)) & RegisterTimeralarmFieldTimeralarmMask) >> RegisterTimeralarmFieldTimeralarmShift)
}

func (r *RegisterTimeralarmType) SetTimeralarm(value uint8) {
	volatile.StoreUint32((*uint32)(r), (volatile.LoadUint32((*uint32)(r))&^RegisterTimeralarmFieldTimeralarmMask)|(uint32(value)<<RegisterTimeralarmFieldTimeralarmShift))
}
