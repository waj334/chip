package lx

import (
	"nonstandard"
	"unsafe"
)

//sigo:extern _coroStackSize runtime._coroStackSize
var _coroStackSize uintptr

// _coro mirrors the first two fields of runtime.coro: sp first, stack second.
type _coro struct {
	sp    unsafe.Pointer
	stack unsafe.Pointer
}

//sigo:extern lx_coro_start
func coroStart()

// coroSwitchFrameSize is the frame coroswitch_inner allocates (entry a1, 48).
const coroSwitchFrameSize = 48

// initCoro lays out a fresh coroutine's stack as if it were parked in
// coroswitch_inner (coro.S), called with call4 from lx_coro_start:
//
//   - c.sp points at a coroswitch_inner frame whose return address (its
//     first word) encodes a call4 return to lx_coro_start;
//   - the base save area below it holds lx_coro_start's a0-a3, which window
//     underflow loads on that return: a zero return address, its stack
//     pointer (the top of the stack) and the coro pointer in a2.
//
//go:export initCoro runtime.initCoro
func initCoro(cptr unsafe.Pointer) {
	c := (*_coro)(cptr)
	top := (uintptr(c.stack) + _coroStackSize) &^ (stackAlignment - 1)
	sp := top - coroSwitchFrameSize
	words := unsafe.Slice((*uintptr)(unsafe.Pointer(sp-16)), (16+coroSwitchFrameSize)/4)
	for i := range words {
		words[i] = 0
	}
	// Base save area: lx_coro_start's a0, a1, a2, a3.
	words[0] = 0
	words[1] = top
	words[2] = uintptr(cptr)
	words[3] = 0
	// coroswitch_inner's return address: call increment 1 (call4) in the top
	// two bits, the rest of the address from the low 30.
	start := uintptr(nonstandard.PointerOf(coroStart))
	words[4] = 1<<30 | start&0x3FFF_FFFF
	c.sp = unsafe.Pointer(sp)
}
